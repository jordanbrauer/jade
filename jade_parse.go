package jade

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

func (t *tree) topParse() {
	t.Root = t.newList(t.peek().pos)
	var (
		ext   bool
		token = t.nextNonSpace()
	)
	if token.typ == itemExtends {
		ext = true
		t.Root.append(t.parseSubFile(token))
		token = t.nextNonSpace()
	}
	for {
		switch token.typ {
		case itemInclude:
			t.Root.append(t.parseInclude(token))
		case itemBlock, itemBlockPrepend, itemBlockAppend:
			if ext {
				t.parseBlock(token)
			} else {
				t.Root.append(t.parseBlock(token))
			}
		case itemMixin:
			t.mixin[token.val] = t.parseMixin(token)
		case itemEOF:
			return
		case itemExtends:
			t.errorfAt(token, `declaration of template inheritance ("extends") must be the first statement in the file; there can be only one extends per file`)
		case itemError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.val))
		default:
			if ext {
				t.errorfAt(token, `only include, named blocks and mixins can appear at the top level of an extending template`)
			}
			t.Root.append(t.hub(token))
		}
		token = t.nextNonSpace()
	}
}

func (t *tree) hub(token item) (n node) {
	for {
		switch token.typ {
		case itemDiv:
			token.val = "div"
			fallthrough
		case itemTag, itemTagInline, itemTagVoid, itemTagVoidInline:
			return t.parseTag(token)
		case itemText:
			return t.newText(token.pos, t.unescapeTextInterpolation(token), token.typ)
		case itemComment, itemHTMLTag:
			return t.newText(token.pos, []byte(token.val), token.typ)
		case itemCode:
			t.errorfAt(token, "unbuffered code is not supported yet; use a data field or a template function")
		case itemCodeBuffered, itemCodeUnescaped:
			if strings.TrimSpace(token.val) == "" {
				t.errorfAt(token, "buffered code is missing an expression")
			}
			return t.newCode(token.pos, token.val, token.typ)
		case itemMixinBlock:
			if t.mixinDepth == 0 {
				t.errorfAt(token, "block can only be used inside a mixin definition; name it to declare a template-inheritance block")
			}
			return t.newMixinBlock(token.pos)
		case itemIf, itemUnless:
			return t.parseIf(token)
		case itemWhile:
			t.errorfAt(token, "while is not supported; use each ... in ... for iteration")
		case itemFor, itemEach:
			return t.parseFor(token)
		case itemCase:
			return t.parseCase(token)
		case itemCaseWhen:
			t.errorfAt(token, `"when" must be a direct child of a case block`)
		case itemCaseDefault:
			t.errorfAt(token, `"default" must be a direct child of a case block`)
		case itemBlock, itemBlockPrepend, itemBlockAppend:
			if t.mixinDepth > 0 {
				t.errorfAt(token, "a named template-inheritance block cannot be declared inside a mixin definition; use bare `block` for caller content")
			}
			return t.parseBlock(token)
		case itemMixinCall:
			return t.parseMixinUse(token)
		case itemInclude:
			return t.parseInclude(token)
		case itemDoctype:
			raw := strings.TrimSpace(token.val)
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
			return t.newDoctype(token.pos, token.val)
		case itemFilter:
			return t.parseFilter(token)
		case itemAttrSpread:
			t.errorfAt(token, "&attributes must follow a tag")
		case itemError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.val))
		default:
			t.errorfAt(token, "unexpected token %q (type %s)", token.val, token.typ)
		}
	}
}

