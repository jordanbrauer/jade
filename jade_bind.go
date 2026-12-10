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

// unique returns a variable base name whose template variable is not already
// bound in s, so nested loops that reuse a Pug name still declare distinct
// Go template variables.
func (s *scope) unique(name string) string {
	cand := name
	for i := 1; s.allocated(cand); i++ {
		cand = name + strconv.Itoa(i)
	}
	return cand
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

// bind declares name in s under a non-colliding template variable and returns
// that variable.
func (s *scope) bind(name string) string {
	v := "$" + s.unique(name)
	s.vars[name] = v
	return v
}

// binder walks a parsed tree and applies the binding rules.
type binder struct{}

// bind runs the binding pass once for the tree. It must happen before emission
// and after every parse (including includes and extends), because only the
// assembled tree knows the full nesting of loops and mixins.
func (t *tree) bind() {
	if t.bound {
		return
	}
	t.bound = true

	b := new(binder)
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
			v.AttrCode[i] = b.expr(code, s)
		}
		b.nodes(v.Nodes, s)
	case *condNode:
		switch v.condType {
		case itemFor, itemEach, itemForIfNotContain:
			b.each(v, s)
		default:
			v.cond = b.expr(v.cond, s)
			b.nodes(v.Nodes, s)
		}
	case *codeNode:
		// Unbuffered `-` code is emitted as a template comment, so its text is
		// documentation rather than a live expression.
		if v.codeType == itemCode {
			return
		}
		v.Code = []byte(b.expr(string(v.Code), s))
	case *mixinNode:
		b.mixin(v, s)
	case *blockNode, *textNode, *doctypeNode:
		// No inline expressions. Block bodies are bound through tree.block.
	}
}

// each binds an each/range node: the range expression is resolved in the
// enclosing scope, then the loop variables are declared for the body only.
func (b *binder) each(n *condNode, s *scope) {
	key, val, src, ok := n.parseForArgs()
	if !ok {
		n.cond = b.expr(n.cond, s)
		b.nodes(n.Nodes, s)
		return
	}

	n.forExpr = b.expr(strings.Trim(src, " "), s)

	inner := newScope(s)
	n.forVal = inner.bind(val)
	if key != "" && key != "_" {
		// Go range declares the key first: `range $key, $val := expr`.
		n.forKey = inner.bind(key)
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
		n.AttrCode[i] = b.expr(n.AttrCode[i], s)

		rest := strings.HasPrefix(name, "...")
		base := strings.TrimLeft(name, ".")
		if base == "" {
			continue
		}
		v := inner.bind(base)
		if rest {
			// Keep the rest spelling: mixinNode.WriteIn strips the dots again.
			n.AttrName[i] = "..." + strings.TrimPrefix(v, "$")
			continue
		}
		n.AttrName[i] = strings.TrimPrefix(v, "$")
	}
	b.nodes(n.block, inner)
	b.nodes(n.Nodes, inner)
}

// expr rewrites references to bound variables in a Go template expression.
func (b *binder) expr(src string, s *scope) string {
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
