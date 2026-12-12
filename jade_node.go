package jade

import (
	"bytes"
	"fmt"
	"go/parser"
	"html"
	"io"
	"regexp"
	"strings"
)

type tagNode struct {
	nodeType
	pos
	tr       *tree
	Nodes    []node
	AttrName []string
	AttrCode []string
	AttrUesc []bool
	// AttrFrags keeps the unmerged fragments of each attribute. The parser
	// merges repeated attributes into AttrCode; dialect B translates each
	// fragment separately so a string containing ` " " ` is not mistaken for
	// a merge boundary.
	AttrFrags [][]string
	TagName   string
	tagType   itemType
}

func (t *tree) newTag(pos pos, name string, tagType itemType) *tagNode {
	return &tagNode{tr: t, nodeType: nodeTag, pos: pos, TagName: name, tagType: tagType}
}

func (l *tagNode) append(n node) {
	l.Nodes = append(l.Nodes, n)
}

func (l *tagNode) tree() *tree {
	return l.tr
}

func (l *tagNode) attr(a, b string, c bool) {
	for k, v := range l.AttrName {
		// add to existing attribute
		if v == a {
			l.AttrCode[k] = fmt.Sprintf(tag__arg_add, l.AttrCode[k], b)
			l.AttrFrags[k] = append(l.AttrFrags[k], b)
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
		}
	}
}

// `"aaa'a" + 'b\"bb"b' + 'c'` >>> `"aaa'a" + "b\"bb\"b" + "c"`
func filterString(in string) string {
	var (
		rs         = []rune(in)
		flag, prev rune
		psn        int
	)
	for k, r := range rs {
		// fmt.Println(string(r), " ", r)
		switch r {
		case '"':
			if flag == '\'' && prev != '\\' {
				rs[k] = 0 // bookmark for replace
			}
			if flag == 0 {
				flag = '"'
				psn = k
			} else if r == flag && prev != '\\' {
				flag = 0
			}
		case '\'':
			if flag == 0 {
				flag = '\''
				psn = k
			} else if r == flag && prev != '\\' {
				// if k-(psn+1) != 1 {
				rs[psn] = '"'
				rs[k] = '"'
				// }
				flag = 0
			}
		case '`':
			if flag == 0 {
				flag = '`'
				psn = k
			} else if r == flag {
				flag = 0
			}
		}
		prev = r
	}
	filterPlus(rs)
	filterJsEsc(rs)
	out := strings.Replace(string(rs), string(rune(0)), `\"`, -1)
	out = strings.Replace(out, string(rune(1)), ``, -1)
	out = strings.Replace(out, string([]rune{2, 2}), "`+", -1)
	out = strings.Replace(out, string(rune(3)), "+`", -1)
	return out
}

// "aaa" +  "bbb" >>> "aaabbb"
func filterPlus(rs []rune) {
	var (
		flag, prev rune
		psn        int
	)
	for k, r := range rs {
		switch r {
		case '"':
			if flag == 0 {
				flag = '"'
				if psn > 0 {
					for i := psn; i < k+1; i++ {
						// fmt.Println(string(rs[i]), rs[i])
						rs[i] = 1
					}
				}
			} else if r == flag && prev != '\\' {
				psn = k
				flag = 0
			}
		case '`':
			if flag == 0 {
				flag = '`'
			} else if r == flag {
				flag = 0
			}
		case ' ', '+':
		default:
			psn = 0
		}
		prev = r
	}
}

