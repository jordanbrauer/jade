package jade

import "fmt"

// Dialect selects the expression language a template uses.
//
// DialectA is the default and the only dialect the package-level Parse and
// Preprocess entry points use: expressions are Go template actions written in
// Pug source (`.Field`, `$var`, `printf "%s" .Name`).
//
// DialectB is the optional Amber-style Go-expression subset described in
// decision-16 and PLAN.md §4.3. Bare identifiers resolve to the data root,
// operators translate to template helper functions, and bracket access
// translates to index/slice. A template is never inferred into dialect B: the
// caller selects it explicitly, and dialect A output is unchanged when B is
// off.
//
// Dialect B source needs RuntimeFuncMap merged into the html/template FuncMap
// before parsing.
type Dialect int

const (
	// DialectA is Go template expressions in Pug source. It is the default.
	DialectA Dialect = iota
	// DialectB is the Go-expression subset translated to template funcs.
	DialectB
)

// String returns the dialect name used in docs, diagnostics and errors.
func (d Dialect) String() string {
	switch d {
	case DialectA:
		return "A (Go template actions)"
	case DialectB:
		return "B (Go-expression subset)"
	default:
		return fmt.Sprintf("unknown dialect %d", int(d))
	}
}

// valid reports whether d is a dialect this compiler implements.
func (d Dialect) valid() bool {
	return d == DialectA || d == DialectB
}
