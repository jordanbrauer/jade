package parser

import (
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/syntax"
)

func (p *parser) topParse() {
	p.Root = ast.NewList(p.source, p.peek().Pos)
	var (
		ext   bool
		token = p.nextNonSpace()
	)
	if token.Typ == syntax.TokenExtends {
		ext = true
		p.Root.Append(p.parseSubFile(token))
		token = p.nextNonSpace()
	}
	for {
		switch token.Typ {
		case syntax.TokenInclude:
			p.Root.Append(p.parseInclude(token))
		case syntax.TokenBlock, syntax.TokenBlockPrepend, syntax.TokenBlockAppend:
			if ext {
				p.parseBlock(token)
			} else {
				p.Root.Append(p.parseBlock(token))
			}
		case syntax.TokenMixin:
			p.mixin[token.Val] = p.parseMixin(token)
		case syntax.TokenEOF:
			return
		case syntax.TokenExtends:
			p.errorfAt(token, `declaration of template inheritance ("extends") must be the first statement in the file; there can be only one extends per file`)
		case syntax.TokenError:
			p.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			if ext {
				p.errorfAt(token, `only include, named blocks and mixins can appear at the top level of an extending template`)
			}
			p.Root.Append(p.hub(token))
		}
		token = p.nextNonSpace()
	}
}

func (p *parser) hub(token syntax.Token) (n ast.Node) {
	for {
		switch token.Typ {
		case syntax.TokenDiv:
			token.Val = "div"
			fallthrough
		case syntax.TokenTag, syntax.TokenTagInline, syntax.TokenTagVoid, syntax.TokenTagVoidInline:
			return p.parseTag(token)
		case syntax.TokenText:
			return ast.NewText(p.source, token.Pos, p.unescapeTextInterpolation(token), token.Typ)
		case syntax.TokenComment, syntax.TokenHTMLTag:
			return ast.NewText(p.source, token.Pos, []byte(token.Val), token.Typ)
		case syntax.TokenCode:
			p.errorfAt(token, "unbuffered code is not supported yet; use a data field or a template function")
		case syntax.TokenCodeBuffered, syntax.TokenCodeUnescaped:
			if strings.TrimSpace(token.Val) == "" {
				p.errorfAt(token, "buffered code is missing an expression")
			}
			return ast.NewCode(p.source, token.Pos, token.Val, token.Typ)
		case syntax.TokenMixinBlock:
			if p.mixinDepth == 0 {
				p.errorfAt(token, "block can only be used inside a mixin definition; name it to declare a template-inheritance block")
			}
			return ast.NewMixinBlock(p.source, token.Pos)
		case syntax.TokenIf, syntax.TokenUnless:
			return p.parseIf(token)
		case syntax.TokenWhile:
			p.errorfAt(token, "while is not supported; use each ... in ... for iteration")
		case syntax.TokenFor, syntax.TokenEach:
			return p.parseFor(token)
		case syntax.TokenCase:
			return p.parseCase(token)
		case syntax.TokenCaseWhen:
			p.errorfAt(token, `"when" must be a direct child of a case block`)
		case syntax.TokenCaseDefault:
			p.errorfAt(token, `"default" must be a direct child of a case block`)
		case syntax.TokenBlock, syntax.TokenBlockPrepend, syntax.TokenBlockAppend:
			if p.mixinDepth > 0 {
				p.errorfAt(token, "a named template-inheritance block cannot be declared inside a mixin definition; use bare `block` for caller content")
			}
			return p.parseBlock(token)
		case syntax.TokenMixinCall:
			return p.parseMixinUse(token)
		case syntax.TokenInclude:
			return p.parseInclude(token)
		case syntax.TokenDoctype:
			raw := strings.TrimSpace(token.Val)
			head := raw
			if i := strings.IndexAny(head, " \t"); i >= 0 {
				head = head[:i]
			}
			if head == "xml" {
				if raw != "xml" {
					p.errorfAt(token, "doctype xml does not accept arguments; use `doctype xml`")
				}
				if !p.opts.XML {
					p.errorfAt(token, "doctype xml requires XML output mode; compile with jade.New(fsys, jade.WithOutputMode(jade.OutputXML))")
				}
			}
			return ast.NewDoctype(p.source, token.Pos, token.Val)
		case syntax.TokenFilter:
			return p.parseFilter(token)
		case syntax.TokenAttrSpread:
			p.errorfAt(token, "&attributes must follow a tag")
		case syntax.TokenError:
			p.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			p.errorfAt(token, "unexpected token %q (type %s)", token.Val, token.Typ)
		}
	}
}

