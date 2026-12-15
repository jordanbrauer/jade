package jade

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/syntax"
)

func (t *tree) topParse() {
	t.Root = ast.NewList(t.source, t.peek().Pos)
	var (
		ext   bool
		token = t.nextNonSpace()
	)
	if token.Typ == syntax.TokenExtends {
		ext = true
		t.Root.Append(t.parseSubFile(token))
		token = t.nextNonSpace()
	}
	for {
		switch token.Typ {
		case syntax.TokenInclude:
			t.Root.Append(t.parseInclude(token))
		case syntax.TokenBlock, syntax.TokenBlockPrepend, syntax.TokenBlockAppend:
			if ext {
				t.parseBlock(token)
			} else {
				t.Root.Append(t.parseBlock(token))
			}
		case syntax.TokenMixin:
			t.mixin[token.Val] = t.parseMixin(token)
		case syntax.TokenEOF:
			return
		case syntax.TokenExtends:
			t.errorfAt(token, `declaration of template inheritance ("extends") must be the first statement in the file; there can be only one extends per file`)
		case syntax.TokenError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			if ext {
				t.errorfAt(token, `only include, named blocks and mixins can appear at the top level of an extending template`)
			}
			t.Root.Append(t.hub(token))
		}
		token = t.nextNonSpace()
	}
}

func (t *tree) hub(token syntax.Token) (n ast.Node) {
	for {
		switch token.Typ {
		case syntax.TokenDiv:
			token.Val = "div"
			fallthrough
		case syntax.TokenTag, syntax.TokenTagInline, syntax.TokenTagVoid, syntax.TokenTagVoidInline:
			return t.parseTag(token)
		case syntax.TokenText:
			return ast.NewText(t.source, token.Pos, t.unescapeTextInterpolation(token), token.Typ)
		case syntax.TokenComment, syntax.TokenHTMLTag:
			return ast.NewText(t.source, token.Pos, []byte(token.Val), token.Typ)
		case syntax.TokenCode:
			t.errorfAt(token, "unbuffered code is not supported yet; use a data field or a template function")
		case syntax.TokenCodeBuffered, syntax.TokenCodeUnescaped:
			if strings.TrimSpace(token.Val) == "" {
				t.errorfAt(token, "buffered code is missing an expression")
			}
			return ast.NewCode(t.source, token.Pos, token.Val, token.Typ)
		case syntax.TokenMixinBlock:
			if t.mixinDepth == 0 {
				t.errorfAt(token, "block can only be used inside a mixin definition; name it to declare a template-inheritance block")
			}
			return ast.NewMixinBlock(t.source, token.Pos)
		case syntax.TokenIf, syntax.TokenUnless:
			return t.parseIf(token)
		case syntax.TokenWhile:
			t.errorfAt(token, "while is not supported; use each ... in ... for iteration")
		case syntax.TokenFor, syntax.TokenEach:
			return t.parseFor(token)
		case syntax.TokenCase:
			return t.parseCase(token)
		case syntax.TokenCaseWhen:
			t.errorfAt(token, `"when" must be a direct child of a case block`)
		case syntax.TokenCaseDefault:
			t.errorfAt(token, `"default" must be a direct child of a case block`)
		case syntax.TokenBlock, syntax.TokenBlockPrepend, syntax.TokenBlockAppend:
			if t.mixinDepth > 0 {
				t.errorfAt(token, "a named template-inheritance block cannot be declared inside a mixin definition; use bare `block` for caller content")
			}
			return t.parseBlock(token)
		case syntax.TokenMixinCall:
			return t.parseMixinUse(token)
		case syntax.TokenInclude:
			return t.parseInclude(token)
		case syntax.TokenDoctype:
			raw := strings.TrimSpace(token.Val)
			head := raw
			if i := strings.IndexAny(head, " \t"); i >= 0 {
				head = head[:i]
			}
			if head == "xml" {
				if raw != "xml" {
					t.errorfAt(token, "doctype xml does not accept arguments; use `doctype xml`")
				}
				if !t.isXML() {
					t.errorfAt(token, "doctype xml requires XML output mode; compile with jade.New(fsys, jade.WithOutputMode(jade.OutputXML))")
				}
			}
			return ast.NewDoctype(t.source, token.Pos, token.Val)
		case syntax.TokenFilter:
			return t.parseFilter(token)
		case syntax.TokenAttrSpread:
			t.errorfAt(token, "&attributes must follow a tag")
		case syntax.TokenError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			t.errorfAt(token, "unexpected token %q (type %s)", token.Val, token.Typ)
		}
	}
}

