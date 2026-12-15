package jade

import (
	"fmt"
	"html/template"
	"reflect"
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
	if h, ok := v.(template.HTML); ok {
		return h
	}
	if v == nil {
		return ""
	}
	return template.HTML(fmt.Sprint(v))
}

// RuntimeFuncMap returns the compiler helpers emitted source relies on:
//
//	safeHTML                 trusted output for !{} and != (decision-14)
//	add, sub, mul, div, mod  arithmetic with Go semantics
//	neg, pos                 unary minus and unary plus
//	ternary                  cond ? yes : no
//	list                     template-data slice for rest mixin parameters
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
	return template.FuncMap{
		"safeHTML": SafeHTML,
		"add":      arithAdd,
		"sub":      arithSub,
		"mul":      arithMul,
		"div":      arithDiv,
		"mod":      arithMod,
		"neg":      negValue,
		"pos":      posValue,
		"ternary":  ternaryValue,
		"list":     listValues,
	}
}

// listValues builds the template-data slice bound to a rest mixin parameter. A
// call with no trailing arguments yields an empty non-nil slice, so `len rest`,
// `each` and `if rest` behave consistently.
func listValues(args ...any) []any {
	if len(args) == 0 {
		return []any{}
	}
	return args
}

func arithAdd(a, b any) (any, error) { return arithOp("+", a, b) }
func arithSub(a, b any) (any, error) { return arithOp("-", a, b) }
func arithMul(a, b any) (any, error) { return arithOp("*", a, b) }
func arithDiv(a, b any) (any, error) { return arithOp("/", a, b) }
func arithMod(a, b any) (any, error) { return arithOp("%", a, b) }

// ternaryValue implements the simple ternary. The condition must be a Go bool;
// a non-boolean value is a template execution error instead of JavaScript
// truthiness.
func ternaryValue(cond bool, yes, no any) any {
	if cond {
		return yes
	}
	return no
}

// arithOp applies op to two operands of the same Go type. Go's untyped
// constants become int or float64 in html/template, and data values keep
// their declared type, so same-type arithmetic is exactly Go arithmetic.
func arithOp(op string, a, b any) (any, error) {
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	if !av.IsValid() || !bv.IsValid() {
		return nil, fmt.Errorf("%s: nil operand", opName(op))
	}
	if av.Type() != bv.Type() {
		return nil, fmt.Errorf("%s: mismatched types %T and %T (Go does not coerce)", opName(op), a, b)
	}

	switch av.Kind() {
	case reflect.String:
		if op != "+" {
			return nil, fmt.Errorf("%s: operator %s is not defined for %T", opName(op), op, a)
		}
		out := reflect.New(av.Type()).Elem()
		out.SetString(av.String() + bv.String())
		return out.Interface(), nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		x, y := av.Int(), bv.Int()
		var z int64
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			if y == 0 {
				return nil, fmt.Errorf("div: integer divide by zero")
			}
			z = x / y
		case "%":
			if y == 0 {
				return nil, fmt.Errorf("mod: integer divide by zero")
			}
			z = x % y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return intValue(av.Type(), z), nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		x, y := av.Uint(), bv.Uint()
		var z uint64
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			if y == 0 {
				return nil, fmt.Errorf("div: integer divide by zero")
			}
			z = x / y
		case "%":
			if y == 0 {
				return nil, fmt.Errorf("mod: integer divide by zero")
			}
			z = x % y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return uintValue(av.Type(), z), nil

	case reflect.Float32:
		if op == "%" {
			return nil, fmt.Errorf("mod: operator %% is not defined for %T (Go has no float modulo)", a)
		}
		// Compute in float32 so rounding matches Go's float32 arithmetic.
		x, y := float32(av.Float()), float32(bv.Float())
		var z float32
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			z = x / y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return floatValue(av.Type(), float64(z)), nil

	case reflect.Float64:
		if op == "%" {
			return nil, fmt.Errorf("mod: operator %% is not defined for %T (Go has no float modulo)", a)
		}
		x, y := av.Float(), bv.Float()
		var z float64
		switch op {
		case "+":
			z = x + y
		case "-":
			z = x - y
		case "*":
			z = x * y
		case "/":
			z = x / y
		default:
			return nil, fmt.Errorf("%s: unsupported operator", opName(op))
		}
		return floatValue(av.Type(), z), nil

	default:
		return nil, fmt.Errorf("%s: %T is not a number", opName(op), a)
	}
}

// negValue applies Go unary minus. Unsigned values wrap, as they do in Go.
func negValue(a any) (any, error) {
	v := reflect.ValueOf(a)
	if !v.IsValid() {
		return nil, fmt.Errorf("neg: nil operand")
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return intValue(v.Type(), -v.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return uintValue(v.Type(), -v.Uint()), nil
	case reflect.Float32, reflect.Float64:
		return floatValue(v.Type(), -v.Float()), nil
	default:
		return nil, fmt.Errorf("neg: %T is not a number", a)
	}
}

// posValue applies Go unary plus: it accepts a number and returns it unchanged.
func posValue(a any) (any, error) {
	v := reflect.ValueOf(a)
	if !v.IsValid() {
		return nil, fmt.Errorf("pos: nil operand")
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return a, nil
	default:
		return nil, fmt.Errorf("pos: %T is not a number", a)
	}
}

func opName(op string) string {
	switch op {
	case "+":
		return "add"
	case "-":
		return "sub"
	case "*":
		return "mul"
	case "/":
		return "div"
	case "%":
		return "mod"
	}
	return op
}

func intValue(t reflect.Type, v int64) any {
	out := reflect.New(t).Elem()
	out.SetInt(v)
	return out.Interface()
}

func uintValue(t reflect.Type, v uint64) any {
	out := reflect.New(t).Elem()
	out.SetUint(v)
	return out.Interface()
}

func floatValue(t reflect.Type, v float64) any {
	out := reflect.New(t).Elem()
	out.SetFloat(v)
	return out.Interface()
}
