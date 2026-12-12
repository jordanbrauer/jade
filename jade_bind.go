package jade

import (
	"sort"
	"strconv"
	"strings"
)

// The binding pass resolves Pug-declared names (each/range loop variables and
// mixin parameters) to Go template variables before emission.
//
// Pug writes `each val, key in .Items` and then refers to `val` and `key` by
// name. Go template has no implicit loop bindings, so the emitter must declare
// `{{ range $key, $val := .Items }}` and rewrite the body to `$val`/`$key`.
// Upstream jade emitted the declarations as a comment instead, which produced
// html/template source that could not execute (PLAN.md §3).
//
// The pass keeps a lexical scope chain, allocates names that do not collide
// with variables visible from the enclosing scopes, and only rewrites
// identifiers that resolve to a declared name. Identifiers inside string
// literals, comments, and selector field names (`.Name`) are left alone.

// scope is one lexical level: the template variable names declared at that
// level, keyed by the Pug name that refers to them.
type scope struct {
	parent *scope
	vars   map[string]string // Pug name -> "$" prefixed template variable
}

func newScope(parent *scope) *scope {
	return &scope{parent: parent, vars: map[string]string{}}
}

// resolve returns the template variable bound to name, innermost scope first.
func (s *scope) resolve(name string) (string, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, true
		}
	}
	return "", false
}

func (s *scope) hasVars() bool {
	for cur := s; cur != nil; cur = cur.parent {
		if len(cur.vars) > 0 {
			return true
		}
	}
	return false
}

// allocated reports whether the template variable "$"+cand is already bound in
// s or an enclosing scope. Shadowing a Pug name is fine, but redeclaring a Go
// template variable would make an enclosing reference resolve to the inner
// binding, so candidates are checked against allocated names, not just Pug
// names.
func (s *scope) allocated(cand string) bool {
	v := "$" + cand
	for cur := s; cur != nil; cur = cur.parent {
		for _, bound := range cur.vars {
			if bound == v {
				return true
			}
		}
	}
	return false
}

// binder walks a parsed tree and applies the binding rules.
type binder struct {
	tree *tree

	// caseSeq numbers the template variables allocated for case blocks. The
	// binder runs once per compilation over the assembled tree (including
	// included and extended files), so names are unique across the emitted
	// source instead of restarting in every included file.
	caseSeq int

	// avoid holds template variables that declarations made inside a mixin's
	// caller block content must not reuse. The enclosing mixin's parameters are
	// still in scope after the block is inlined, so a block-local declaration
	// with the same name would shadow them for the rest of the body.
	avoid map[string]bool
}

// bindName declares name in s under a template variable that is not already
// bound in s or an enclosing scope and not reserved by the active block scope,
// and returns that variable.
func (b *binder) bindName(s *scope, name string) string {
	cand := name
	for i := 1; s.allocated(cand) || b.avoid["$"+cand]; i++ {
		cand = name + strconv.Itoa(i)
	}
	v := "$" + cand
	s.vars[name] = v
	return v
}

// reserveVars returns avoid extended with every template variable in vars. The
// result is a fresh map when something is added, so a nested reservation cannot
// leak into a sibling scope.
func reserveVars(avoid map[string]bool, vars map[string]string) map[string]bool {
	if len(vars) == 0 {
		return avoid
	}
	out := make(map[string]bool, len(avoid)+len(vars))
	for v := range avoid {
		out[v] = true
	}
	for _, v := range vars {
		out[v] = true
	}
	return out
}

// bind runs the binding pass once for the tree. It must happen before emission
// and after every parse (including includes and extends), because only the
// assembled tree knows the full nesting of loops and mixins.
func (t *tree) bind() {
	if t.bound {
		return
	}
	t.bound = true

	b := &binder{tree: t}
	root := newScope(nil)
	b.nodes(t.Root.Nodes, root)

	// Block bodies live in t.block, not under t.Root, but are emitted by
	// blockNode; bind them in a fixed order so output stays deterministic.
	names := make([]string, 0, len(t.block))
	for name := range t.block {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if blk := t.block[name]; blk != nil {
			b.nodes(blk.Nodes, root)
		}
	}
}

func (b *binder) nodes(ns []node, s *scope) {
	for _, n := range ns {
		b.node(n, s)
	}
}