// parseFilter consumes a filter statement, gathers its optional subfilter,
// raw arguments and body, and runs the registered server-side Go filter at
// compile time. The filter's trusted HTML is stored in a filter node and
// emitted through safeHTML. `:go` is always rejected because code generation is
// retired (decision-7); an unknown filter is a source-located diagnostic.
func (t *tree) parseFilter(tk syntax.Token) ast.Node {
	if t.isXML() {
		t.errorfAt(tk, "filters are not supported in XML output mode: filter output is trusted HTML, not guaranteed to be well-formed XML")
	}
	var in FilterInput
Loop:
	for {
		token := t.nextNonSpace()
		switch token.Typ {
		case syntax.TokenFilterSubf:
			in.Subfilter = token.Val
		case syntax.TokenFilterArgs:
			in.Args = token.Val
		case syntax.TokenFilterText:
			in.Body = dedentFilterBody(token.Val)
			break Loop
		case syntax.TokenError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			t.backup()
			break Loop
		}
	}
	if tk.Val == "go" {
		t.errorfAt(tk, ":go filter is not supported; Go code generation is retired")
	}
	filter, ok := t.filters[tk.Val]
	if !ok || filter == nil {
		t.errorfAt(tk, "unknown filter :%s; register a server-side filter with jade.WithFilter", tk.Val)
	}
	html, err := invokeFilter(filter, in)
	if err != nil {
		t.errorfAtCause(tk, err, "filter :%s: %v", tk.Val, err)
	}
	return ast.NewFilter(t.source, tk.Pos, tk.Val, string(html))
}