// parseFilter consumes a filter statement, gathers its optional subfilter,
// raw arguments and body, and runs the registered server-side Go filter at
// compile time. The filter's trusted HTML is stored in a filter node and
// emitted through safeHTML. `:go` is always rejected because code generation is
// retired (decision-7); an unknown filter is a source-located diagnostic.
func (t *tree) parseFilter(tk item) node {
	if t.isXML() {
		t.errorfAt(tk, "filters are not supported in XML output mode: filter output is trusted HTML, not guaranteed to be well-formed XML")
	}
	var in FilterInput
Loop:
	for {
		token := t.nextNonSpace()
		switch token.typ {
		case itemFilterSubf:
			in.Subfilter = token.val
		case itemFilterArgs:
			in.Args = token.val
		case itemFilterText:
			in.Body = dedentFilterBody(token.val)
			break Loop
		case itemError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.val))
		default:
			t.backup()
			break Loop
		}
	}
	if tk.val == "go" {
		t.errorfAt(tk, ":go filter is not supported; Go code generation is retired")
	}
	filter, ok := t.filters[tk.val]
	if !ok || filter == nil {
		t.errorfAt(tk, "unknown filter :%s; register a server-side filter with jade.WithFilter", tk.val)
	}
	html, err := invokeFilter(filter, in)
	if err != nil {
		t.errorfAtCause(tk, err, "filter :%s: %v", tk.val, err)
	}
	return t.newFilter(tk.pos, tk.val, html)
}

