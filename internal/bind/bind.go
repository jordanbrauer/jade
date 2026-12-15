// Package bind applies the lexical binding pass to the internal syntax tree.
// It resolves Pug-declared names (each/range loop variables, case captures and
// mixin parameters) to Go template variables before emission, and it translates
// expressions through the narrow internal/expr lookup contract.
package bind

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/expr"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// The binding pass resolves Pug-declared names (each/range loop variables and
// mixin parameters) to Go template variables before emission.
//
// Pug writes `each val, key in Items` and then refers to `val` and `key` by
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

// Resolve returns the template variable bound to name, innermost scope first,
// implementing the narrow lookup contract internal/expr depends on.
func (s *scope) Resolve(name string) (string, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if v, ok := cur.vars[name]; ok {
			return v, true
		}
	}
	return "", false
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

// Error is a source-located binding diagnostic. The root compiler converts it
// to the public *jade.Error at the package boundary.
type Error struct {
	Source *ast.Source
	Pos    syntax.Pos
	Msg    string
}

// Error renders the diagnostic as "name:line:column: message".
func (e *Error) Error() string {
	var b strings.Builder
	name := ""
	line, col := 0, 0
	if e.Source != nil {
		name = e.Source.Name
		line, col = e.Source.LineCol(e.Pos)
	}
	b.WriteString(name)
	if name == "" {
		b.WriteString("template")
	}
	if line > 0 {
		fmt.Fprintf(&b, ":%d", line)
		if col > 0 {
			fmt.Fprintf(&b, ":%d", col)
		}
	}
	b.WriteString(": ")
	b.WriteString(e.Msg)
	return b.String()
}

// Bind runs the lexical binding pass once over the assembled root and named
// block bodies. It must happen before emission and after every parse (including
// includes and extends), because only the assembled tree knows the full nesting
// of loops and mixins. Blocks are bound in sorted name order so output stays
// deterministic.
func Bind(root *ast.List, blocks map[string]*ast.List) (err error) {
	defer func() {
		if e := recover(); e != nil {
			switch v := e.(type) {
			case *Error:
				err = v
			case error:
				err = &Error{Msg: "internal compiler error: " + v.Error()}
			default:
				err = &Error{Msg: fmt.Sprintf("internal compiler error: %v", v)}
			}
		}
	}()

	b := &binder{}
	rootScope := newScope(nil)
	if root != nil {
		b.nodes(root.Nodes, rootScope)
	}

	names := make([]string, 0, len(blocks))
	for name := range blocks {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if blk := blocks[name]; blk != nil {
			b.nodes(blk.Nodes, rootScope)
		}
	}
	return nil
}

// fail aborts the binding pass with a source-located diagnostic. Bind recovers
// it and returns it as an error.
func (b *binder) fail(owner *ast.Source, p syntax.Pos, format string, args ...interface{}) {
	panic(&Error{Source: owner, Pos: p, Msg: fmt.Sprintf(format, args...)})
}

func (b *binder) nodes(ns []ast.Node, s *scope) {
	for _, n := range ns {
		b.node(n, s)
	}
}

func (b *binder) node(n ast.Node, s *scope) {
	switch v := n.(type) {
	case *ast.List:
		b.nodes(v.Nodes, s)
	case *ast.Tag:
		for i, code := range v.AttrCode {
			var fragPos []syntax.Pos
			if i < len(v.AttrFragPos) {
				fragPos = v.AttrFragPos[i]
			}
			if i < len(v.AttrFrags) && len(v.AttrFrags[i]) > 1 {
				if val, ok := b.bindMergedInterp(v.Origin(), v.AttrFrags[i], fragPos, s, v.Offset()); ok {
					v.SetAttrBound(i, val)
					continue
				}
				v.AttrCode[i] = b.mergedAttr(v.Origin(), v.AttrFrags[i], s, v.Offset())
				continue
			}
			p := v.Offset()
			if len(fragPos) > 0 {
				p = fragPos[0]
			}
			if val, ok := b.bindInterpAttr(v.Origin(), code, s, p); ok {
				v.SetAttrBound(i, val)
				continue
			}
			v.AttrCode[i] = b.attrExpr(v.Origin(), code, s, p)
		}
		for i := range v.Spreads {
			src := strings.TrimSpace(v.Spreads[i].Expr)
			if src == "" {
				b.fail(v.Origin(), v.Spreads[i].Pos, "&attributes is missing an expression")
			}
			if kind := expr.StaticSpreadNonMapKind(src); kind != "" {
				b.fail(v.Origin(), v.Spreads[i].Pos, "&attributes expects a map value, got %s", kind)
			}
			v.Spreads[i].Expr = b.expr(v.Origin(), src, s, v.Spreads[i].Pos)
		}
		b.nodes(v.Nodes, s)
	case *ast.Cond:
		switch v.CondType {
		case syntax.TokenFor, syntax.TokenEach, syntax.TokenForIfNotContain:
			b.each(v, s)
		default:
			v.Cond = b.expr(v.Origin(), v.Cond, s, v.Offset())
			b.nodes(v.Nodes, s)
		}
	case *ast.Case:
		// The case expression and every when value are ordinary expressions:
		// they resolve loop and mixin variables, and the translator diagnoses
		// anything outside the supported subset. Branch bodies share the
		// enclosing scope: case introduces no binding.
		v.VarName = b.nextCaseVar(s)
		v.Cond = b.expr(v.Origin(), v.Cond, s, v.Offset())
		for _, br := range v.Branches {
			br.Cond = b.expr(v.Origin(), br.Cond, s, br.Pos)
			b.nodes(br.Nodes, s)
		}
		b.nodes(v.Default, s)
	case *ast.Code:
		// Only code nodes that carry an expression are translated. Control-flow
		// nodes such as `else` and `each ... else` use the token text as a
		// keyword, not as an expression, and unbuffered `-` code is emitted as
		// a template comment.
		switch v.CodeType {
		case syntax.TokenCode, syntax.TokenElse, syntax.TokenForElse:
			return
		}
		v.Code = []byte(b.expr(v.Origin(), string(v.Code), s, v.Offset()))
	case *ast.Mixin:
		b.mixin(v, s)
	case *ast.MixinBlock:
		// The caller block content was bound once by b.mixin in the caller's
		// scope; binding it again inside the mixin body would resolve it against
		// the mixin parameters.
	case *ast.Block, *ast.Text, *ast.Doctype, *ast.Filter:
		// No inline expressions. Block bodies are bound through the block table;
		// filters were already evaluated at compile time during parsing.
	}
}