// `aaa ${bbb} ccc` >>> `aaa `+bbb+` ccc`
func filterJsEsc(rs []rune) {
	var (
		flag, prev rune
		code       bool
	)
	for k, r := range rs {
		switch r {
		case '`':
			if flag == 0 {
				flag = '`'
			} else if r == flag {
				flag = 0
			}
		case '{':
			if flag == '`' && prev == '$' {
				rs[k-1] = 2
				rs[k] = 2
				code = true
			}
		case '}':
			if flag == '`' && code {
				rs[k] = 3
			}
		}
		prev = r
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
// A backtick value is only a literal when it carries no `${...}`
// interpolation: filterString turns an interpolated value into a Go template
// expression before this check, as it always has.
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

func ifAttrArgString(a string, unesc bool) (string, bool) {
	val, ok := attrLiteral(a)
	if !ok {
		return "", false
	}
	if unesc {
		return val, true
	}
	return html.EscapeString(val), true
}

func ternaryExpr(a string) (string, bool) {
	var (
		re    = regexp.MustCompile(`^(.+)\?(.+):(.+)$`)
		match = re.FindStringSubmatch(a)
	)
	if len(match) == 4 {
		for _, v := range match[1:4] {
			if _, err := parser.ParseExpr(v); err != nil {
				return "", false
			}
		}
		return "ternary(" + match[1] + ", " + match[2] + ", " + match[3] + ")", true
	}
	return "", false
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

	if len(l.AttrName) > 0 {
		fmt.Fprint(attr, tag__arg_bgn)
		for k, name := range l.AttrName {
			// A quoted value is a client-side string, not a Go expression, so a
			// single- or double-quoted one is emitted before filterString can
			// rewrite it as an expression. Backtick values still go through the
			// filter first because it is what expands `${...}` interpolation.
			if isQuoteQuoted(l.AttrCode[k]) {
				if arg, ok := ifAttrArgString(l.AttrCode[k], l.AttrUesc[k]); ok {
					fmt.Fprintf(attr, tag__arg_str, name, arg)
					continue
				}
			}

			attrStr := l.AttrCode[k]
			if l.tr.dialect != DialectB {
				attrStr = filterString(attrStr)
			}

			if arg, ok := ifAttrArgString(attrStr, l.AttrUesc[k]); ok {
				fmt.Fprintf(attr, tag__arg_str, name, arg)
				continue
			}

			// Dialect B has already translated the expression and must not be
			// run through filterString: its Go string/number literals and
			// function calls are not JavaScript concatenation or interpolation.
			if l.tr.dialect == DialectB {
				if l.AttrUesc[k] {
					fmt.Fprintf(attr, tag__arg_une, name, attrStr)
				} else {
					fmt.Fprintf(attr, tag__arg_esc, name, attrStr)
				}
				continue
			}

			if !golang_mode {
				// In the legacy GolangMode path a merged value is not a single
				// Go expression, so it is reported at the attribute position
				// below instead of being guessed at.
				if l.AttrUesc[k] {
					fmt.Fprintf(attr, tag__arg_une, name, l.unescapedAttrExpr(k, attrStr))
				} else {
					fmt.Fprintf(attr, tag__arg_esc, name, attrStr)
				}
				continue
			}
			if _, err := parser.ParseExpr(attrStr); err == nil {
				if l.AttrUesc[k] {
					fmt.Fprintf(attr, tag__arg_une, name, l.unescapedAttrExpr(k, attrStr))
				} else {
					fmt.Fprintf(attr, tag__arg_esc, name, attrStr)
				}
				continue
			}
			arg, ok := ternaryExpr(attrStr)
			if !ok {
				l.tr.fail(l.pos, "attribute %q: cannot emit expression %q", name, attrStr)
			}
			if l.AttrUesc[k] {
				fmt.Fprintf(attr, tag__arg_une, name, l.unescapedAttrExpr(k, arg))
			} else {
				fmt.Fprintf(attr, tag__arg_esc, name, arg)
			}
		}
		fmt.Fprint(attr, tag__arg_end)
	}
	switch l.tagType {
	case itemTagVoid:
		fmt.Fprintf(b, tag__void, l.TagName, attr)
	case itemTagVoidInline:
		fmt.Fprintf(b, tag__void, l.TagName, attr)
	default:
		fmt.Fprintf(b, tag__bgn, l.TagName, attr)
		for _, inner := range l.Nodes {
			inner.WriteIn(b)
		}
		fmt.Fprintf(b, tag__end, l.TagName)
	}
}

// unescapedAttrExpr prepares a dynamic unescaped attribute value for the
// `safeHTML (...)` wrapper. A merged attribute (class shorthand or duplicate
// attributes) is several space-separated fragments, not one command, so it
// needs the template print built-in; dialect B has already produced a
// translated, parenthesised expression.
func (l *tagNode) unescapedAttrExpr(k int, attrStr string) string {
	if l.tr.dialect != DialectB && len(l.AttrFrags[k]) > 1 {
		return "print " + attrStr
	}
	return attrStr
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
	pos
	tr       *tree
	Nodes    []node
	cond     string
	condType itemType

	// Set by the binding pass for each/range nodes: the range expression and
	// the Go template variable names declared for the loop (already
	// `$`-prefixed and unique within the visible scopes).
	forExpr string
	forVal  string
	forKey  string
}

func (t *tree) newCond(pos pos, cond string, condType itemType) *condNode {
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
	case itemIf:
		fmt.Fprintf(b, cond__if, l.cond)
	case itemUnless:
		fmt.Fprintf(b, cond__unless, l.cond)
	case itemWhile:
		fmt.Fprintf(b, cond__while, l.cond)
	case itemFor, itemEach, itemForIfNotContain:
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
	pos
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
	pos   pos
	cond  string // when value expression, resolved by the binding pass
	Nodes []node
}

func (t *tree) newCase(pos pos, cond string) *caseNode {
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
	fmt.Fprintf(b, cond__case, l.varName, l.expr(l.cond), l.varName, l.expr(l.Branches[0].cond))
	writeNodes(b, l.Branches[0].Nodes)
	for _, br := range l.Branches[1:] {
		fmt.Fprintf(b, code__case_when, l.varName, l.expr(br.cond))
		writeNodes(b, br.Nodes)
	}
	if l.hasDefault {
		fmt.Fprint(b, code__case_def)
		writeNodes(b, l.Default)
	}
	fmt.Fprint(b, cond__end)
}

// expr prepares the case expression or one when value for emission. Dialect A
// source goes through filterString like every other A-mode expression (so
// `when 'draft'` keeps Pug's single-quote spelling); dialect B has already been
// translated by the binding pass.
func (l *caseNode) expr(src string) string {
	if l.tr.dialect == DialectB {
		return src
	}
	return filterString(src)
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
	pos
	tr       *tree
	codeType itemType
	Code     []byte // The text; may span newlines.
}

func (t *tree) newCode(pos pos, text string, codeType itemType) *codeNode {
	return &codeNode{tr: t, nodeType: nodeCode, pos: pos, Code: []byte(text), codeType: codeType}
}

func (t *codeNode) String() string {
	var b = new(bytes.Buffer)
	t.WriteIn(b)
	return b.String()
}
func (t *codeNode) WriteIn(b io.Writer) {
	switch t.codeType {
	case itemCodeBuffered:
		if t.tr.dialect == DialectB {
			fmt.Fprintf(b, code__buffered, string(t.Code))
			return
		}
		if !golang_mode {
			fmt.Fprintf(b, code__buffered, filterString(string(t.Code)))
			return
		}
		if code, ok := ifAttrArgString(string(t.Code), false); ok {
			fmt.Fprintf(b, code__buffered, `"`+code+`"`)
		} else {
			fmt.Fprintf(b, code__buffered, filterString(string(t.Code)))
		}
	case itemCodeUnescaped:
		if t.tr.dialect == DialectB {
			fmt.Fprintf(b, code__unescaped, string(t.Code))
			return
		}
		if !golang_mode {
			fmt.Fprintf(b, code__unescaped, filterString(string(t.Code)))
			return
		}
		fmt.Fprintf(b, code__unescaped, filterString(string(t.Code)))
	case itemCode:
		fmt.Fprintf(b, code__longcode, filterString(string(t.Code)))
	case itemElse:
		fmt.Fprint(b, code__else)
	case itemElseIf:
		code := string(t.Code)
		if t.tr.dialect != DialectB {
			code = filterString(code)
		}
		fmt.Fprintf(b, code__else_if, code)
	case itemForElse:
		fmt.Fprint(b, code__for_else)
	case itemMixinBlock:
		fmt.Fprint(b, code__mix_block)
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
	pos
	tr        *tree
	blockType itemType
	Name      string
}

func (t *tree) newBlock(pos pos, name string, textType itemType) *blockNode {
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
	pos
	tr       *tree
	textType itemType
	Text     []byte // The text; may span newlines.
}

func (t *tree) newText(pos pos, text []byte, textType itemType) *textNode {
	return &textNode{tr: t, nodeType: nodeText, pos: pos, Text: text, textType: textType}
}

func (t *textNode) String() string {
	var b = new(bytes.Buffer)
	t.WriteIn(b)
	return b.String()
}
func (t *textNode) WriteIn(b io.Writer) {
	switch t.textType {
	case itemComment:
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
	pos
	tr        *tree
	Nodes     []node
	AttrName  []string
	AttrCode  []string
	AttrRest  []string
	MixinName string
	block     []node
	tagType   itemType
}

func (t *tree) newMixin(pos pos) *mixinNode {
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

func (l *mixinNode) tree() *tree {
	return l.tr
}

func (l *mixinNode) String() string {
	var b = new(bytes.Buffer)
	l.WriteIn(b)
	return b.String()
}
func (l *mixinNode) WriteIn(b io.Writer) {
	var (
		attr = new(bytes.Buffer)
		an   = len(l.AttrName)
		rest = len(l.AttrRest)
	)

	if an > 0 {
		fmt.Fprint(attr, mixin__var_bgn)
		if rest > 0 {
			// TODO
			// fmt.Println("-------- ", mixin__var_rest, l.AttrName[an-1], l.AttrRest)
			fmt.Fprintf(attr, mixin__var_rest, strings.TrimLeft(l.AttrName[an-1], "."), l.AttrRest)
			l.AttrName = l.AttrName[:an-1]
		}
		for k, name := range l.AttrName {
			code := l.AttrCode[k]
			if l.tr.dialect != DialectB {
				code = filterString(code)
			}
			fmt.Fprintf(attr, mixin__var, name, code)
		}
		fmt.Fprint(attr, mixin__var_end)
	}
	fmt.Fprintf(b, mixin__bgn, attr)

	if len(l.block) > 0 {
		b.Write([]byte(mixin__var_block_bgn))
		for _, n := range l.block {
			n.WriteIn(b)
		}
		b.Write([]byte(mixin__var_block_end))
	} else {
		b.Write([]byte(mixin__var_block))
	}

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
	n.AttrRest = append([]string(nil), l.AttrRest...)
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

type doctypeNode struct {
	nodeType
	pos
	tr      *tree
	doctype string
}

func (t *tree) newDoctype(pos pos, text string) *doctypeNode {
	doc := ""
	txt := strings.Trim(text, " ")
	if len(txt) > 0 {
		sls := strings.SplitN(txt, " ", 2)
		switch sls[0] {
		case "5", "html":
			doc = `<!DOCTYPE html%s>`
		case "xml":
			doc = `<?xml version="1.0" encoding="utf-8"%s ?>`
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
		} else if doc != "" && len(sls) == 2 {
			doc = fmt.Sprintf(doc, " "+sls[1])
		} else {
			doc = fmt.Sprintf(doc, "")
		}
	} else {
		doc = `<!DOCTYPE html>`
	}
	return &doctypeNode{tr: t, nodeType: nodeDoctype, pos: pos, doctype: doc}
}
func (d *doctypeNode) String() string {
	return fmt.Sprintf(text__str, d.doctype)
}
func (d *doctypeNode) WriteIn(b io.Writer) {
	fmt.Fprintf(b, text__str, d.doctype)
	// b.Write([]byte(d.doctype))
}
func (d *doctypeNode) tree() *tree {
	return d.tr
}
func (d *doctypeNode) Copy() node {
	return &doctypeNode{tr: d.tr, nodeType: nodeDoctype, pos: d.pos, doctype: d.doctype}
}
