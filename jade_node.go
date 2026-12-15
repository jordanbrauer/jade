package jade

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/jordanbrauer/jade/internal/runtime"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// attrSpread is one Pug `&attributes(expr)` suffix on a tag. Expr is the raw
// expression source while parsing and the translated template expression after
// binding; Pos points at the `&` so diagnostics locate the spread.
type attrSpread struct {
	Expr string
	Pos  syntax.Pos
}

// attrSegment is one literal or dynamic piece of a bound interpolated attribute
// value. trusted marks Pug !{...} inside the value so the emitter routes that
// fragment through safeHTML; html/template still applies its attribute-context
// restrictions to the result.
type attrSegment struct {
	lit     string
	expr    string
	dynamic bool
	trusted bool
}

// attrValue is a bound attribute value containing interpolation: literal and
// translated-expression segments in source order.
type attrValue struct {
	parts []attrSegment
}

func (v *attrValue) hasTrusted() bool {
	for _, p := range v.parts {
		if p.dynamic && p.trusted {
			return true
		}
	}
	return false
}

// printExpr renders the segments as one html/template concatenation
// expression. printf with %v per segment is used instead of print because
// print/fmt.Sprint inserts spaces between adjacent non-string operands, which
// would silently change `#{A}#{B}` for numeric values. It is used where one
// value is needed (spread base attributes, XML attributes, and an explicit !=
// marker).
func (v *attrValue) printExpr() string {
	format := make([]byte, 0, len(v.parts)*2)
	args := make([]string, 0, len(v.parts))
	for _, p := range v.parts {
		if p.dynamic {
			format = append(format, "%v"...)
			args = append(args, p.expr)
			continue
		}
		if p.lit != "" {
			format = append(format, "%v"...)
			args = append(args, strconv.Quote(p.lit))
		}
	}
	if len(args) == 0 {
		return `""`
	}
	parts := make([]string, 0, len(args)+2)
	parts = append(parts, "printf", strconv.Quote(string(format)))
	parts = append(parts, args...)
	return "(" + strings.Join(parts, " ") + ")"
}

// segmentsExpr renders the segments as nested template-data lists for
// spreadAttrs mode "interp", preserving per-segment literal, escaped and
// trusted rendering when a spread is also present.
func (v *attrValue) segmentsExpr() string {
	parts := make([]string, 0, len(v.parts)+1)
	parts = append(parts, "list")
	for _, p := range v.parts {
		switch {
		case !p.dynamic:
			parts = append(parts, `(list "lit" `+strconv.Quote(p.lit)+`)`)
		case p.trusted:
			parts = append(parts, `(list "trust" `+p.expr+`)`)
		default:
			parts = append(parts, `(list "esc" `+p.expr+`)`)
		}
	}
	return "(" + strings.Join(parts, " ") + ")"
}

// combinedExpr keeps a single dynamic segment as a direct expression and
// concatenates anything else with print.
func (v *attrValue) combinedExpr() string {
	if len(v.parts) == 1 && v.parts[0].dynamic {
		return v.parts[0].expr
	}
	return v.printExpr()
}

type tagNode struct {
	nodeType
	pos      syntax.Pos
	tr       *tree
	Nodes    []node
	AttrName []string
	AttrCode []string
	AttrUesc []bool
	// AttrFrags keeps the unmerged fragments of each attribute. The parser
	// records repeated attributes here so the binding pass can translate each
	// fragment separately; a string containing ` " " ` is then never mistaken
	// for a merge boundary.
	AttrFrags [][]string
	// AttrFragPos mirrors AttrFrags with each fragment's source position, so a
	// malformed interpolation diagnostic points at its attribute value.
	AttrFragPos [][]syntax.Pos
	// AttrBound mirrors AttrName. A non-nil entry is an interpolated attribute
	// value already translated by the binding pass; nil uses AttrCode as before.
	AttrBound []*attrValue
	// Spreads lists `&attributes(...)` suffixes in source order. Each is a map
	// spread; the binder translates them in scope and the emitter merges them
	// with shorthand/static class and id values.
	Spreads []attrSpread
	TagName string
	tagType syntax.TokenType
}

func (t *tree) newTag(pos syntax.Pos, name string, tagType syntax.TokenType) *tagNode {
	return &tagNode{tr: t, nodeType: nodeTag, pos: pos, TagName: name, tagType: tagType}
}

func (l *tagNode) append(n node) {
	l.Nodes = append(l.Nodes, n)
}

func (l *tagNode) tree() *tree {
	return l.tr
}

func (l *tagNode) attr(a, b string, c bool) {
	l.attrPos(a, b, c, l.pos)
}

func (l *tagNode) attrPos(a, b string, c bool, p syntax.Pos) {
	for k, v := range l.AttrName {
		// add to existing attribute
		if v == a {
			l.AttrCode[k] = fmt.Sprintf(tag__arg_add, l.AttrCode[k], b)
			l.AttrFrags[k] = append(l.AttrFrags[k], b)
			l.AttrFragPos[k] = append(l.AttrFragPos[k], p)
			// Explicit trust wins when duplicate attributes merge: a single
			// `!=` fragment must not be lost behind a later `=` fragment.
			l.AttrUesc[k] = l.AttrUesc[k] || c
			return
		}
	}

	l.AttrName = append(l.AttrName, a)
	l.AttrCode = append(l.AttrCode, b)
	l.AttrUesc = append(l.AttrUesc, c)
	l.AttrFrags = append(l.AttrFrags, []string{b})
	l.AttrFragPos = append(l.AttrFragPos, []syntax.Pos{p})
	l.AttrBound = append(l.AttrBound, nil)
}