func (t *tree) parseTag(tk syntax.Token) ast.Node {
	if t.isXML() {
		switch strings.ToLower(tk.Val) {
		case "script", "style":
			t.errorfAt(tk, "element %q is not supported in XML output mode: html/template treats it as a raw JS/CSS context and cannot XML-escape its content; use a non-script element or a raw XML line", tk.Val)
		}
	}
	var (
		deep = tk.Depth
		tag  = ast.NewTag(t.source, tk.Pos, tk.Val, tk.Typ)
	)
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.Depth > deep:
			if tag.TagType == syntax.TokenTagVoid || tag.TagType == syntax.TokenTagVoidInline {
				break Loop
			}
			tag.Append(t.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenClass:
				tag.Attr("class", `"`+token.Val+`"`, false)
			case syntax.TokenID:
				tag.Attr("id", `"`+token.Val+`"`, false)
			case syntax.TokenAttrStart:
				t.parseAttributes(tag, `"`)
			case syntax.TokenAttrSpread:
				if t.isXML() {
					t.errorfAt(token, "&attributes is not supported in XML output mode: attribute spread follows HTML attribute rules; write XML attributes explicitly")
				}
				expr := strings.TrimSpace(token.Val)
				if expr == "" {
					t.errorfAt(token, "&attributes is missing an expression")
				}
				tag.Spreads = append(tag.Spreads, ast.AttrSpread{Expr: expr, Pos: token.Pos})
			case syntax.TokenTagEnd:
				tag.TagType = syntax.TokenTagVoid
				return tag
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()
	return tag
}

type pAttr interface {
	Attr(string, string, bool)
	AttrPos(string, string, bool, syntax.Pos)
}

func (t *tree) parseAttributes(tag pAttr, qw string) {
	var (
		aname string
		equal bool
		// unesc is the unescape flag of the attribute value currently being
		// collected, not of the whole list. A pending attribute is flushed
		// with the flag that belonged to its own '=' or '!=' token, so mixing
		// `=` and `!=` attributes (in either order) cannot mislabel a
		// neighbouring attribute.
		unesc    bool
		stack    = make([]string, 0, 4)
		stackPos = make([]syntax.Pos, 0, 4)
	)
	flush := func(name, value string, p syntax.Pos) {
		tag.AttrPos(name, value, unesc, p)
	}
	for {
		switch token := t.next(); token.Typ {
		case syntax.TokenAttrSpace:
			// skip
		case syntax.TokenAttr:
			// Backslash-escaped interpolation is literal text and is validated
			// as a well-formed escape. Unescaped interpolation is parsed and
			// bound by the binding pass once the complete attribute value (and
			// its source position) is known; mixin arguments (qw == "") keep
			// their literal handling.
			if ast.IsQuoteQuoted(token.Val) {
				if _, ok := ast.AttrLiteral(token.Val); ok {
					_, _, badOffset, badSigil, malformed := scanAttrInterpolation(token.Val)
					if malformed {
						bad := token
						bad.Pos = token.Pos + syntax.Pos(badOffset)
						bad.Val = token.Val[badOffset:]
						t.errorfAt(bad, "unterminated escaped interpolation (\\%c{...}): expected '}'", rune(badSigil))
					}
				}
			}
			switch {
			case aname == "":
				aname = token.Val
			case aname != "" && !equal:
				flush(aname, qw+aname+qw, token.Pos)
				aname = token.Val
				unesc = false
			case aname != "" && equal:
				// A complete quoted value ends the attribute, so a following
				// bare attribute name starts a new one. Without this,
				// `input(type='checkbox' checked)` merges the boolean
				// attribute into the value expression and emits invalid
				// template source. The value must be the whole collected
				// value so an expression tail such as `Count ? "many" : "few"`
				// is never split.
				if len(stack) == 1 && isBareAttrName(token.Val) {
					if _, prevLiteral := ast.AttrLiteral(stack[0]); prevLiteral {
						flush(aname, stack[0], stackPos[0])
						aname = token.Val
						stack = stack[:0]
						stackPos = stackPos[:0]
						equal = false
						unesc = false
						continue
					}
				}
				stack = append(stack, token.Val)
				stackPos = append(stackPos, token.Pos)
			}
		case syntax.TokenAttrEqual, syntax.TokenAttrEqualUn:
			newUnesc := token.Typ == syntax.TokenAttrEqualUn
			equal = true
			switch len_stack := len(stack); {
			case len_stack == 0 && aname != "":
				// skip
			case len_stack > 1 && aname != "":
				flush(aname, strings.Join(stack[:len_stack-1], " "), stackPos[0])

				aname = stack[len_stack-1]
				stack = stack[:0]
				stackPos = stackPos[:0]
			case len_stack == 1 && aname == "":
				aname = stack[0]
				stack = stack[:0]
				stackPos = stackPos[:0]
			default:
				t.errorfAt(token, "unexpected '=' in attribute list")
			}
			unesc = newUnesc
		case syntax.TokenAttrComma:
			equal = false
			switch len_stack := len(stack); {
			case len_stack > 0 && aname != "":
				flush(aname, strings.Join(stack, " "), stackPos[0])
				aname = ""
				stack = stack[:0]
				stackPos = stackPos[:0]
			case len_stack == 0 && aname != "":
				flush(aname, qw+aname+qw, token.Pos)
				aname = ""
			}
			unesc = false
		case syntax.TokenAttrEnd:
			switch len_stack := len(stack); {
			case len_stack > 0 && aname != "":
				flush(aname, strings.Join(stack, " "), stackPos[0])
			case len_stack > 0 && aname == "":
				for i, a := range stack {
					p := syntax.Pos(0)
					if i < len(stackPos) {
						p = stackPos[i]
					}
					tag.AttrPos(a, a, unesc, p)
				}
			case len_stack == 0 && aname != "":
				flush(aname, qw+aname+qw, token.Pos)
			}
			return
		case syntax.TokenError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			t.errorfAt(token, "unexpected %q in attribute list", token.Val)
		}
	}
}

// isBareAttrName reports whether s can be a new attribute name in a
// space-separated attribute list. Names include client-side forms such as
// `:class`, `@click.stop` and `hx-on::after-request`.
func isBareAttrName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '_', c == ':', c == '@', c == '-', c == '.':
		case i > 0 && c >= '0' && c <= '9':
		default:
			return false
		}
	}
	return true
}

