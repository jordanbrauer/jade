// Package expr translates the documented Go-expression subset into
// html/template expression text.
//
// It parses and rewrites expressions only: it never walks the syntax tree,
// allocates template variables, emits template source, or reads files. Bare
// identifiers resolve to the data root unless the caller's narrow Scope
// lookup reports a declared binding, so the expression language is independent
// of how lexical scopes are stored.
package expr

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

// Scope is the expression translator's only view of lexical binding. Resolve
// reports the "$"-prefixed Go template variable bound to a Pug-declared name
// (innermost binding first), with ok=false when name is not a declared binding.
// The translator never allocates, inspects or walks the scope chain itself.
type Scope interface {
	Resolve(name string) (string, bool)
}

// The expression translator is a Go-expression front end, not JavaScript. It
// parses the documented subset with go/parser.ParseExpr and rewrites it to
// html/template function calls:
//
//	Count + 1              ->  (add .Count 1)
//	User.Name              ->  .User.Name
//	Items[0]               ->  (index .Items 0)
//	Count > 2 ? "a" : "b"  ->  (ternary (gt .Count 2) "a" "b")
//
// Bare identifiers resolve to the data root unless the binding pass has
// declared them as a loop or mixin variable; $name is left as a template
// variable. Unsupported Go expressions are diagnostics, never silently wrong
// output.

// binaryOps maps the Go operators the translator supports to the template
// functions that implement them. Comparisons and boolean logic use the
// html/template built-ins (eq/ne/lt/le/gt/ge/and/or) so short-circuiting and
// truthiness stay Go template semantics rather than JavaScript semantics.
var binaryOps = map[token.Token]string{
	token.ADD: "add",
	token.SUB: "sub",
	token.MUL: "mul",
	token.QUO: "div",
	token.REM: "mod",

	token.EQL: "eq",
	token.NEQ: "ne",
	token.LSS: "lt",
	token.LEQ: "le",
	token.GTR: "gt",
	token.GEQ: "ge",

	token.LAND: "and",
	token.LOR:  "or",
}

// expressionTranslator translates one expression. It carries only the scope
// lookup contract; per-expression parsing state lives in expressionParse.
type expressionTranslator struct{ scope Scope }

// Translate translates src to html/template expression text. It returns an
// error for any expression outside the documented subset. A nil scope treats
// every bare identifier as an unbound data-root field.
func Translate(src string, scope Scope) (string, error) {
	tr := &expressionTranslator{scope: scope}
	return tr.expr(strings.TrimSpace(src))
}

func (tr *expressionTranslator) expr(src string) (string, error) {
	if src == "" {
		return "", fmt.Errorf("empty expression")
	}

	// The ternary is the lowest-precedence operator and is not Go syntax, so
	// it is split before go/parser sees the expression. Branches recurse, so a
	// ternary may appear in the condition, the then branch or the else branch.
	if cond, yes, no, ok := splitTernary(src); ok {
		c, err := tr.expr(cond)
		if err != nil {
			return "", err
		}
		y, err := tr.expr(yes)
		if err != nil {
			return "", err
		}
		n, err := tr.expr(no)
		if err != nil {
			return "", err
		}
		return "(ternary " + c + " " + y + " " + n + ")", nil
	}

	// A ternary wrapped in parentheses is accepted, so `(a ? b : c)` works in
	// an attribute or a buffered expression. A ternary nested inside another
	// operator (`1 + (a ? b : c)`) is rejected by go/parser with a diagnostic.
	if inner, ok := stripOuterParens(src); ok {
		if _, _, _, isTernary := splitTernary(inner); isTernary {
			s, err := tr.expr(inner)
			if err != nil {
				return "", err
			}
			return "(" + s + ")", nil
		}
	}

	p := &expressionParse{scope: tr.scope, vars: map[string]string{}}
	normalized, err := normalizeQuotes(src)
	if err != nil {
		return "", err
	}
	normalized, err = p.rewriteVars(normalized)
	if err != nil {
		return "", err
	}
	node, err := parser.ParseExpr(normalized)
	if err != nil {
		return "", fmt.Errorf("not a supported Go expression: %v", err)
	}
	return p.node(node)
}

// expressionParse holds the state for one parsed expression: the placeholder names that
// stand in for `$var` spellings go/parser cannot read, and the scope used to
// resolve bare identifiers.
type expressionParse struct {
	scope  Scope
	prefix string            // identifier prefix used for $var placeholders
	vars   map[string]string // placeholder -> original $var spelling
}