// parseFilter consumes a filter statement, gathers its optional subfilter,
// raw arguments and body, and runs the registered server-side Go filter at
// compile time. The filter's trusted HTML is stored in a filter node and
// emitted through safeHTML. `:go` is always rejected because code generation is
// retired (decision-7); an unknown filter is a source-located diagnostic.
func (p *parser) parseFilter(tk syntax.Token) ast.Node {
	if p.opts.XML {
		p.errorfAt(tk, "filters are not supported in XML output mode: filter output is trusted HTML, not guaranteed to be well-formed XML")
	}
	var in FilterInput
Loop:
	for {
		token := p.nextNonSpace()
		switch token.Typ {
		case syntax.TokenFilterSubf:
			in.Subfilter = token.Val
		case syntax.TokenFilterArgs:
			in.Args = token.Val
		case syntax.TokenFilterText:
			in.Body = dedentFilterBody(token.Val)
			break Loop
		case syntax.TokenError:
			p.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			p.backup()
			break Loop
		}
	}
	if tk.Val == "go" {
		p.errorfAt(tk, ":go filter is not supported; Go code generation is retired")
	}
	var (
		filter Filter
		ok     bool
	)
	if p.opts.Filters != nil {
		filter, ok = p.opts.Filters(tk.Val)
	}
	if !ok || filter == nil {
		p.errorfAt(tk, "unknown filter :%s; register a server-side filter with jade.WithFilter", tk.Val)
	}
	html, err := invokeFilter(filter, in)
	if err != nil {
		p.errorfAtCause(tk, err, "filter :%s: %v", tk.Val, err)
	}
	return ast.NewFilter(p.source, tk.Pos, tk.Val, html)
}