// each binds an each/range node: the range expression is resolved in the
// enclosing scope, then the loop variables are declared for the body only.
func (b *binder) each(n *ast.Cond, s *scope) {
	key, val, src, ok := n.ParseForArgs()
	if !ok {
		n.Cond = b.expr(n.Origin(), n.Cond, s, n.Offset())
		b.nodes(n.Nodes, s)
		return
	}

	n.ForExpr = b.expr(n.Origin(), strings.Trim(src, " "), s, n.Offset())

	inner := newScope(s)
	n.ForVal = b.bindName(inner, val)
	if key != "" && key != "_" {
		// Go range declares the key first: `range $key, $val := expr`.
		n.ForKey = b.bindName(inner, key)
	}
	b.nodes(n.Nodes, inner)
}

// mixin binds mixin parameters. The use-site argument expressions are resolved
// in the caller's scope, then each parameter is declared for the mixin body.
func (b *binder) mixin(n *ast.Mixin, s *scope) {
	// The attribute slices may be shared with the mixin declaration and other
	// uses, so bind a copy rather than rewriting them in place.
	n.AttrName = append([]string(nil), n.AttrName...)
	n.AttrCode = append([]string(nil), n.AttrCode...)

	inner := newScope(s)
	for i, name := range n.AttrName {
		if i >= len(n.AttrCode) {
			break
		}
		if strings.HasPrefix(name, "...") {
			// Translate each trailing argument on its own so a top-level
			// expression such as a parenthesized ternary keeps its normal
			// semantics, then build the template-data list expression.
			parts := make([]string, len(n.RestArgs))
			for j, arg := range n.RestArgs {
				parts[j] = b.expr(n.Origin(), arg, s, n.Offset())
			}
			if len(parts) == 0 {
				n.AttrCode[i] = "(list)"
			} else {
				n.AttrCode[i] = "(list " + strings.Join(parts, " ") + ")"
			}
		} else {
			n.AttrCode[i] = b.expr(n.Origin(), n.AttrCode[i], s, n.Offset())
		}

		base := strings.TrimLeft(name, ".")
		if base == "" {
			continue
		}
		v := b.bindName(inner, base)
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
	b.nodes(n.Block, s)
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

// expr rewrites a Pug expression for emission: it translates the Go-expression
// subset to template funcs and resolves bare identifiers against the scope
// chain. owner is the tree that contains the node, so a diagnostic in an
// included or extended file names that file and its line rather than the root
// template's.
func (b *binder) expr(owner *ast.Source, src string, s *scope, p syntax.Pos) string {
	out, err := expr.Translate(src, s)
	if err != nil {
		b.fail(owner, p, "unsupported expression %q: %v", strings.TrimSpace(src), err)
	}
	return out
}

// bindInterpAttr parses one complete quoted attribute literal for unescaped
// #{...}/!{...} interpolation and translates its expression segments in the
// active scope. It returns ok=false when the value has no interpolation (or is
// not a complete quoted literal), so ordinary quoted client values stay opaque.
func (b *binder) bindInterpAttr(owner *ast.Source, src string, s *scope, p syntax.Pos) (*ast.AttrValue, bool) {
	if !ast.IsQuoteQuoted(src) {
		return nil, false
	}
	if _, ok := ast.AttrLiteral(src); !ok {
		return nil, false
	}
	return b.parseAttrInterp(owner, src, s, p)
}

// parseAttrInterp parses and translates the interpolation segments of one
// quoted attribute value token whose source starts at p.
func (b *binder) parseAttrInterp(owner *ast.Source, src string, s *scope, p syntax.Pos) (*ast.AttrValue, bool) {
	parts, hasInterp, ierr := parseQuotedAttrInterpolation(src)
	if ierr != nil {
		b.fail(owner, p+syntax.Pos(ierr.offset), "%s", ierr.msg)
	}
	if !hasInterp {
		return nil, false
	}
	val := &ast.AttrValue{}
	for _, part := range parts {
		if !part.dynamic {
			if part.lit != "" {
				val.Parts = append(val.Parts, ast.AttrSegment{Lit: part.lit})
			}
			continue
		}
		out, err := expr.Translate(part.expr, s)
		if err != nil {
			b.fail(owner, p+syntax.Pos(part.offset)+2, "unsupported expression %q: %v", strings.TrimSpace(part.expr), err)
		}
		val.Parts = append(val.Parts, ast.AttrSegment{
			Expr:    out,
			Dynamic: true,
			Trusted: part.trusted,
		})
	}
	return val, true
}

// bindMergedInterp binds a repeated/merged attribute when any fragment
// contains interpolation. Fragments that are ordinary literals or expressions
// are converted into literal/dynamic segments and joined with the same single
// space merge rule as mergedAttr. When no fragment interpolates, it returns
// ok=false so the existing mergedAttr path (and its emitted shape) is kept.
func (b *binder) bindMergedInterp(owner *ast.Source, frags []string, positions []syntax.Pos, s *scope, p syntax.Pos) (*ast.AttrValue, bool) {
	parsed := make([]*ast.AttrValue, len(frags))
	anyInterp := false
	for i, raw := range frags {
		part := strings.TrimSpace(raw)
		if part == "" {
			b.fail(owner, p, "attribute merge: empty expression fragment")
		}
		if !ast.IsQuoteQuoted(part) {
			continue
		}
		if _, ok := ast.AttrLiteral(part); !ok {
			continue
		}
		pp := p
		if i < len(positions) {
			pp = positions[i]
		}
		val, ok := b.parseAttrInterp(owner, part, s, pp)
		if ok {
			parsed[i] = val
			anyInterp = true
		}
	}
	if !anyInterp {
		return nil, false
	}
	val := &ast.AttrValue{}
	for i, raw := range frags {
		part := strings.TrimSpace(raw)
		if i > 0 {
			val.Parts = append(val.Parts, ast.AttrSegment{Lit: " "})
		}
		if parsed[i] != nil {
			val.Parts = append(val.Parts, parsed[i].Parts...)
			continue
		}
		if lit, ok := ast.AttrLiteral(part); ok {
			if lit != "" {
				val.Parts = append(val.Parts, ast.AttrSegment{Lit: lit})
			}
			continue
		}
		out, err := expr.Translate(part, s)
		if err != nil {
			b.fail(owner, p, "unsupported expression %q: %v", part, err)
		}
		val.Parts = append(val.Parts, ast.AttrSegment{Expr: out, Dynamic: true})
	}
	return val, true
}

// attrExpr translates one tag attribute value. Quoted values are Pug attribute
// literals, including HTMX/Alpine/Tailwind client expressions, so they bypass
// go/parser entirely and keep the literal emission path.
func (b *binder) attrExpr(owner *ast.Source, src string, s *scope, p syntax.Pos) string {
	if ast.IsQuoteQuoted(src) {
		if _, ok := ast.AttrLiteral(src); ok {
			return src
		}
	}
	return b.expr(owner, src, s, p)
}

// mergedAttr translates the fragments a tag records for a repeated
// attribute (Pug class shorthand and duplicate attributes). All-literal
// fragments collapse back into one quoted string so class shorthand stays a
// literal attribute; mixed fragments translate each expression and concatenate
// with the template print built-in. Keeping the fragments structured means a
// string literal containing ` " " ` is never mistaken for a merge boundary.
func (b *binder) mergedAttr(owner *ast.Source, parts []string, s *scope, p syntax.Pos) string {
	literals := make([]string, len(parts))
	translated := make([]string, len(parts))
	allLiteral := true
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			b.fail(owner, p, "attribute merge: empty expression fragment")
		}
		if v, ok := ast.AttrLiteral(part); ok {
			literals[i] = v
			continue
		}
		allLiteral = false
		out, err := expr.Translate(part, s)
		if err != nil {
			b.fail(owner, p, "unsupported expression %q: %v", part, err)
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
		} else if s[i] == '\\' && i+2 < len(s) && (s[i+1] == '#' || s[i+1] == '!') && s[i+2] == '{' {
			// attrLiteral decodes `\#{`/`\!{`, so double the backslash to keep
			// the literal backslash through a merged-attribute round trip.
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	b.WriteByte('"')
	return b.String()
}