// rewriteVars replaces `$name` and `$` with valid Go identifiers before
// go/parser runs. The placeholders are translated back by ident, so `$name`
// stays a template variable and is never treated as a data field.
func (p *expressionParse) rewriteVars(src string) (string, error) {
	prefix := "__jadeExprVar"
	for strings.Contains(src, prefix) {
		prefix += "_"
	}
	p.prefix = prefix

	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		switch src[i] {
		case '"':
			j := skipQuoted(src, i, '"')
			b.WriteString(src[i:j])
			i = j
		case '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 {
				return "", fmt.Errorf("unterminated raw string literal")
			}
			j += i + 2
			b.WriteString(src[i:j])
			i = j
		case '\'':
			j := skipQuoted(src, i, '\'')
			b.WriteString(src[i:j])
			i = j
		case '$':
			if i+1 < len(src) && isNameStart(src[i+1]) {
				j := scanName(src, i+1)
				b.WriteString(p.placeholder(src[i:j]))
				i = j
				continue
			}
			b.WriteString(p.placeholder("$"))
			i++
		default:
			b.WriteByte(src[i])
			i++
		}
	}
	return b.String(), nil
}

func (p *expressionParse) placeholder(name string) string {
	ph := p.prefix + strconv.Itoa(len(p.vars))
	p.vars[ph] = name
	return ph
}

// node translates one Go AST expression node.
func (p *expressionParse) node(n ast.Expr) (string, error) {
	switch v := n.(type) {
	case *ast.ParenExpr:
		s, err := p.node(v.X)
		if err != nil {
			return "", err
		}
		return "(" + s + ")", nil

	case *ast.BasicLit:
		switch v.Kind {
		case token.INT, token.FLOAT, token.STRING:
			return v.Value, nil
		case token.CHAR:
			return "", fmt.Errorf("rune literals are not supported; use a number or a string")
		case token.IMAG:
			return "", fmt.Errorf("imaginary literals are not supported")
		default:
			return "", fmt.Errorf("literal %s is not supported", v.Value)
		}

	case *ast.Ident:
		if orig, ok := p.vars[v.Name]; ok {
			return orig, nil
		}
		switch v.Name {
		case "true", "false", "nil":
			return v.Name, nil
		}
		// A bare identifier is the data root (`Name` -> `.Name`). Bound
		// loop/mixin names are not bare: the scope maps them to a `$var`
		// through the placeholder path above.
		if p.scope != nil {
			if v, ok := p.scope.Resolve(v.Name); ok {
				return v, nil
			}
		}
		return "." + v.Name, nil

	case *ast.SelectorExpr:
		if isConstant(v.X) {
			return "", fmt.Errorf("selector on a literal or predeclared value is not supported")
		}
		x, err := p.node(v.X)
		if err != nil {
			return "", err
		}
		return x + "." + v.Sel.Name, nil

	case *ast.CallExpr:
		return p.call(v)

	case *ast.UnaryExpr:
		x, err := p.node(v.X)
		if err != nil {
			return "", err
		}
		switch v.Op {
		case token.NOT:
			return "(not " + x + ")", nil
		case token.SUB:
			return "(neg " + x + ")", nil
		case token.ADD:
			return "(pos " + x + ")", nil
		default:
			return "", fmt.Errorf("unary operator %s is not supported", v.Op)
		}

	case *ast.BinaryExpr:
		helper, ok := binaryOps[v.Op]
		if !ok {
			return "", fmt.Errorf("operator %s is not supported", v.Op)
		}
		x, err := p.node(v.X)
		if err != nil {
			return "", err
		}
		y, err := p.node(v.Y)
		if err != nil {
			return "", err
		}
		return "(" + helper + " " + x + " " + y + ")", nil

	case *ast.IndexExpr:
		x, err := p.node(v.X)
		if err != nil {
			return "", err
		}
		index, err := p.node(v.Index)
		if err != nil {
			return "", err
		}
		return "(index " + x + " " + index + ")", nil

	case *ast.SliceExpr:
		return p.slice(v)

	case *ast.FuncLit:
		return "", fmt.Errorf("closures (function literals) are not supported")

	case *ast.CompositeLit:
		return "", fmt.Errorf("composite literals are not supported; pass data or call a helper function")

	case *ast.StarExpr:
		return "", fmt.Errorf("pointer expressions are not supported")

	case *ast.TypeAssertExpr:
		return "", fmt.Errorf("type assertions are not supported")

	case *ast.KeyValueExpr:
		return "", fmt.Errorf("key/value expressions are not supported")

	case *ast.ChanType, *ast.MapType, *ast.ArrayType, *ast.StructType,
		*ast.InterfaceType, *ast.FuncType:
		return "", fmt.Errorf("type expressions are not supported")

	default:
		return "", fmt.Errorf("unsupported Go expression %T", n)
	}
}