func (t *tree) parseIf(tk syntax.Token) ast.Node {
	var (
		deep = tk.Depth
		cond = ast.NewCond(t.source, tk.Pos, tk.Val, tk.Typ)
	)
	if isBlockPresence(tk.Val) && t.mixinDepth == 0 {
		t.errorfAt(tk, "the %q presence test is only valid inside a mixin definition", strings.TrimSpace(tk.Val))
	}
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.Depth > deep:
			cond.Append(t.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenElse:
				ni := t.peek()
				if ni.Typ == syntax.TokenIf {
					token = t.next()
					cond.Append(ast.NewCode(t.source, token.Pos, token.Val, syntax.TokenElseIf))
				} else {
					cond.Append(ast.NewCode(t.source, token.Pos, token.Val, token.Typ))
				}
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()
	return cond
}

func (t *tree) parseFor(tk syntax.Token) ast.Node {
	var (
		deep = tk.Depth
		cond = ast.NewCond(t.source, tk.Pos, tk.Val, tk.Typ)
	)
	if _, _, src, ok := cond.ParseForArgs(); !ok || strings.TrimSpace(src) == "" {
		t.errorfAt(tk, "malformed %s: expected %q or %q", strings.ToLower(tk.Typ.String()), "val in expr", "val, key in expr")
	}
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.Depth > deep:
			cond.Append(t.hub(token))
		case token.Depth == deep:
			if token.Typ == syntax.TokenElse {
				cond.CondType = syntax.TokenForIfNotContain
				cond.Append(ast.NewCode(t.source, token.Pos, token.Val, syntax.TokenForElse))
			} else {
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()
	return cond
}

// parseCase parses a Pug case block: one case expression, one or more when
// branches and an optional default branch. See ast.Case and internal/emit for
// the emitted equality chain; the construct is a server-side switch, not JavaScript.
//
// Every malformed shape is a source-located diagnostic rather than silently
// dropped or wrongly emitted output: a case with no when branch, a when after
// the default, a missing when value, several values in one when, a comment at
// branch level, and anything else directly inside the case body. A when
// or default outside a case block is diagnosed where it appears (hub).
func (t *tree) parseCase(tk syntax.Token) ast.Node {
	var (
		deep = tk.Depth
		c    = ast.NewCase(t.source, tk.Pos, tk.Val)
	)
	for {
		token := t.nextNonSpace()
		if token.Depth <= deep {
			// A dedent, a sibling at the case's own level, or EOF ends the block.
			// Backup so the caller sees the token again.
			t.backup()
			break
		}
		switch token.Typ {
		case syntax.TokenCaseWhen:
			if c.HasDefault {
				t.errorfAt(token, `when after default is unreachable; write the default branch last`)
			}
			if strings.TrimSpace(token.Val) == "" {
				t.errorfAt(token, "when is missing a value")
			}
			if hasTopLevelComma(token.Val) {
				t.errorfAt(token, `multiple when values are not supported; write one when branch per value`)
			}
			c.AppendWhen(&ast.CaseBranch{Pos: token.Pos, Cond: token.Val, Nodes: t.parseCaseBody(token)})
		case syntax.TokenCaseDefault:
			if c.HasDefault {
				t.errorfAt(token, "duplicate default branch in case block")
			}
			c.AppendDefault(t.parseCaseBody(token))
		case syntax.TokenError:
			// A lexer error (for example inconsistent indentation) must surface as
			// itself, not as a case-body shape error that hides the real problem.
			t.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		case syntax.TokenComment:
			t.errorfAt(token, "a comment cannot appear directly inside a case block; move it above the case or inside a branch")
		default:
			t.errorfAt(token, "case body must be a when or default branch, not %q", token.Val)
		}
	}
	if len(c.Branches) == 0 {
		t.errorfAt(tk, "case needs at least one when branch")
	}
	return c
}

// parseCaseBody collects the body of one when or default branch: every node
// indented deeper than the branch head.
func (t *tree) parseCaseBody(head syntax.Token) []ast.Node {
	var nodes []ast.Node
	for {
		token := t.nextNonSpace()
		if token.Depth <= head.Depth {
			t.backup()
			return nodes
		}
		nodes = append(nodes, t.hub(token))
	}
}

// hasTopLevelComma reports whether s has a comma outside quotes and brackets.
// Pug allows `when a, b` to mean several candidate values; the compiler
// supports one value per when branch, so the shape is diagnosed instead of
// emitting an expression that html/template would reject.
func hasTopLevelComma(s string) bool {
	var (
		depth int
		quote byte
	)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == '\\' && quote != '`' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			if depth > 0 {
				depth--
			}
		case c == ',' && depth == 0:
			return true
		}
	}
	return false
}