func (b *binder) node(n node, s *scope) {
	switch v := n.(type) {
	case *listNode:
		b.nodes(v.Nodes, s)
	case *tagNode:
		for i, code := range v.AttrCode {
			if b.tree.dialect == DialectB && i < len(v.AttrFrags) && len(v.AttrFrags[i]) > 1 {
				v.AttrCode[i] = b.mergedAttr(v.tr, v.AttrFrags[i], s, v.pos)
				continue
			}
			v.AttrCode[i] = b.attrExpr(v.tr, code, s, v.pos)
		}
		b.nodes(v.Nodes, s)
	case *condNode:
		switch v.condType {
		case itemFor, itemEach, itemForIfNotContain:
			b.each(v, s)
		default:
			v.cond = b.expr(v.tr, v.cond, s, v.pos)
			b.nodes(v.Nodes, s)
		}
	case *caseNode:
		// The case expression and every when value are ordinary expressions in
		// the active dialect: they resolve loop and mixin variables, and dialect
		// B translates them (or diagnoses what B does not support). Branch
		// bodies share the enclosing scope: case introduces no binding.
		v.varName = b.nextCaseVar(s)
		v.cond = b.expr(v.tr, v.cond, s, v.pos)
		for _, br := range v.Branches {
			br.cond = b.expr(v.tr, br.cond, s, br.pos)
			b.nodes(br.Nodes, s)
		}
		b.nodes(v.Default, s)
	case *codeNode:
		// Only code nodes that carry an expression are translated. Control-flow
		// nodes such as `else` and `each ... else` use the token text as a
		// keyword, not as an expression, and unbuffered `-` code is emitted as
		// a template comment.
		switch v.codeType {
		case itemCode, itemElse, itemForElse:
			return
		}
		v.Code = []byte(b.expr(v.tr, string(v.Code), s, v.pos))
	case *mixinNode:
		b.mixin(v, s)
	case *mixinBlockNode:
		// The caller block content was bound once by b.mixin in the caller's
		// scope; binding it again inside the mixin body would resolve it against
		// the mixin parameters.
	case *blockNode, *textNode, *doctypeNode:
		// No inline expressions. Block bodies are bound through tree.block.
	}
}

// each binds an each/range node: the range expression is resolved in the
// enclosing scope, then the loop variables are declared for the body only.
func (b *binder) each(n *condNode, s *scope) {
	key, val, src, ok := n.parseForArgs()
	if !ok {
		n.cond = b.expr(n.tr, n.cond, s, n.pos)
		b.nodes(n.Nodes, s)
		return
	}

	n.forExpr = b.expr(n.tr, strings.Trim(src, " "), s, n.pos)

	inner := newScope(s)
	n.forVal = b.bindName(inner, val)
	if key != "" && key != "_" {
		// Go range declares the key first: `range $key, $val := expr`.
		n.forKey = b.bindName(inner, key)
	}
	b.nodes(n.Nodes, inner)
}

// mixin binds mixin parameters. The use-site argument expressions are resolved
// in the caller's scope, then each parameter is declared for the mixin body.
func (b *binder) mixin(n *mixinNode, s *scope) {
	// The attribute slices may be shared with the mixin declaration and other
	// uses, so bind a copy rather than rewriting them in place.
	n.AttrName = append([]string(nil), n.AttrName...)
	n.AttrCode = append([]string(nil), n.AttrCode...)

	inner := newScope(s)
	for i, name := range n.AttrName {
		if i >= len(n.AttrCode) {
			break
		}
		n.AttrCode[i] = b.expr(n.tr, n.AttrCode[i], s, n.pos)

		rest := strings.HasPrefix(name, "...")
		base := strings.TrimLeft(name, ".")
		if base == "" {
			continue
		}
		v := b.bindName(inner, base)
		if rest {
			// Keep the rest spelling: mixinNode.WriteIn strips the dots again.
			n.AttrName[i] = "..." + strings.TrimPrefix(v, "$")
			continue
		}
		n.AttrName[i] = strings.TrimPrefix(v, "$")
	}
	// Caller block content is written in the caller's scope, not the mixin's
	// parameter scope: Pug block content closes over the call site, so a mixin
	// parameter of the same name must not capture a caller variable. The block is
	// inlined before the rest of the body, so every declaration inside it also
	// avoids this mixin's parameter variables; otherwise `{{ $x := }}` in the
	// block would shadow a parameter the body still uses.
	saved := b.avoid
	b.avoid = reserveVars(saved, inner.vars)
	b.nodes(n.block, s)
	b.avoid = saved
	b.nodes(n.Nodes, inner)
}

// nextCaseVar returns the template variable that holds one emitted case
// expression. Names are unique across a compilation and never reuse a loop or
// mixin binding visible at this point, so nested cases, a mixin expanded more
// than once and a case inside inlined include files neither collide with each
// other nor with author variables; `$__case<N>` is therefore reserved for the
// compiler. The result is deterministic for a given source.
func (b *binder) nextCaseVar(s *scope) string {
	for {
		b.caseSeq++
		cand := "__case" + strconv.Itoa(b.caseSeq)
		if !s.allocated(cand) {
			return cand
		}
	}
}