func (p *parser) parseTag(tk syntax.Token) ast.Node {
	if p.opts.XML {
		switch strings.ToLower(tk.Val) {
		case "script", "style":
			p.errorfAt(tk, "element %q is not supported in XML output mode: html/template treats it as a raw JS/CSS context and cannot XML-escape its content; use a non-script element or a raw XML line", tk.Val)
		}
	}
	var (
		deep = tk.Depth
		tag  = ast.NewTag(p.source, tk.Pos, tk.Val, tk.Typ)
	)
Loop:
	for {
		switch token := p.nextNonSpace(); {
		case token.Depth > deep:
			if tag.TagType == syntax.TokenTagVoid || tag.TagType == syntax.TokenTagVoidInline {
				break Loop
			}
			tag.Append(p.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenClass:
				tag.Attr("class", `"`+token.Val+`"`, false)
			case syntax.TokenID:
				tag.Attr("id", `"`+token.Val+`"`, false)
			case syntax.TokenAttrStart:
				p.parseAttributes(tag, `"`)
			case syntax.TokenAttrSpread:
				if p.opts.XML {
					p.errorfAt(token, "&attributes is not supported in XML output mode: attribute spread follows HTML attribute rules; write XML attributes explicitly")
				}
				expr := strings.TrimSpace(token.Val)
				if expr == "" {
					p.errorfAt(token, "&attributes is missing an expression")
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
	p.backup()
	return tag
}

type pAttr interface {
	Attr(string, string, bool)
	AttrPos(string, string, bool, syntax.Pos)
}

func (p *parser) parseAttributes(tag pAttr, qw string) {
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
	flush := func(name, value string, pos syntax.Pos) {
		tag.AttrPos(name, value, unesc, pos)
	}
	for {
		switch token := p.next(); token.Typ {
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
						p.errorfAt(bad, "unterminated escaped interpolation (\\%c{...}): expected '}'", rune(badSigil))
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
				p.errorfAt(token, "unexpected '=' in attribute list")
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
					pos := syntax.Pos(0)
					if i < len(stackPos) {
						pos = stackPos[i]
					}
					tag.AttrPos(a, a, unesc, pos)
				}
			case len_stack == 0 && aname != "":
				flush(aname, qw+aname+qw, token.Pos)
			}
			return
		case syntax.TokenError:
			p.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		default:
			p.errorfAt(token, "unexpected %q in attribute list", token.Val)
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

func (p *parser) parseIf(tk syntax.Token) ast.Node {
	var (
		deep = tk.Depth
		cond = ast.NewCond(p.source, tk.Pos, tk.Val, tk.Typ)
	)
	if IsBlockPresence(tk.Val) && p.mixinDepth == 0 {
		p.errorfAt(tk, "the %q presence test is only valid inside a mixin definition", strings.TrimSpace(tk.Val))
	}
Loop:
	for {
		switch token := p.nextNonSpace(); {
		case token.Depth > deep:
			cond.Append(p.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenElse:
				ni := p.peek()
				if ni.Typ == syntax.TokenIf {
					token = p.next()
					cond.Append(ast.NewCode(p.source, token.Pos, token.Val, syntax.TokenElseIf))
				} else {
					cond.Append(ast.NewCode(p.source, token.Pos, token.Val, token.Typ))
				}
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	p.backup()
	return cond
}

func (p *parser) parseFor(tk syntax.Token) ast.Node {
	var (
		deep = tk.Depth
		cond = ast.NewCond(p.source, tk.Pos, tk.Val, tk.Typ)
	)
	if _, _, src, ok := cond.ParseForArgs(); !ok || strings.TrimSpace(src) == "" {
		p.errorfAt(tk, "malformed %s: expected %q or %q", strings.ToLower(tk.Typ.String()), "val in expr", "val, key in expr")
	}
Loop:
	for {
		switch token := p.nextNonSpace(); {
		case token.Depth > deep:
			cond.Append(p.hub(token))
		case token.Depth == deep:
			if token.Typ == syntax.TokenElse {
				cond.CondType = syntax.TokenForIfNotContain
				cond.Append(ast.NewCode(p.source, token.Pos, token.Val, syntax.TokenForElse))
			} else {
				break Loop
			}
		default:
			break Loop
		}
	}
	p.backup()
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
func (p *parser) parseCase(tk syntax.Token) ast.Node {
	var (
		deep = tk.Depth
		c    = ast.NewCase(p.source, tk.Pos, tk.Val)
	)
	for {
		token := p.nextNonSpace()
		if token.Depth <= deep {
			// A dedent, a sibling at the case's own level, or EOF ends the block.
			// Backup so the caller sees the token again.
			p.backup()
			break
		}
		switch token.Typ {
		case syntax.TokenCaseWhen:
			if c.HasDefault {
				p.errorfAt(token, `when after default is unreachable; write the default branch last`)
			}
			if strings.TrimSpace(token.Val) == "" {
				p.errorfAt(token, "when is missing a value")
			}
			if hasTopLevelComma(token.Val) {
				p.errorfAt(token, `multiple when values are not supported; write one when branch per value`)
			}
			c.AppendWhen(&ast.CaseBranch{Pos: token.Pos, Cond: token.Val, Nodes: p.parseCaseBody(token)})
		case syntax.TokenCaseDefault:
			if c.HasDefault {
				p.errorfAt(token, "duplicate default branch in case block")
			}
			c.AppendDefault(p.parseCaseBody(token))
		case syntax.TokenError:
			// A lexer error (for example inconsistent indentation) must surface as
			// itself, not as a case-body shape error that hides the real problem.
			p.errorfAt(token, "%s", strings.TrimSpace(token.Val))
		case syntax.TokenComment:
			p.errorfAt(token, "a comment cannot appear directly inside a case block; move it above the case or inside a branch")
		default:
			p.errorfAt(token, "case body must be a when or default branch, not %q", token.Val)
		}
	}
	if len(c.Branches) == 0 {
		p.errorfAt(tk, "case needs at least one when branch")
	}
	return c
}

// parseCaseBody collects the body of one when or default branch: every node
// indented deeper than the branch head.
func (p *parser) parseCaseBody(head syntax.Token) []ast.Node {
	var nodes []ast.Node
	for {
		token := p.nextNonSpace()
		if token.Depth <= head.Depth {
			p.backup()
			return nodes
		}
		nodes = append(nodes, p.hub(token))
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

func (p *parser) parseMixin(tk syntax.Token) *ast.Mixin {
	var (
		deep  = tk.Depth
		mixin = ast.NewMixin(p.source, tk.Pos)
	)
	p.mixinDepth++
	defer func() { p.mixinDepth-- }()
Loop:
	for {
		switch token := p.nextNonSpace(); {
		case token.Depth > deep:
			mixin.Append(p.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenAttrStart:
				p.parseAttributes(mixin, "")
			case syntax.TokenAttrSpread:
				p.errorfAt(token, "&attributes is only supported on tags, not mixin calls")
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	p.backup()
	mixin.Name = tk.Val
	p.validateDefinition(mixin)
	return mixin
}

func (p *parser) parseMixinUse(tk syntax.Token) ast.Node {
	tMix, ok := p.mixin[tk.Val]
	if !ok {
		p.errorfAt(tk, "mixin %q must be declared before use", tk.Val)
	}
	call := ast.NewMixinCall(p.source, tk.Pos, tk.Val, tMix)
	deep := tk.Depth
Loop:
	for {
		switch token := p.nextNonSpace(); {
		case token.Depth > deep:
			call.AppendToBlock(p.hub(token))
		case token.Depth == deep:
			switch token.Typ {
			case syntax.TokenAttrStart:
				p.parseAttributes(call, "")
			case syntax.TokenAttrSpread:
				p.errorfAt(token, "&attributes is only supported on tags, not mixin calls")
			default:
				break Loop
			}
		default:
			break Loop
		}
	}
	p.backup()
	rawCodes := append([]string(nil), call.AttrCode...)
	if _, _, _, err := ResolveMixinArgs(tk.Val, tMix, rawCodes); err != nil {
		p.errorfAt(tk, "%s", err)
	}
	return call
}

func (p *parser) parseBlock(tk syntax.Token) *ast.Block {
	block := ast.NewList(p.source, tk.Pos)
	for {
		token := p.nextNonSpace()
		if token.Depth > tk.Depth {
			block.Append(p.hub(token))
		} else {
			break
		}
	}
	p.backup()
	var suf string
	switch tk.Typ {
	case syntax.TokenBlockPrepend:
		suf = "_prepend"
	case syntax.TokenBlockAppend:
		suf = "_append"
	}
	p.block[tk.Val+suf] = block
	*p.blockOrder = append(*p.blockOrder, block)
	return ast.NewBlock(p.source, tk.Pos, tk.Val, tk.Typ)
}

func (p *parser) parseInclude(tk syntax.Token) *ast.List {
	return p.parseSubFile(tk)
}

// parseSubFile resolves an included or extended template through the narrow
// Resolver boundary. The loader owns path resolution, extension policy, raw
// includes, cycle detection and composition; the parser only hands over the
// statement and inlines the returned AST.
func (p *parser) parseSubFile(tk syntax.Token) *ast.List {
	if p.opts.Resolver == nil {
		p.errorfAt(tk, "%s %q requires a template loader", includeVerb(tk.Typ), tk.Val)
	}
	verb := IncludeVerb
	if tk.Typ == syntax.TokenExtends {
		verb = ExtendsVerb
	}
	list, err := p.opts.Resolver.Resolve(Request{
		Verb:       verb,
		Path:       p.path,
		Target:     tk.Val,
		Source:     p.source,
		Pos:        tk.Pos,
		MixinDepth: p.mixinDepth,
	})
	if err != nil {
		p.abort(err)
	}
	return list
}

// includeVerb returns the source keyword for an include or extends token.
func includeVerb(t syntax.TokenType) string {
	if t == syntax.TokenExtends {
		return "extends"
	}
	return "include"
}