func (t *tree) parseMixin(tk syntax.Token) *ast.Mixin {
	var (
		deep  = tk.Depth
		mixin = ast.NewMixin(t.source, tk.Pos)
	)
	t.mixinDepth++
	defer func() { t.mixinDepth-- }()
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.Depth > deep:
			mixin.Append(t.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenAttrStart:
				t.parseAttributes(mixin, "")
			case syntax.TokenAttrSpread:
				t.errorfAt(token, "&attributes is only supported on tags, not mixin calls")
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()
	mixin.Name = tk.Val
	(&lowerer{tree: t}).validateDefinition(mixin)
	return mixin
}

func (t *tree) parseMixinUse(tk syntax.Token) ast.Node {
	tMix, ok := t.mixin[tk.Val]
	if !ok {
		t.errorfAt(tk, "mixin %q must be declared before use", tk.Val)
	}
	call := ast.NewMixinCall(t.source, tk.Pos, tk.Val, tMix)
	deep := tk.Depth
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.Depth > deep:
			call.AppendToBlock(t.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenAttrStart:
				t.parseAttributes(call, "")
			case syntax.TokenAttrSpread:
				t.errorfAt(token, "&attributes is only supported on tags, not mixin calls")
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()
	rawCodes := append([]string(nil), call.AttrCode...)
	if _, _, _, err := resolveMixinArgs(tk.Val, tMix, rawCodes); err != nil {
		t.errorfAt(tk, "%s", err)
	}
	return call
}

func (t *tree) parseBlock(tk syntax.Token) *ast.Block {
	block := ast.NewList(t.source, tk.Pos)
	for {
		token := t.nextNonSpace()
		if token.Depth > tk.Depth {
			block.Append(t.hub(token))
		} else {
			break
		}
	}
	t.backup()
	var suf string
	switch tk.Typ {
	case syntax.TokenBlockPrepend:
		suf = "_prepend"
	case syntax.TokenBlockAppend:
		suf = "_append"
	}
	t.block[tk.Val+suf] = block
	*t.blockOrder = append(*t.blockOrder, block)
	return ast.NewBlock(t.source, tk.Pos, tk.Val, tk.Typ)
}

func (t *tree) parseInclude(tk syntax.Token) *ast.List {
	switch ext := path.Ext(pathKey(tk.Val)); ext {
	case ".jade", ".pug", "":
		return t.parseSubFile(tk)
	case ".js", ".css", ".tpl", ".md":
		// Raw includes are inlined verbatim; they are never compiled as Pug.
		_, bb, err := t.resolveInclude(tk.Val)
		if err != nil {
			t.errorfAtCause(tk, err, "include %q: %v", tk.Val, err)
		}
		ln := ast.NewList(t.source, tk.Pos)
		// Raw includes are verbatim content, not escaped Pug text. Mark them
		// like raw markup lines so XML output mode emits them as trusted raw
		// XML while HTML output mode keeps the same passthrough emission.
		ln.Append(ast.NewText(t.source, tk.Pos, bb, syntax.TokenHTMLTag))
		return ln
	default:
		t.errorfAt(tk, "include %q: file extension %q is not supported", tk.Val, ext)
		return nil
	}
}

// parseSubFile parses an included or extended Pug file into this tree. Blocks
// and mixins are shared with the sub-template so an extending page composes
// with its layout. Diagnostics from the sub-template keep their own file and
// line instead of being wrapped in the caller's position.
func (t *tree) parseSubFile(tk syntax.Token) *ast.List {
	resolved, bb, err := t.resolveInclude(tk.Val)
	if err != nil {
		t.errorfAtCause(tk, err, "%s %q: %v", includeVerb(tk.Typ), tk.Val, err)
	}
	for _, seen := range t.stack {
		if seen == resolved {
			chain := append(append([]string(nil), t.stack...), resolved)
			t.errorfAt(tk, "%s cycle: %s", includeVerb(tk.Typ), strings.Join(chain, " -> "))
		}
	}

	incTree := newTree(resolved)
	incTree.block = t.block
	incTree.mixin = t.mixin
	incTree.blockOrder = t.blockOrder
	incTree.fsys = t.fsys
	incTree.mode = t.mode
	if t.filters != nil {
		incTree.filters = t.filters
	}
	incTree.stack = append(append([]string(nil), t.stack...), resolved)
	// An include inside a mixin definition is part of that definition's body,
	// so a bare `block` in the included file is the mixin block placeholder.
	incTree.mixinDepth = t.mixinDepth

	if _, err := incTree.Parse(bb); err != nil {
		t.abort(err)
	}
	return incTree.Root
}

// includeVerb returns the source keyword for an include or extends token.
func includeVerb(t syntax.TokenType) string {
	if t == syntax.TokenExtends {
		return "extends"
	}
	return "include"
}

// resolveInclude resolves path relative to the current template's directory,
// preferring the canonical .pug extension over the .jade alias when the path
// has no extension. It returns the resolved path and the file's bytes.
func (t *tree) resolveInclude(p string) (string, []byte, error) {
	joined := t.resolvePath(p)
	if path.Ext(joined) != "" {
		bb, err := readFile(joined, t.fsys)
		return joined, bb, err
	}
	var missing error
	for _, ext := range []string{".pug", ".jade"} {
		bb, err := readFile(joined+ext, t.fsys)
		if err == nil {
			return joined + ext, bb, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return joined, nil, err
		}
		missing = err
	}
	return joined, nil, fmt.Errorf("no %s.pug or %s.jade file found (%w)", joined, joined, missing)
}

// resolvePath resolves an include or extends path relative to the template
// that contains it. Paths use slash separators and are cleaned so include-cycle
// detection compares resolved paths rather than their spelling.
func (t *tree) resolvePath(p string) string {
	base := t.path
	if base == "" {
		base = pathKey(t.Name)
	}
	return pathKey(path.Join(path.Dir(base), p))
}

// pathKey normalises a template path so include-cycle detection compares
// resolved paths rather than their spelling.
func pathKey(p string) string {
	return path.Clean(filepath.ToSlash(p))
}

// readFile reads a template or raw include through fsys. A nil filesystem
// means the OS, which is what the package-level Parse API has always used.
func readFile(fname string, fsys fs.FS) ([]byte, error) {
	if fsys == nil {
		return ReadFunc(fname)
	}
	return fs.ReadFile(fsys, fsPath(fname))
}

// fsPath turns a resolved template path into an fs.FS path: slash-separated,
// relative to the filesystem root and clean. It never escapes upwards because
// include paths are joined relative to the including template.
func fsPath(name string) string {
	p := pathKey(name)
	p = strings.TrimPrefix(p, "/")
	if p == "" || p == "." {
		return "."
	}
	return p
}