// expr rewrites a Pug expression for emission. Dialect A rewrites references
// to bound variables; dialect B translates the Go-expression subset to template
// funcs and resolves bare identifiers against the same scope chain. owner is
// the tree that contains the node, so a diagnostic in an included or extended
// file names that file and its line rather than the root template's.
func (b *binder) expr(owner *tree, src string, s *scope, p pos) string {
	if b.tree.dialect == DialectB {
		return b.exprB(owner, src, s, p)
	}
	if src == "" || !s.hasVars() {
		return src
	}

	var out strings.Builder
	out.Grow(len(src))
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '"' || c == '\'':
			j := skipQuoted(src, i, c)
			out.WriteString(src[i:j])
			i = j
		case c == '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 {
				out.WriteString(src[i:])
				i = len(src)
				continue
			}
			j += i + 2
			out.WriteString(src[i:j])
			i = j
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			j := strings.Index(src[i+2:], "*/")
			if j < 0 {
				out.WriteString(src[i:])
				i = len(src)
				continue
			}
			j += i + 4
			out.WriteString(src[i:j])
			i = j
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			out.WriteString(src[i:])
			i = len(src)
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && isNumberRune(src[j]) {
				j++
			}
			out.WriteString(src[i:j])
			i = j
		case (c == '.' || c == '$') && i+1 < len(src) && isNameStart(src[i+1]):
			// Field selectors (`.Name`) and existing template variables
			// (`$name`) are not Pug bindings; keep them verbatim.
			j := scanName(src, i+1)
			out.WriteString(src[i:j])
			i = j
		case isNameStart(c):
			j := scanName(src, i)
			name := src[i:j]
			if v, ok := s.resolve(name); ok {
				out.WriteString(v)
			} else {
				out.WriteString(name)
			}
			i = j
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}

// exprB translates a dialect B expression and turns every unsupported
// expression into a source-located diagnostic. Emission never sees a
// half-translated expression.
func (b *binder) exprB(owner *tree, src string, s *scope, p pos) string {
	out, err := translateB(src, s)
	if err != nil {
		owner.fail(p, "dialect B expression %q: %v", strings.TrimSpace(src), err)
	}
	return out
}

// attrExpr translates one tag attribute value for dialect B. Quoted values are
// Pug attribute literals, including HTMX/Alpine/Tailwind client expressions, so
// they bypass go/parser entirely and keep the literal emission path shared with
// dialect A.
func (b *binder) attrExpr(owner *tree, src string, s *scope, p pos) string {
	if b.tree.dialect != DialectB {
		return b.expr(owner, src, s, p)
	}
	if isQuoteQuoted(src) {
		if _, ok := attrLiteral(src); ok {
			return src
		}
	}

	out, err := translateB(src, s)
	if err != nil {
		owner.fail(p, "dialect B expression %q: %v", strings.TrimSpace(src), err)
	}
	return out
}

// mergedAttr translates the fragments tagNode.attr records for a repeated
// attribute (Pug class shorthand and duplicate attributes). All-literal
// fragments collapse back into one quoted string so class shorthand stays a
// literal attribute; mixed fragments translate each expression and concatenate
// with the template print built-in. Keeping the fragments structured means a
// string literal containing ` " " ` is never mistaken for a merge boundary.
func (b *binder) mergedAttr(owner *tree, parts []string, s *scope, p pos) string {
	literals := make([]string, len(parts))
	translated := make([]string, len(parts))
	allLiteral := true
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			owner.fail(p, "dialect B expression: empty merged attribute fragment")
		}
		if v, ok := attrLiteral(part); ok {
			literals[i] = v
			continue
		}
		allLiteral = false
		out, err := translateB(part, s)
		if err != nil {
			owner.fail(p, "dialect B expression %q: %v", part, err)
		}
		translated[i] = out
	}
	if allLiteral {
		return quoteAttrLiteral(strings.Join(literals, " "))
	}

	values := make([]string, 0, len(parts)*2)
	for i := range parts {
		if i > 0 {
			values = append(values, `" "`)
		}
		if translated[i] == "" {
			values = append(values, strconv.Quote(literals[i]))
		} else {
			values = append(values, translated[i])
		}
	}
	return "(print " + strings.Join(values, " ") + ")"
}

// quoteAttrLiteral encodes a value the way the attribute literal emitter
// expects it: a double-quoted Pug value where only the delimiter quote is
// backslash-escaped. strconv.Quote would add Go escapes that attrLiteral does
// not decode, so a Windows path or client-side regexp would gain backslashes.
func quoteAttrLiteral(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		if s[i] == '"' {
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	b.WriteByte('"')
	return b.String()
}

// skipQuoted returns the index just past a quoted literal starting at i.
func skipQuoted(src string, i int, quote byte) int {
	for i++; i < len(src); i++ {
		if src[i] == '\\' {
			i++
			continue
		}
		if src[i] == quote {
			return i + 1
		}
	}
	return len(src)
}

// scanName returns the index just past the identifier starting at i.
func scanName(src string, i int) int {
	for i < len(src) && isNameRune(src[i]) {
		i++
	}
	return i
}

func isNameStart(c byte) bool {
	return c == '_' || c >= 0x80 || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNameRune(c byte) bool {
	return isNameStart(c) || (c >= '0' && c <= '9')
}

// isNumberRune covers decimal, hex and exponent spellings so `1e5` and `0x1f`
// are never mistaken for identifiers.
func isNumberRune(c byte) bool {
	return isNameRune(c) || c == '.'
}