// isConstant reports whether n is a literal or a predeclared identifier, so a
// selector such as `"abc".Len` or `true.Name` is diagnosed instead of emitted
// as template syntax html/template cannot parse.
func isConstant(n ast.Expr) bool {
	switch v := n.(type) {
	case *ast.BasicLit:
		return true
	case *ast.ParenExpr:
		return isConstant(v.X)
	case *ast.Ident:
		return v.Name == "true" || v.Name == "false" || v.Name == "nil"
	}
	return false
}

// call translates a function or method call to template call syntax. A named
// function is a template function (`Upper(...)` -> `Upper .Name`); a selector
// call keeps the receiver (`User.Greeting(...)` -> `.User.Greeting "Hello"`).
func (p *expressionParse) call(v *ast.CallExpr) (string, error) {
	if v.Ellipsis.IsValid() {
		return "", fmt.Errorf("variadic call spreads (...) are not supported")
	}

	var fn string
	switch f := v.Fun.(type) {
	case *ast.Ident:
		if orig, ok := p.vars[f.Name]; ok {
			fn = orig
		} else {
			fn = f.Name
		}
	case *ast.SelectorExpr:
		x, err := p.node(f.X)
		if err != nil {
			return "", err
		}
		fn = x + "." + f.Sel.Name
	default:
		// Translate the target first so a closure or other unsupported
		// callable reports its own, more precise diagnostic.
		if _, err := p.node(v.Fun); err != nil {
			return "", err
		}
		return "", fmt.Errorf("only named functions and methods can be called")
	}

	var b strings.Builder
	b.WriteByte('(')
	b.WriteString(fn)
	for _, arg := range v.Args {
		s, err := p.node(arg)
		if err != nil {
			return "", err
		}
		b.WriteByte(' ')
		b.WriteString(s)
	}
	b.WriteByte(')')
	return b.String(), nil
}

// slice translates Go slice syntax to the slice helper:
//
//	a[:]   -> (slice a)
//	a[1:]  -> (slice a 1)
//	a[:2]  -> (slice a 0 2)
//	a[1:2] -> (slice a 1 2)
func (p *expressionParse) slice(v *ast.SliceExpr) (string, error) {
	if v.Slice3 {
		return "", fmt.Errorf("three-index slicing is not supported")
	}
	x, err := p.node(v.X)
	if err != nil {
		return "", err
	}
	parts := []string{"slice", x}
	switch {
	case v.Low == nil && v.High == nil:
		// slice x
	case v.Low == nil:
		high, err := p.node(v.High)
		if err != nil {
			return "", err
		}
		parts = append(parts, "0", high)
	case v.High == nil:
		low, err := p.node(v.Low)
		if err != nil {
			return "", err
		}
		parts = append(parts, low)
	default:
		low, err := p.node(v.Low)
		if err != nil {
			return "", err
		}
		high, err := p.node(v.High)
		if err != nil {
			return "", err
		}
		parts = append(parts, low, high)
	}
	return "(" + strings.Join(parts, " ") + ")", nil
}

// normalizeQuotes rewrites single-quoted Pug string literals to Go double
// quoted string literals. Pug attributes use single quotes for string values;
// Go reads a single-quoted literal as a rune, which this expression language
// does not support. Only the delimiter backslash is decoded, matching attribute
// literal semantics, so other backslashes survive for the value itself.
func normalizeQuotes(src string) (string, error) {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		switch src[i] {
		case '"':
			j := skipQuoted(src, i, '"')
			b.WriteString(src[i:j])
			i = j
		case '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 {
				return "", fmt.Errorf("unterminated raw string literal")
			}
			j += i + 2
			b.WriteString(src[i:j])
			i = j
		case '\'':
			s, n, err := scanSingleQuoted(src[i:])
			if err != nil {
				return "", err
			}
			b.WriteString(strconv.Quote(s))
			i += n
		default:
			b.WriteByte(src[i])
			i++
		}
	}
	return b.String(), nil
}

