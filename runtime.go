package jade

import (
	"html/template"

	"github.com/jordanbrauer/jade/internal/runtime"
)

// SafeHTML marks v as trusted HTML for Pug's explicit unescaped-output forms:
// unescaped interpolation (!{expr}) and unescaped buffered code (!= expr).
// Any source that uses either form calls this helper, so merging
// RuntimeFuncMap is required for those templates.
//
// The marker is deliberately blunt: it converts whatever v is — a plain
// string, a template.HTML, or any value fmt.Sprint can format — into
// template.HTML, so the rendered value bypasses html/template's HTML text
// escaping. That is the documented escape hatch (decision-14), not a default:
// #{} and = keep html/template's contextual escaping.
//
// html/template still owns contextual escaping outside HTML text. In a
// script/style context it JS/CSS-escapes the value, and in an attribute value
// it applies its attribute-context escaper, so an unescaped marker cannot
// inject live markup there. For trusted JSON in a <script> block, keep the
// value's Go type (template.JS) and use #{} instead: html/template honours
// template.JS in a JS context, while this helper intentionally collapses the
// type to template.HTML.
func SafeHTML(v any) template.HTML {
	return runtime.SafeHTML(v)
}

// RuntimeFuncMap returns the compiler helpers emitted source relies on:
//
//	safeHTML                 trusted output for !{} and != (decision-14)
//	add, sub, mul, div, mod  arithmetic with Go semantics
//	neg, pos                 unary minus and unary plus
//	ternary                  cond ? yes : no
//	list                     template-data slice for rest mixin parameters
//	spreadAttrs              attribute spread for &attributes(...)
//	xmlText, xmlAttr         XML escaping for XML output mode
//
// safeHTML is needed by any template that uses an unescaped form. The
// arithmetic helpers are compiler helpers: the compiler also emits the
// html/template built-ins eq, ne, lt, le, gt, ge, and, or, not, index, slice
// and len, so those need no entry here. Comparisons and boolean logic
// therefore use Go template semantics (including Go template truthiness and
// short-circuiting), never JavaScript coercion.
//
// Merge this map into the html/template FuncMap before parsing emitted source:
//
//	tmpl := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(appFuncs)
//
// The map is fresh on every call, so a caller can add or override entries
// without changing another template set. Arithmetic helpers return an error
// for mixed or unsupported types: Go does not coerce int to int64 or int to
// float64, and neither does the compiler.
func RuntimeFuncMap() template.FuncMap {
	return runtime.FuncMap()
}