// attrBound returns the bound interpolated value for attribute index k, or nil.
func (l *tagNode) attrBound(k int) *attrValue {
	if k >= 0 && k < len(l.AttrBound) {
		return l.AttrBound[k]
	}
	return nil
}

// setAttrBound stores the bound interpolated value for attribute index k,
// growing the parallel slice when a legacy path built attributes without it.
func (l *tagNode) setAttrBound(k int, val *attrValue) {
	for len(l.AttrBound) <= k {
		l.AttrBound = append(l.AttrBound, nil)
	}
	l.AttrBound[k] = val
}

func (l *tagNode) ifAttrArgBollean() {
	for k, v := range l.AttrCode {
		if v == "true" {
			l.AttrCode[k] = `"` + l.AttrName[k] + `"`
		} else if v == "false" {
			l.AttrName = append(l.AttrName[:k], l.AttrName[k+1:]...)
			l.AttrCode = append(l.AttrCode[:k], l.AttrCode[k+1:]...)
			l.AttrUesc = append(l.AttrUesc[:k], l.AttrUesc[k+1:]...)
			l.AttrFrags = append(l.AttrFrags[:k], l.AttrFrags[k+1:]...)
			l.AttrFragPos = append(l.AttrFragPos[:k], l.AttrFragPos[k+1:]...)
			l.AttrBound = append(l.AttrBound[:k], l.AttrBound[k+1:]...)
		}
	}
}