// scanSingleQuoted reads a single-quoted Pug string starting at src[0] and
// returns its decoded content and consumed length.
func scanSingleQuoted(src string) (string, int, error) {
	var b strings.Builder
	for i := 1; i < len(src); i++ {
		switch c := src[i]; {
		case c == '\\' && i+1 < len(src):
			if src[i+1] == '\'' {
				b.WriteByte('\'')
			} else {
				b.WriteByte('\\')
				b.WriteByte(src[i+1])
			}
			i++
		case c == '\'':
			return b.String(), i + 1, nil
		case c == '\n':
			return "", 0, fmt.Errorf("unterminated single-quoted string literal")
		default:
			b.WriteByte(c)
		}
	}
	return "", 0, fmt.Errorf("unterminated single-quoted string literal")
}

// splitTernary splits a top-level `cond ? yes : no` expression. Parenthesised
// and bracketed subexpressions, brackets and string literals are skipped, and
// nested ternaries are matched so `a ? b ? c : d : e` splits at the right
// colon.
func splitTernary(src string) (cond, yes, no string, ok bool) {
	var (
		depth  int
		qmark  = -1
		nested int
	)
	for i := 0; i < len(src); i++ {
		switch c := src[i]; c {
		case '"', '\'':
			i = skipQuoted(src, i, c) - 1
		case '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 {
				return "", "", "", false
			}
			i += j + 1
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '?':
			if depth == 0 {
				if qmark < 0 {
					qmark = i
				} else {
					nested++
				}
			}
		case ':':
			if depth == 0 && qmark >= 0 {
				if nested > 0 {
					nested--
					continue
				}
				return src[:qmark], src[qmark+1 : i], src[i+1:], true
			}
		}
	}
	return "", "", "", false
}

// StaticSpreadNonMapKind reports a human-readable kind when a
// `&attributes(expr)` source is statically known not to be a map, so the
// compiler can reject it with a source-located diagnostic instead of waiting
// for template execution. It only classifies simple literal and scalar-result
// expressions; anything else is allowed through for the runtime map check or
// for the normal expression diagnostic.
func StaticSpreadNonMapKind(src string) string {
	inner := strings.TrimSpace(src)
	for {
		stripped, ok := stripOuterParens(inner)
		if !ok {
			break
		}
		inner = stripped
	}
	normalized, err := normalizeQuotes(inner)
	if err != nil {
		return ""
	}
	node, err := parser.ParseExpr(normalized)
	if err != nil {
		// A syntax or expression error is reported by the translator with its
		// own more precise diagnostic.
		return ""
	}
	return nonMapExprKind(node)
}

func nonMapExprKind(n ast.Expr) string {
	switch v := n.(type) {
	case *ast.ParenExpr:
		return nonMapExprKind(v.X)
	case *ast.BasicLit:
		switch v.Kind {
		case token.STRING:
			return "string literal"
		case token.INT, token.FLOAT:
			return "number literal"
		}
	case *ast.Ident:
		switch v.Name {
		case "true", "false":
			return "bool literal"
		case "nil":
			return "nil"
		}
	case *ast.UnaryExpr:
		switch v.Op {
		case token.NOT:
			return "bool expression"
		case token.SUB, token.ADD:
			if nonMapExprKind(v.X) == "number literal" {
				return "number literal"
			}
		}
	case *ast.BinaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
			return "number or string expression"
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return "bool expression"
		}
	}
	return ""
}

// stripOuterParens returns the content of src when src is one balanced
// parenthesised group, so `(a ? b : c)` can be recognised as a ternary before
// go/parser sees the `?`.
func stripOuterParens(src string) (string, bool) {
	src = strings.TrimSpace(src)
	if len(src) < 2 || src[0] != '(' || src[len(src)-1] != ')' {
		return "", false
	}
	depth := 0
	for i := 0; i < len(src); i++ {
		switch c := src[i]; c {
		case '"', '\'':
			i = skipQuoted(src, i, c) - 1
		case '`':
			j := strings.IndexByte(src[i+1:], '`')
			if j < 0 {
				return "", false
			}
			i += j + 1
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(src)-1 {
				return "", false
			}
		}
	}
	if depth != 0 {
		return "", false
	}
	return strings.TrimSpace(src[1 : len(src)-1]), true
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