func (t *tree) parseTag(tk item) node {
	if t.isXML() {
		switch strings.ToLower(tk.val) {
		case "script", "style":
			t.errorfAt(tk, "element %q is not supported in XML output mode: html/template treats it as a raw JS/CSS context and cannot XML-escape its content; use a non-script element or a raw XML line", tk.val)
		}
	}
	var (
		deep = tk.depth
		tag  = t.newTag(tk.pos, tk.val, tk.typ)
	)
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.depth > deep:
			if tag.tagType == itemTagVoid || tag.tagType == itemTagVoidInline {
				break Loop
			}
			tag.append(t.hub(token))
		case token.depth == deep:
			switch token.typ {
			case itemClass:
				tag.attr("class", `"`+token.val+`"`, false)
			case itemID:
				tag.attr("id", `"`+token.val+`"`, false)
			case itemAttrStart:
				t.parseAttributes(tag, `"`)
			case itemAttrSpread:
				if t.isXML() {
					t.errorfAt(token, "&attributes is not supported in XML output mode: attribute spread follows HTML attribute rules; write XML attributes explicitly")
				}
				expr := strings.TrimSpace(token.val)
				if expr == "" {
					t.errorfAt(token, "&attributes is missing an expression")
				}
				tag.Spreads = append(tag.Spreads, attrSpread{Expr: expr, Pos: token.pos})
			case itemTagEnd:
				tag.tagType = itemTagVoid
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
	attr(string, string, bool)
	attrPos(string, string, bool, pos)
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
		stackPos = make([]pos, 0, 4)
	)
	flush := func(name, value string, p pos) {
		tag.attrPos(name, value, unesc, p)
	}
	for {
		switch token := t.next(); token.typ {
		case itemAttrSpace:
			// skip
		case itemAttr:
			// Backslash-escaped interpolation is literal text and is validated
			// as a well-formed escape. Unescaped interpolation is parsed and
			// bound by the binding pass once the complete attribute value (and
			// its source position) is known; mixin arguments (qw == "") keep
			// their literal handling.
			if isQuoteQuoted(token.val) {
				if _, ok := attrLiteral(token.val); ok {
					_, _, badOffset, badSigil, malformed := scanAttrInterpolation(token.val)
					if malformed {
						bad := token
						bad.pos = token.pos + pos(badOffset)
						bad.val = token.val[badOffset:]
						t.errorfAt(bad, "unterminated escaped interpolation (\\%c{...}): expected '}'", rune(badSigil))
					}
				}
			}
			switch {
			case aname == "":
				aname = token.val
			case aname != "" && !equal:
				flush(aname, qw+aname+qw, token.pos)
				aname = token.val
				unesc = false
			case aname != "" && equal:
				// A complete quoted value ends the attribute, so a following
				// bare attribute name starts a new one. Without this,
				// `input(type='checkbox' checked)` merges the boolean
				// attribute into the value expression and emits invalid
				// template source. The value must be the whole collected
				// value so an expression tail such as `Count ? "many" : "few"`
				// is never split.
				if len(stack) == 1 && isBareAttrName(token.val) {
					if _, prevLiteral := attrLiteral(stack[0]); prevLiteral {
						flush(aname, stack[0], stackPos[0])
						aname = token.val
						stack = stack[:0]
						stackPos = stackPos[:0]
						equal = false
						unesc = false
						continue
					}
				}
				stack = append(stack, token.val)
				stackPos = append(stackPos, token.pos)
			}
		case itemAttrEqual, itemAttrEqualUn:
			newUnesc := token.typ == itemAttrEqualUn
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
		case itemAttrComma:
			equal = false
			switch len_stack := len(stack); {
			case len_stack > 0 && aname != "":
				flush(aname, strings.Join(stack, " "), stackPos[0])
				aname = ""
				stack = stack[:0]
				stackPos = stackPos[:0]
			case len_stack == 0 && aname != "":
				flush(aname, qw+aname+qw, token.pos)
				aname = ""
			}
			unesc = false
		case itemAttrEnd:
			switch len_stack := len(stack); {
			case len_stack > 0 && aname != "":
				flush(aname, strings.Join(stack, " "), stackPos[0])
			case len_stack > 0 && aname == "":
				for i, a := range stack {
					p := pos(0)
					if i < len(stackPos) {
						p = stackPos[i]
					}
					tag.attrPos(a, a, unesc, p)
				}
			case len_stack == 0 && aname != "":
				flush(aname, qw+aname+qw, token.pos)
			}
			return
		case itemError:
			t.errorfAt(token, "%s", strings.TrimSpace(token.val))
		default:
			t.errorfAt(token, "unexpected %q in attribute list", token.val)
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

func (t *tree) parseIf(tk item) node {
	var (
		deep = tk.depth
		cond = t.newCond(tk.pos, tk.val, tk.typ)
	)
	if isBlockPresence(tk.val) && t.mixinDepth == 0 {
		t.errorfAt(tk, "the %q presence test is only valid inside a mixin definition", strings.TrimSpace(tk.val))
	}
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.depth > deep:
			cond.append(t.hub(token))
		case token.depth == deep:
			switch token.typ {
			case itemElse:
				ni := t.peek()
				if ni.typ == itemIf {
					token = t.next()
					cond.append(t.newCode(token.pos, token.val, itemElseIf))
				} else {
					cond.append(t.newCode(token.pos, token.val, token.typ))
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

func (t *tree) parseFor(tk item) node {
	var (
		deep = tk.depth
		cond = t.newCond(tk.pos, tk.val, tk.typ)
	)
	if _, _, src, ok := cond.parseForArgs(); !ok || strings.TrimSpace(src) == "" {
		t.errorfAt(tk, "malformed %s: expected %q or %q", strings.ToLower(tk.typ.String()), "val in expr", "val, key in expr")
	}
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.depth > deep:
			cond.append(t.hub(token))
		case token.depth == deep:
			if token.typ == itemElse {
				cond.condType = itemForIfNotContain
				cond.append(t.newCode(token.pos, token.val, itemForElse))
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
// branches and an optional default branch. See caseNode for the emitted
// equality chain; the construct is a server-side switch, not JavaScript.
//
// Every malformed shape is a source-located diagnostic rather than silently
// dropped or wrongly emitted output: a case with no when branch, a when after
// the default, a missing when value, several values in one when, a comment at
// branch level, and anything else directly inside the case body. A when
// or default outside a case block is diagnosed where it appears (hub).
func (t *tree) parseCase(tk item) node {
	var (
		deep = tk.depth
		c    = t.newCase(tk.pos, tk.val)
	)
	for {
		token := t.nextNonSpace()
		if token.depth <= deep {
			// A dedent, a sibling at the case's own level, or EOF ends the block.
			// Backup so the caller sees the token again.
			t.backup()
			break
		}
		switch token.typ {
		case itemCaseWhen:
			if c.hasDefault {
				t.errorfAt(token, `when after default is unreachable; write the default branch last`)
			}
			if strings.TrimSpace(token.val) == "" {
				t.errorfAt(token, "when is missing a value")
			}
			if hasTopLevelComma(token.val) {
				t.errorfAt(token, `multiple when values are not supported; write one when branch per value`)
			}
			c.appendWhen(&caseBranch{pos: token.pos, cond: token.val, Nodes: t.parseCaseBody(token)})
		case itemCaseDefault:
			if c.hasDefault {
				t.errorfAt(token, "duplicate default branch in case block")
			}
			c.appendDefault(t.parseCaseBody(token))
		case itemError:
			// A lexer error (for example inconsistent indentation) must surface as
			// itself, not as a case-body shape error that hides the real problem.
			t.errorfAt(token, "%s", strings.TrimSpace(token.val))
		case itemComment:
			t.errorfAt(token, "a comment cannot appear directly inside a case block; move it above the case or inside a branch")
		default:
			t.errorfAt(token, "case body must be a when or default branch, not %q", token.val)
		}
	}
	if len(c.Branches) == 0 {
		t.errorfAt(tk, "case needs at least one when branch")
	}
	return c
}

// parseCaseBody collects the body of one when or default branch: every node
// indented deeper than the branch head.
func (t *tree) parseCaseBody(head item) []node {
	var nodes []node
	for {
		token := t.nextNonSpace()
		if token.depth <= head.depth {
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

func (t *tree) parseMixin(tk item) *mixinNode {
	var (
		deep  = tk.depth
		mixin = t.newMixin(tk.pos)
	)
	t.mixinDepth++
	defer func() { t.mixinDepth-- }()
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.depth > deep:
			mixin.append(t.hub(token))
		case token.depth == deep:
			switch token.typ {
			case itemAttrStart:
				t.parseAttributes(mixin, "")
			case itemAttrSpread:
				t.errorfAt(token, "&attributes is only supported on tags, not mixin calls")
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()
	declared := make(map[string]bool, len(mixin.AttrName))
	for _, name := range mixin.AttrName {
		declared[strings.TrimLeft(name, ".")] = true
	}
	validateBlockPresence(mixin.Nodes, declared)
	for i, name := range mixin.AttrName {
		if !strings.HasPrefix(name, "...") {
			continue
		}
		if i != len(mixin.AttrName)-1 {
			t.errorfAt(tk, "rest mixin parameter %q must be the last parameter", name)
		}
		if strings.TrimLeft(name, ".") == "" {
			t.errorfAt(tk, "rest mixin parameter needs a name after '...'")
		}
		if mixin.AttrCode[i] != name {
			t.errorfAt(tk, "rest mixin parameter %q cannot have a default value", name)
		}
	}
	return mixin
}

func (t *tree) parseMixinUse(tk item) node {
	tMix, ok := t.mixin[tk.val]
	if !ok {
		t.errorfAt(tk, "mixin %q must be declared before use", tk.val)
	}
	var (
		deep  = tk.depth
		mixin = tMix.CopyMixin()
	)
	// The copy's body keeps the declaration's tree for diagnostics inside the
	// body, but the use-site argument list and its position belong to the
	// calling template. Without this an argument error in an included mixin use
	// would be reported against the declaration's file and line.
	mixin.tr = t
	mixin.pos = tk.pos
	// CopyMixin retains a use's arguments so a mixin call nested inside a
	// mixin body survives expansion. A declaration copy must start empty so
	// the use-site arguments collected below map onto the declaration names.
	mixin.AttrName = nil
	mixin.AttrCode = nil
	mixin.RestArgs = nil
	mixin.block = nil
Loop:
	for {
		switch token := t.nextNonSpace(); {
		case token.depth > deep:
			mixin.appendToBlock(t.hub(token))
		case token.depth == deep:
			switch token.typ {
			case itemAttrStart:
				t.parseAttributes(mixin, "")
			case itemAttrSpread:
				t.errorfAt(token, "&attributes is only supported on tags, not mixin calls")
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	t.backup()

	use := len(mixin.AttrCode)
	rawCodes := append([]string(nil), mixin.AttrCode...)
	fixedCount := len(tMix.AttrName)
	declRest := false
	if fixedCount > 0 && strings.HasPrefix(tMix.AttrName[fixedCount-1], "...") {
		declRest = true
		fixedCount--
	}

	// Missing fixed arguments are filled with their declaration defaults, but a
	// missing parameter without a default and an extra argument to a mixin
	// without a rest parameter are call-site diagnostics.
	minArgs := 0
	for i := 0; i < fixedCount; i++ {
		if tMix.AttrName[i] == tMix.AttrCode[i] {
			minArgs = i + 1
		}
	}
	if use < minArgs {
		t.errorfAt(tk, "mixin %q needs at least %d argument(s), got %d", tk.val, minArgs, use)
	}
	if !declRest && use > fixedCount {
		t.errorfAt(tk, "mixin %q accepts at most %d argument(s), got %d", tk.val, fixedCount, use)
	}

	codes := make([]string, fixedCount)
	for i := 0; i < fixedCount; i++ {
		if i < use {
			codes[i] = rawCodes[i]
			continue
		}
		if tMix.AttrName[i] != tMix.AttrCode[i] {
			codes[i] = tMix.AttrCode[i]
		} else {
			codes[i] = `""`
		}
	}
	mixin.AttrName = append([]string(nil), tMix.AttrName...)
	mixin.AttrCode = codes
	if declRest {
		var restArgs []string
		if use > fixedCount {
			restArgs = rawCodes[fixedCount:]
		}
		// Keep the raw trailing argument expressions separate so the binder can
		// translate each one in caller scope before building the rest list.
		mixin.RestArgs = append([]string(nil), restArgs...)
		mixin.AttrCode = append(mixin.AttrCode, "")
	}
	// Link the definition's bare `block` placeholders to this call's indented
	// content and evaluate its `if block` presence tests. This happens per use,
	// so one definition can be expanded with different caller blocks.
	mixin.resolveBlocks()
	return mixin
}

func (t *tree) parseBlock(tk item) *blockNode {
	block := t.newList(tk.pos)
	for {
		token := t.nextNonSpace()
		if token.depth > tk.depth {
			block.append(t.hub(token))
		} else {
			break
		}
	}
	t.backup()
	var suf string
	switch tk.typ {
	case itemBlockPrepend:
		suf = "_prepend"
	case itemBlockAppend:
		suf = "_append"
	}
	t.block[tk.val+suf] = block
	return t.newBlock(tk.pos, tk.val, tk.typ)
}

func (t *tree) parseInclude(tk item) *listNode {
	switch ext := path.Ext(pathKey(tk.val)); ext {
	case ".jade", ".pug", "":
		return t.parseSubFile(tk)
	case ".js", ".css", ".tpl", ".md":
		// Raw includes are inlined verbatim; they are never compiled as Pug.
		_, bb, err := t.resolveInclude(tk.val)
		if err != nil {
			t.errorfAtCause(tk, err, "include %q: %v", tk.val, err)
		}
		ln := t.newList(tk.pos)
		// Raw includes are verbatim content, not escaped Pug text. Mark them
		// like raw markup lines so XML output mode emits them as trusted raw
		// XML while HTML output mode keeps the same passthrough emission.
		ln.append(t.newText(tk.pos, bb, itemHTMLTag))
		return ln
	default:
		t.errorfAt(tk, "include %q: file extension %q is not supported", tk.val, ext)
		return nil
	}
}

// parseSubFile parses an included or extended Pug file into this tree. Blocks
// and mixins are shared with the sub-template so an extending page composes
// with its layout. Diagnostics from the sub-template keep their own file and
// line instead of being wrapped in the caller's position.
func (t *tree) parseSubFile(tk item) *listNode {
	resolved, bb, err := t.resolveInclude(tk.val)
	if err != nil {
		t.errorfAtCause(tk, err, "%s %q: %v", includeVerb(tk.typ), tk.val, err)
	}
	for _, seen := range t.stack {
		if seen == resolved {
			chain := append(append([]string(nil), t.stack...), resolved)
			t.errorfAt(tk, "%s cycle: %s", includeVerb(tk.typ), strings.Join(chain, " -> "))
		}
	}

	incTree := newTree(resolved)
	incTree.block = t.block
	incTree.mixin = t.mixin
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
func includeVerb(t itemType) string {
	if t == itemExtends {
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