// attrLiteral reports whether a is one quoted attribute value captured as a
// single token, and returns that value decoded. Client-side expressions
// (Alpine, HTMX, Tailwind) are opaque: the only translation is undoing the
// backslash that let the value contain its own delimiter quote, because HTML
// has no backslash escapes. Braces, brackets, parentheses, colons and other
// backslashes are preserved byte for byte; the value is never parsed,
// evaluated or normalised.
//
// A backtick value is only a literal when it carries no `${...}` spelling;
// anything else is parsed as an expression, where a Go raw string still keeps
// the text verbatim.
func attrLiteral(a string) (string, bool) {
	if len(a) < 2 {
		return "", false
	}
	q := a[0]
	if (q != '"' && q != '\'' && q != '`') || a[len(a)-1] != q {
		return "", false
	}
	if q == '`' {
		inner := a[1 : len(a)-1]
		if strings.ContainsAny(inner, "`") || strings.Contains(inner, "${") {
			return "", false
		}
		return inner, true
	}
	var b strings.Builder
	b.Grow(len(a) - 2)
	for i := 1; i < len(a)-1; i++ {
		c := a[i]
		switch {
		case c == '\\' && i+1 < len(a)-1 && a[i+1] == q:
			b.WriteByte(q)
			i++
		case c == '\\' && i+2 < len(a)-1 && (a[i+1] == '#' || a[i+1] == '!') && a[i+2] == '{':
			// A backslash-escaped interpolation sigil is literal text: drop
			// only the escape backslash and keep `#{`/`!{` in the value.
			b.WriteByte(a[i+1])
			i++
		case c == q:
			// An unescaped inner delimiter means this is not a single literal
			// (for example `"a" " " "b"` after attributes are merged).
			return "", false
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), true
}

// isQuoteQuoted reports whether a starts with a single or double quote, the
// two quote styles that are always attribute literals rather than Go template
// expressions.
func isQuoteQuoted(a string) bool {
	return len(a) >= 2 && (a[0] == '"' || a[0] == '\'')
}

func (l *tagNode) String() string {
	var b = new(bytes.Buffer)
	l.WriteIn(b)
	return b.String()
}
func (l *tagNode) WriteIn(b io.Writer) {
	var (
		attr = new(bytes.Buffer)
	)
	l.ifAttrArgBollean()

	if l.tr.isXML() {
		if len(l.Spreads) > 0 {
			l.tr.fail(l.Spreads[0].Pos, "&attributes is not supported in XML output mode: attribute spread follows HTML attribute rules; write XML attributes explicitly")
		}
		if !validXMLElementName(l.TagName) {
			l.tr.fail(l.pos, "element %q is not a valid XML element name for html/template; use a raw XML line for this name", l.TagName)
		}
		for _, name := range l.AttrName {
			if !runtime.ValidXMLName(name) {
				l.tr.fail(l.pos, "attribute %q is not a valid XML attribute name", name)
			}
		}
		if strings.EqualFold(l.TagName, "title") || strings.EqualFold(l.TagName, "textarea") {
			if problem := firstXMLRCDATAProblem(l.Nodes); problem != nil {
				childTree, childPos := nodeSource(problem)
				if childTree == nil {
					childTree = l.tr
				}
				switch c := problem.(type) {
				case *tagNode:
					childTree.fail(childPos, "nested element <%s> inside <%s> is not supported in XML output mode: html/template treats <%s> as RCDATA and escapes nested tags", c.TagName, l.TagName, l.TagName)
				case *textNode:
					childTree.fail(childPos, "raw XML markup or comment inside <%s> is not supported in XML output mode: html/template treats <%s> as RCDATA and escapes it; use XML text or move markup outside <%s>", l.TagName, l.TagName, l.TagName)
				case *codeNode:
					childTree.fail(childPos, "trusted raw output inside <%s> is not supported in XML output mode: html/template treats <%s> as RCDATA and escapes it; use =/#{} or move markup outside <%s>", l.TagName, l.TagName, l.TagName)
				}
			}
		}
	}

	hasSpread := len(l.Spreads) > 0
	if hasSpread {
		// With a spread, every attribute is handed to the helper in source
		// order so Pug merge rules (class joins, id and other keys
		// last-write-wins) can resolve collisions at execution time without
		// emitting duplicate HTML attributes. Each entry carries its value and
		// mode: static quoted literals stay opaque ("lit" escaped or "raw" for
		// !=), dynamic != values keep html/template's trusted-HTML attribute
		// handling ("unesc"), bound interpolated values keep per-segment
		// literal/escaped/trusted rendering ("interp"), and ordinary dynamic
		// values use the dynamic path.
		fmt.Fprint(attr, tag__arg_bgn)
		var baseArgs []string
		for k, name := range l.AttrName {
			code := l.AttrCode[k]
			expr := ""
			mode := "dynamic"
			if bound := l.attrBound(k); bound != nil {
				if l.AttrUesc[k] {
					// An explicit != marks the whole merged value trusted.
					expr = bound.printExpr()
					mode = "unesc"
				} else {
					// Bound interpolated attributes keep per-segment escaping
					// through spreadAttrs so literal, escaped and trusted
					// segments match the non-spread attribute context.
					expr = bound.segmentsExpr()
					mode = "interp"
				}
			} else if isQuoteQuoted(code) {
				if val, ok := attrLiteral(code); ok {
					expr = strconv.Quote(val)
					if l.AttrUesc[k] {
						mode = "raw"
					} else {
						mode = "lit"
					}
				}
			}
			if expr == "" {
				if l.AttrUesc[k] {
					mode = "unesc"
				}
				if name == "class" || name == "id" {
					// Class/id values are consumed by the helper's merge rules,
					// which handle scalar types and false/nil directly.
					expr = strings.TrimSpace(code)
				} else {
					// Existing dynamic attributes use html/template's print
					// formatting; keep that shape so values of any scalar type
					// reach the helper as strings for attribute escaping.
					expr = "(print " + strings.TrimSpace(code) + ")"
				}
			}
			baseArgs = append(baseArgs, strconv.Quote(name), expr, strconv.Quote(mode))
		}
		baseList := "(list"
		if len(baseArgs) > 0 {
			baseList += " " + strings.Join(baseArgs, " ")
		}
		baseList += ")"
		args := []string{baseList}
		for _, spread := range l.Spreads {
			args = append(args, spread.Expr)
		}
		fmt.Fprintf(attr, "{{ spreadAttrs %s }}", strings.Join(args, " "))
		fmt.Fprint(attr, tag__arg_end)
	} else if len(l.AttrName) > 0 {
		fmt.Fprint(attr, tag__arg_bgn)
		for k, name := range l.AttrName {
			if bound := l.attrBound(k); bound != nil {
				if l.tr.isXML() {
					expr := bound.combinedExpr()
					fmt.Fprintf(attr, "{{ xmlAttr %s (%s) }}", strconv.Quote(name), expr)
					continue
				}
				if l.AttrUesc[k] {
					// An explicit != marks the whole merged interpolated value
					// trusted, like a merged != attribute.
					fmt.Fprintf(attr, tag__arg_une, name, bound.printExpr())
					continue
				}
				// Interpolated attribute: literal segments are escaped like a
				// static attribute literal, escaped #{...} segments are direct
				// html/template actions (context-escaped in attribute context),
				// and trusted !{...} segments go through safeHTML so
				// html/template still restricts them in attribute context.
				fmt.Fprintf(attr, ` %s="`, name)
				for _, seg := range bound.parts {
					if !seg.dynamic {
						fmt.Fprint(attr, html.EscapeString(seg.lit))
						continue
					}
					if seg.trusted {
						fmt.Fprintf(attr, code__unescaped, seg.expr)
					} else {
						fmt.Fprintf(attr, code__buffered, seg.expr)
					}
				}
				fmt.Fprint(attr, `"`)
				continue
			}
			// A quoted value is a client-side string, not an expression, so a
			// single- or double-quoted one is emitted as an attribute literal.
			if isQuoteQuoted(l.AttrCode[k]) {
				if arg, ok := attrLiteral(l.AttrCode[k]); ok {
					if l.tr.isXML() {
						if !l.AttrUesc[k] {
							arg = runtime.EscapeXMLString(arg)
						}
					} else if !l.AttrUesc[k] {
						arg = html.EscapeString(arg)
					}
					fmt.Fprintf(attr, tag__arg_str, name, arg)
					continue
				}
			}

			if l.tr.isXML() {
				// XML attributes are emitted as whole quoted attributes from a
				// helper returning template.HTMLAttr, so html/template's HTML
				// URL/CSS/JS filters and attribute normalisation never touch the
				// XML-escaped value.
				expr := strings.TrimSpace(l.AttrCode[k])
				fmt.Fprintf(attr, "{{ xmlAttr %s (%s) }}", strconv.Quote(name), expr)
				continue
			}

			// Every dynamic value was already translated by the binding pass,
			// so it is emitted as a template action, not re-parsed here.
			attrStr := l.AttrCode[k]
			if l.AttrUesc[k] {
				fmt.Fprintf(attr, tag__arg_une, name, attrStr)
			} else {
				fmt.Fprintf(attr, tag__arg_esc, name, attrStr)
			}
		}
		fmt.Fprint(attr, tag__arg_end)
	}
	switch l.tagType {
	case syntax.TokenTagVoid:
		fmt.Fprintf(b, tag__void, l.TagName, attr)
	case syntax.TokenTagVoidInline:
		fmt.Fprintf(b, tag__void, l.TagName, attr)
	default:
		fmt.Fprintf(b, tag__bgn, l.TagName, attr)
		for _, inner := range l.Nodes {
			inner.WriteIn(b)
		}
		fmt.Fprintf(b, tag__end, l.TagName)
	}
}

func (l *tagNode) CopyTag() *tagNode {
	if l == nil {
		return l
	}
	n := l.tr.newTag(l.pos, l.TagName, l.tagType)
	// Copy the attribute slices: mixin bodies are copied per use and the
	// binding pass rewrites attributes in place.
	n.AttrCode = append([]string(nil), l.AttrCode...)
	n.AttrName = append([]string(nil), l.AttrName...)
	n.AttrUesc = append([]bool(nil), l.AttrUesc...)
	n.AttrFrags = make([][]string, len(l.AttrFrags))
	for i := range l.AttrFrags {
		n.AttrFrags[i] = append([]string(nil), l.AttrFrags[i]...)
	}
	n.AttrFragPos = make([][]syntax.Pos, len(l.AttrFragPos))
	for i := range l.AttrFragPos {
		n.AttrFragPos[i] = append([]syntax.Pos(nil), l.AttrFragPos[i]...)
	}
	if len(l.AttrBound) > 0 {
		n.AttrBound = make([]*attrValue, len(l.AttrBound))
		for i, bound := range l.AttrBound {
			if bound == nil {
				continue
			}
			cp := &attrValue{parts: append([]attrSegment(nil), bound.parts...)}
			n.AttrBound[i] = cp
		}
	}
	n.Spreads = append([]attrSpread(nil), l.Spreads...)
	for _, elem := range l.Nodes {
		n.append(elem.Copy())
	}
	return n
}

func (l *tagNode) Copy() node {
	return l.CopyTag()
}

//
//

type condNode struct {
	nodeType
	pos      syntax.Pos
	tr       *tree
	Nodes    []node
	cond     string
	condType syntax.TokenType

	// Set by the binding pass for each/range nodes: the range expression and
	// the Go template variable names declared for the loop (already
	// `$`-prefixed and unique within the visible scopes).
	forExpr string
	forVal  string
	forKey  string
}

func (t *tree) newCond(pos syntax.Pos, cond string, condType syntax.TokenType) *condNode {
	return &condNode{tr: t, nodeType: nodeCond, pos: pos, cond: cond, condType: condType}
}

func (l *condNode) append(n node) {
	l.Nodes = append(l.Nodes, n)
}

func (l *condNode) tree() *tree {
	return l.tr
}

func (l *condNode) String() string {
	var b = new(bytes.Buffer)
	l.WriteIn(b)
	return b.String()
}
func (l *condNode) WriteIn(b io.Writer) {
	switch l.condType {
	case syntax.TokenIf:
		fmt.Fprintf(b, cond__if, l.cond)
	case syntax.TokenUnless:
		fmt.Fprintf(b, cond__unless, l.cond)
	case syntax.TokenWhile:
		fmt.Fprintf(b, cond__while, l.cond)
	case syntax.TokenFor, syntax.TokenEach, syntax.TokenForIfNotContain:
		switch {
		case l.forVal == "":
			l.tr.fail(l.pos, "malformed each: %q", l.cond)
		case l.forKey == "":
			fmt.Fprintf(b, cond__for, l.forVal, l.forExpr)
		default:
			fmt.Fprintf(b, cond__for_kv, l.forKey, l.forVal, l.forExpr)
		}
	default:
		l.tr.fail(l.pos, "unsupported conditional node %s", l.condType)
	}

	for _, n := range l.Nodes {
		n.WriteIn(b)
	}

	fmt.Fprint(b, cond__end)
}

func (l *condNode) parseForArgs() (k, v, name string, ok bool) {
	sp := strings.SplitN(l.cond, " in ", 2)
	if len(sp) != 2 {
		return
	}
	name = strings.Trim(sp[1], " ")
	re := regexp.MustCompile(`^(\w+)\s*,\s*(\w+)$`)
	kv := re.FindAllStringSubmatch(strings.Trim(sp[0], " "), -1)
	if len(kv) == 1 && len(kv[0]) == 3 {
		k = kv[0][2]
		v = kv[0][1]
		ok = true
		return
	}
	r2 := regexp.MustCompile(`^\w+$`)
	kv2 := r2.FindAllString(strings.Trim(sp[0], " "), -1)
	if len(kv2) == 1 {
		k = "_"
		v = kv2[0]
		ok = true
		return
	}
	return
}

func (l *condNode) CopyCond() *condNode {
	if l == nil {
		return l
	}
	n := l.tr.newCond(l.pos, l.cond, l.condType)
	n.forExpr = l.forExpr
	n.forVal = l.forVal
	n.forKey = l.forKey
	for _, elem := range l.Nodes {
		n.append(elem.Copy())
	}
	return n
}

func (l *condNode) Copy() node {
	return l.CopyCond()
}

//
//

// caseNode is one Pug `case` block: a case expression, one or more when
// branches, and an optional default branch.
//
// The construct is a server-side switch, not JavaScript. html/template has no
// switch action, so emission is an equality chain over a single captured
// value:
//
//	{{ $__case1 := .Status }}{{ if eq $__case1 ("draft") }}
//	...
//	{{ else if eq $__case1 ("live") }}
//	...
//	{{ else }}
//	...
//	{{ end }}
//
// The case expression is evaluated once (the variable capture), comparisons use
// the html/template eq built-in (Go equality, never JavaScript coercion), and
// there is no fallthrough: only the first matching branch renders. A case with
// no default branch renders nothing when no when matches, which is the Pug
// behaviour. A runtime value that is not comparable with a when value is an
// html/template execution error, never silently wrong output; the compiler
// cannot know a caller's data type at compile time.
type caseNode struct {
	nodeType
	pos        syntax.Pos
	tr         *tree
	cond       string // case expression, resolved by the binding pass
	Branches   []*caseBranch
	Default    []node
	hasDefault bool   // a default branch was written, even if its body is empty
	varName    string // emission-time template variable, allocated per emission
}

// caseBranch is one when branch: the expression to compare against the case
// expression, and the body rendered when it matches.
type caseBranch struct {
	pos   syntax.Pos
	cond  string // when value expression, resolved by the binding pass
	Nodes []node
}

func (t *tree) newCase(pos syntax.Pos, cond string) *caseNode {
	return &caseNode{tr: t, nodeType: nodeCase, pos: pos, cond: cond}
}

func (l *caseNode) appendWhen(br *caseBranch) {
	l.Branches = append(l.Branches, br)
}

func (l *caseNode) appendDefault(ns []node) {
	l.hasDefault = true
	l.Default = append(l.Default, ns...)
}

func (l *caseNode) tree() *tree {
	return l.tr
}

func (l *caseNode) String() string {
	var b = new(bytes.Buffer)
	l.WriteIn(b)
	return b.String()
}

func (l *caseNode) WriteIn(b io.Writer) {
	if len(l.Branches) == 0 {
		l.tr.fail(l.pos, "case has no when branch")
	}
	if l.varName == "" {
		// The binding pass allocates one variable per case block before
		// emission; an empty name means a node was emitted without it.
		l.tr.fail(l.pos, "case node %q was not bound", l.cond)
	}
	fmt.Fprintf(b, cond__case, l.varName, l.cond, l.varName, l.Branches[0].cond)
	writeNodes(b, l.Branches[0].Nodes)
	for _, br := range l.Branches[1:] {
		fmt.Fprintf(b, code__case_when, l.varName, br.cond)
		writeNodes(b, br.Nodes)
	}
	if l.hasDefault {
		fmt.Fprint(b, code__case_def)
		writeNodes(b, l.Default)
	}
	fmt.Fprint(b, cond__end)
}

func writeNodes(b io.Writer, ns []node) {
	for _, n := range ns {
		n.WriteIn(b)
	}
}

func (l *caseNode) CopyCase() *caseNode {
	if l == nil {
		return nil
	}
	n := l.tr.newCase(l.pos, l.cond)
	n.hasDefault = l.hasDefault
	for _, br := range l.Branches {
		n.appendWhen(&caseBranch{pos: br.pos, cond: br.cond, Nodes: copyNodes(br.Nodes)})
	}
	n.Default = copyNodes(l.Default)
	return n
}

func (l *caseNode) Copy() node {
	return l.CopyCase()
}

func copyNodes(ns []node) []node {
	out := make([]node, len(ns))
	for i, n := range ns {
		out[i] = n.Copy()
	}
	return out
}

//
//

type codeNode struct {
	nodeType
	pos      syntax.Pos
	tr       *tree
	codeType syntax.TokenType
	Code     []byte // The text; may span newlines.
}

func (t *tree) newCode(pos syntax.Pos, text string, codeType syntax.TokenType) *codeNode {
	return &codeNode{tr: t, nodeType: nodeCode, pos: pos, Code: []byte(text), codeType: codeType}
}

func (t *codeNode) String() string {
	var b = new(bytes.Buffer)
	t.WriteIn(b)
	return b.String()
}
func (t *codeNode) WriteIn(b io.Writer) {
	switch t.codeType {
	case syntax.TokenCodeBuffered:
		// The binding pass already translated the expression.
		if t.tr.isXML() {
			fmt.Fprintf(b, code__xml_buffered, string(t.Code))
		} else {
			fmt.Fprintf(b, code__buffered, string(t.Code))
		}
	case syntax.TokenCodeUnescaped:
		fmt.Fprintf(b, code__unescaped, string(t.Code))
	case syntax.TokenCode:
		fmt.Fprintf(b, code__longcode, string(t.Code))
	case syntax.TokenElse:
		fmt.Fprint(b, code__else)
	case syntax.TokenElseIf:
		fmt.Fprintf(b, code__else_if, string(t.Code))
	case syntax.TokenForElse:
		fmt.Fprint(b, code__for_else)
	default:
		t.tr.fail(t.pos, "unsupported code node %s", t.codeType)
	}
}

func (t *codeNode) tree() *tree {
	return t.tr
}

func (t *codeNode) Copy() node {
	return &codeNode{tr: t.tr, nodeType: nodeCode, pos: t.pos, codeType: t.codeType, Code: append([]byte{}, t.Code...)}
}

//
//

type blockNode struct {
	nodeType
	pos       syntax.Pos
	tr        *tree
	blockType syntax.TokenType
	Name      string
}

func (t *tree) newBlock(pos syntax.Pos, name string, textType syntax.TokenType) *blockNode {
	return &blockNode{tr: t, nodeType: nodeBlock, pos: pos, Name: name, blockType: textType}
}

func (bn *blockNode) String() string {
	var b = new(bytes.Buffer)
	bn.WriteIn(b)
	return b.String()
}
func (bn *blockNode) WriteIn(b io.Writer) {
	var (
		out_blk         = bn.tr.block[bn.Name]
		out_pre, ok_pre = bn.tr.block[bn.Name+"_prepend"]
		out_app, ok_app = bn.tr.block[bn.Name+"_append"]
	)
	if ok_pre {
		out_pre.WriteIn(b)
	}
	if out_blk == nil {
		bn.tr.fail(bn.pos, "block %q has no definition", bn.Name)
	}
	out_blk.WriteIn(b)

	if ok_app {
		out_app.WriteIn(b)
	}
}

func (bn *blockNode) tree() *tree {
	return bn.tr
}

func (bn *blockNode) Copy() node {
	return &blockNode{tr: bn.tr, nodeType: nodeBlock, pos: bn.pos, blockType: bn.blockType, Name: bn.Name}
}

//
//

type textNode struct {
	nodeType
	pos      syntax.Pos
	tr       *tree
	textType syntax.TokenType
	Text     []byte // The text; may span newlines.
}

func (t *tree) newText(pos syntax.Pos, text []byte, textType syntax.TokenType) *textNode {
	return &textNode{tr: t, nodeType: nodeText, pos: pos, Text: text, textType: textType}
}

func (t *textNode) String() string {
	var b = new(bytes.Buffer)
	t.WriteIn(b)
	return b.String()
}
func (t *textNode) WriteIn(b io.Writer) {
	if t.tr.isXML() {
		switch t.textType {
		case syntax.TokenHTMLTag:
			// Raw markup lines and raw includes are explicit trusted XML; emit
			// them through safeHTML so html/template does not parse or escape
			// processing instructions, CDATA or raw tags.
			fmt.Fprintf(b, code__unescaped, strconv.Quote(string(t.Text)))
			return
		case syntax.TokenComment:
			comment := string(t.Text)
			if strings.Contains(comment, "--") || strings.HasSuffix(comment, "-") {
				t.tr.fail(t.pos, "XML comment content must not contain \"--\" or end with \"-\"")
			}
			fmt.Fprintf(b, code__unescaped, strconv.Quote("<!--"+comment+"-->"))
			return
		default:
			fmt.Fprint(b, runtime.EscapeXMLString(string(t.Text)))
			return
		}
	}
	switch t.textType {
	case syntax.TokenComment:
		fmt.Fprintf(b, text__comment, t.Text)
	default:
		if !golang_mode {
			fmt.Fprintf(b, text__str, t.Text)
		} else {
			fmt.Fprintf(b, text__str, bytes.Replace(t.Text, []byte("`"), []byte("`+\"`\"+`"), -1))
		}
	}
}

func (t *textNode) tree() *tree {
	return t.tr
}

func (t *textNode) Copy() node {
	return &textNode{tr: t.tr, nodeType: nodeText, pos: t.pos, textType: t.textType, Text: append([]byte{}, t.Text...)}
}

//
//

type mixinNode struct {
	nodeType
	pos       syntax.Pos
	tr        *tree
	Nodes     []node
	AttrName  []string
	AttrCode  []string
	RestArgs  []string // raw trailing argument expressions for a rest parameter
	MixinName string
	block     []node
	tagType   syntax.TokenType
}

func (t *tree) newMixin(pos syntax.Pos) *mixinNode {
	return &mixinNode{tr: t, nodeType: nodeMixin, pos: pos}
}

func (l *mixinNode) append(n node) {
	l.Nodes = append(l.Nodes, n)
}
func (l *mixinNode) appendToBlock(n node) {
	l.block = append(l.block, n)
}

func (l *mixinNode) attr(a, b string, c bool) {
	l.AttrName = append(l.AttrName, a)
	l.AttrCode = append(l.AttrCode, b)
}

// attrPos ignores the source position: mixin arguments are expressions or
// literal arguments, not tag attribute-value interpolation.
func (l *mixinNode) attrPos(a, b string, c bool, _ syntax.Pos) {
	l.attr(a, b, c)
}

func (l *mixinNode) tree() *tree {
	return l.tr
}

func (l *mixinNode) String() string {
	var b = new(bytes.Buffer)
	l.WriteIn(b)
	return b.String()
}
func (l *mixinNode) WriteIn(b io.Writer) {
	var attr = new(bytes.Buffer)

	if len(l.AttrName) > 0 {
		fmt.Fprint(attr, mixin__var_bgn)
		for k, name := range l.AttrName {
			if k >= len(l.AttrCode) {
				break
			}
			fmt.Fprintf(attr, mixin__var, name, l.AttrCode[k])
		}
		fmt.Fprint(attr, mixin__var_end)
	}
	fmt.Fprintf(b, mixin__bgn, attr)

	for _, n := range l.Nodes {
		n.WriteIn(b)
	}
	fmt.Fprint(b, mixin__end)
}

func (l *mixinNode) CopyMixin() *mixinNode {
	if l == nil {
		return l
	}
	n := l.tr.newMixin(l.pos)
	// Copy the attribute slices: a mixin use nested inside another mixin is
	// copied when the outer mixin is expanded, and losing its arguments would
	// silently drop the inner declaration and mis-bind its parameter.
	n.AttrName = append([]string(nil), l.AttrName...)
	n.AttrCode = append([]string(nil), l.AttrCode...)
	n.RestArgs = append([]string(nil), l.RestArgs...)
	for _, elem := range l.Nodes {
		n.append(elem.Copy())
	}
	for _, elem := range l.block {
		n.appendToBlock(elem.Copy())
	}
	return n
}

func (l *mixinNode) Copy() node {
	return l.CopyMixin()
}

//
//

// mixinBlockNode is Pug's bare `block` inside a mixin definition: the point
// where the caller's indented block content renders. It is resolved once per
// mixin use, so one definition can be expanded with different caller blocks,
// including no block at all (which renders nothing, as in Pug).
type mixinBlockNode struct {
	nodeType
	pos      syntax.Pos
	tr       *tree
	Nodes    []node // caller block content; nil when the call passed none
	resolved bool   // linked to a use; false is an internal invariant violation
}

func (t *tree) newMixinBlock(pos syntax.Pos) *mixinBlockNode {
	return &mixinBlockNode{tr: t, nodeType: nodeMixinBlock, pos: pos}
}

func (l *mixinBlockNode) tree() *tree {
	return l.tr
}

func (l *mixinBlockNode) String() string {
	var b = new(bytes.Buffer)
	l.WriteIn(b)
	return b.String()
}

func (l *mixinBlockNode) WriteIn(b io.Writer) {
	if !l.resolved {
		l.tr.fail(l.pos, "mixin block placeholder was not resolved")
	}
	writeNodes(b, l.Nodes)
}

func (l *mixinBlockNode) Copy() node {
	// A copy starts unresolved: the use that copies a definition relinks every
	// placeholder to its own caller block content, so one use cannot leak block
	// content into another.
	return &mixinBlockNode{tr: l.tr, nodeType: nodeMixinBlock, pos: l.pos}
}

// isBlockPresence reports whether cond is Pug's bare `block` presence test.
// Inside a mixin definition the answer is static for each call, so `if block` /
// `unless block` are folded at compile time instead of emitted as a template
// action that html/template could not resolve.
func isBlockPresence(cond string) bool {
	return strings.TrimSpace(cond) == "block"
}

// resolveBlocks links the bare `block` placeholders of one mixin use to the
// caller's indented content and folds its `if block` / `unless block` tests.
//
// Ownership follows Pug's lexical scoping. A placeholder written in the
// definition body belongs to this use, while content indented under a nested
// mixin call was written in the enclosing definition and therefore belongs to
// the enclosing use. The walk descends into a nested use's body with that use
// as the owner, and into the nested call's indented content with the enclosing
// owner, so forwarded blocks and blocks passed to nested mixins both resolve.
func (l *mixinNode) resolveBlocks() {
	l.Nodes = l.resolveBlockNodes(l.Nodes, l, paramNames(l.AttrName))
}

// paramNames returns the Pug names a mixin's parameter list declares. They are
// ordinary bindings inside the body, so a `block` parameter is not the
// placeholder.
func paramNames(names []string) map[string]bool {
	if len(names) == 0 {
		return nil
	}
	out := make(map[string]bool, len(names))
	for _, name := range names {
		if base := strings.TrimLeft(name, "."); base != "" {
			out[base] = true
		}
	}
	return out
}

func (l *mixinNode) resolveBlockNodes(ns []node, owner *mixinNode, declared map[string]bool) []node {
	out := make([]node, 0, len(ns))
	for _, n := range ns {
		switch v := n.(type) {
		case *mixinBlockNode:
			v.Nodes = owner.block
			v.resolved = true
			out = append(out, v)
		case *condNode:
			inner := declared
			if v.condType == syntax.TokenFor || v.condType == syntax.TokenEach || v.condType == syntax.TokenForIfNotContain {
				// A loop declares its variables for the body only.
				if key, val, _, ok := v.parseForArgs(); ok {
					inner = declareNames(declared, key, val)
				}
			} else if isBlockPresence(v.cond) && (v.condType == syntax.TokenIf || v.condType == syntax.TokenUnless) && !declared["block"] {
				out = append(out, l.resolveBlockPresence(v, owner, declared)...)
				continue
			}
			v.Nodes = l.resolveBlockNodes(v.Nodes, owner, inner)
			out = append(out, v)
		case *listNode:
			v.Nodes = l.resolveBlockNodes(v.Nodes, owner, declared)
			out = append(out, v)
		case *tagNode:
			v.Nodes = l.resolveBlockNodes(v.Nodes, owner, declared)
			out = append(out, v)
		case *caseNode:
			for _, br := range v.Branches {
				br.Nodes = l.resolveBlockNodes(br.Nodes, owner, declared)
			}
			v.Default = l.resolveBlockNodes(v.Default, owner, declared)
			out = append(out, v)
		case *mixinNode:
			// A nested use is its own expansion: its definition body takes the
			// block content passed to it, while the content indented under that
			// call belongs to the definition that contains it (owner). Fold that
			// content first so the use's placeholders capture the resolved nodes.
			v.block = l.resolveBlockNodes(v.block, owner, declared)
			body := declared
			for _, name := range v.AttrName {
				body = declareNames(body, strings.TrimLeft(name, "."))
			}
			v.Nodes = l.resolveBlockNodes(v.Nodes, v, body)
			out = append(out, v)
		default:
			out = append(out, n)
		}
	}
	return out
}

// declareNames returns a child scope set with names added. Copy-on-write keeps a
// loop body's declarations from leaking into its siblings; a nil set is created
// on demand.
func declareNames(declared map[string]bool, names ...string) map[string]bool {
	out := declared
	copied := false
	for _, name := range names {
		if name == "" || name == "_" || out[name] {
			continue
		}
		if !copied {
			next := make(map[string]bool, len(declared)+1)
			for k, v := range declared {
				next[k] = v
			}
			out = next
			copied = true
		}
		out[name] = true
	}
	return out
}

// validateBlockPresence rejects an `else if block` shape inside a mixin
// definition. The presence test is folded per call site, so an else-if chain
// after it cannot be emitted; a `block` binding in scope keeps its ordinary
// meaning, so the shape is only a diagnostic when `block` is the placeholder.
func validateBlockPresence(ns []node, declared map[string]bool) {
	for _, n := range ns {
		switch v := n.(type) {
		case *condNode:
			inner := declared
			if v.condType == syntax.TokenFor || v.condType == syntax.TokenEach || v.condType == syntax.TokenForIfNotContain {
				// A loop declares its variables for the body only.
				if key, val, _, ok := v.parseForArgs(); ok {
					inner = declareNames(declared, key, val)
				}
			}
			validateBlockPresence(v.Nodes, inner)
		case *listNode:
			validateBlockPresence(v.Nodes, declared)
		case *tagNode:
			validateBlockPresence(v.Nodes, declared)
		case *caseNode:
			for _, br := range v.Branches {
				validateBlockPresence(br.Nodes, declared)
			}
			validateBlockPresence(v.Default, declared)
		case *mixinNode:
			// The indented content of a nested call was written in this
			// definition body, so it shares this scope. The nested call's own
			// body is validated when its definition is parsed.
			validateBlockPresence(v.block, declared)
		case *codeNode:
			if v.codeType == syntax.TokenElseIf && !declared["block"] && isBlockPresence(string(v.Code)) {
				// An else-if branch cannot be folded without restructuring the
				// whole if chain, so the shape is a diagnostic instead of emitted
				// source html/template would reject.
				v.tr.fail(v.pos, "`else if block` is not supported; write a separate `if block` or a plain `else`")
			}
		}
	}
}

// resolveBlockPresence folds `if block` / `unless block`: presence is known per
// call site, so only the selected branch is emitted and no template variable or
// JavaScript is needed. A plain `else` is the supported alternative branch;
// `else if` after an absent block is diagnosed because it would need an
// `{{ if }}` chain at a position the fold removed.
func (l *mixinNode) resolveBlockPresence(c *condNode, owner *mixinNode, declared map[string]bool) []node {
	present := len(owner.block) > 0
	if c.condType == syntax.TokenUnless {
		present = !present
	}
	body, other, otherIsElseIf := splitBlockPresence(c.Nodes)
	if present {
		return l.resolveBlockNodes(body, owner, declared)
	}
	if otherIsElseIf {
		c.tr.fail(c.pos, "`else if` after a block presence test is not supported; nest the condition instead")
	}
	return l.resolveBlockNodes(other, owner, declared)
}

// splitBlockPresence splits a folded `if block` body at its first `else` or
// `else if` marker. The marker itself is a code node, exactly as parseIf
// records it.
func splitBlockPresence(ns []node) (body, other []node, otherIsElseIf bool) {
	for i, n := range ns {
		c, ok := n.(*codeNode)
		if !ok {
			continue
		}
		switch c.codeType {
		case syntax.TokenElse:
			return ns[:i], ns[i+1:], false
		case syntax.TokenElseIf:
			return ns[:i], ns[i:], true
		}
	}
	return ns, nil, false
}

//
//

type doctypeNode struct {
	nodeType
	pos     syntax.Pos
	tr      *tree
	doctype string
	xmlDecl bool // doctype xml in XML output mode: emit the PI as trusted text
}

func (t *tree) newDoctype(pos syntax.Pos, text string) *doctypeNode {
	doc := ""
	xmlDecl := false
	txt := strings.Trim(text, " ")
	if len(txt) > 0 {
		sls := strings.SplitN(txt, " ", 2)
		switch sls[0] {
		case "5", "html":
			doc = `<!DOCTYPE html%s>`
		case "xml":
			if t.isXML() && len(sls) == 1 {
				doc = `<?xml version="1.0" encoding="utf-8"?>`
				xmlDecl = true
			} else {
				doc = `<?xml version="1.0" encoding="utf-8"%s?>`
			}
		case "1.1", "xhtml":
			doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd"%s>`
		case "basic":
			doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML Basic 1.1//EN" "http://www.w3.org/TR/xhtml-basic/xhtml-basic11.dtd"%s>`
		case "strict":
			doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd"%s>`
		case "frameset":
			doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Frameset//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-frameset.dtd"%s>`
		case "transitional":
			doc = `<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd"%s>`
		case "mobile":
			doc = `<!DOCTYPE html PUBLIC "-//WAPFORUM//DTD XHTML Mobile 1.2//EN" "http://www.openmobilealliance.org/tech/DTD/xhtml-mobile12.dtd"%s>`
		case "4", "4strict":
			doc = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd"%s>`
		case "4frameset":
			doc = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Frameset//EN" "http://www.w3.org/TR/html4/frameset.dtd"%s>`
		case "4transitional":
			doc = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd"%s>`
		}
		if doc == "" {
			doc = fmt.Sprintf("<!DOCTYPE %s>", txt)
		} else if !xmlDecl {
			if len(sls) == 2 {
				doc = fmt.Sprintf(doc, " "+sls[1])
			} else {
				doc = fmt.Sprintf(doc, "")
			}
		}
	} else {
		doc = `<!DOCTYPE html>`
	}
	return &doctypeNode{tr: t, nodeType: nodeDoctype, pos: pos, doctype: doc, xmlDecl: xmlDecl}
}
func (d *doctypeNode) String() string {
	return fmt.Sprintf(text__str, d.doctype)
}
func (d *doctypeNode) WriteIn(b io.Writer) {
	if d.xmlDecl {
		// html/template escapes a literal <?xml ...?> in HTML context, so the
		// declaration is emitted as trusted text.
		fmt.Fprintf(b, code__unescaped, strconv.Quote(d.doctype))
		return
	}
	fmt.Fprintf(b, text__str, d.doctype)
}
func (d *doctypeNode) tree() *tree {
	return d.tr
}
func (d *doctypeNode) Copy() node {
	return &doctypeNode{tr: d.tr, nodeType: nodeDoctype, pos: d.pos, doctype: d.doctype, xmlDecl: d.xmlDecl}
}

//
//

// filterNode is one Pug filter block evaluated at compile time by a registered
// server-side Go filter. HTML is the filter's trusted result; emission wraps it
// in safeHTML so it renders as markup without re-parsing it as template source
// or executing any JavaScript.
type filterNode struct {
	nodeType
	pos  syntax.Pos
	tr   *tree
	Name string
	HTML template.HTML
}

func (t *tree) newFilter(pos syntax.Pos, name string, html template.HTML) *filterNode {
	return &filterNode{tr: t, nodeType: nodeFilter, pos: pos, Name: name, HTML: html}
}

func (f *filterNode) tree() *tree {
	return f.tr
}

func (f *filterNode) String() string {
	var b bytes.Buffer
	f.WriteIn(&b)
	return b.String()
}

func (f *filterNode) WriteIn(b io.Writer) {
	fmt.Fprintf(b, code__unescaped, strconv.Quote(string(f.HTML)))
}

func (f *filterNode) Copy() node {
	return &filterNode{tr: f.tr, nodeType: nodeFilter, pos: f.pos, Name: f.Name, HTML: f.HTML}
}
