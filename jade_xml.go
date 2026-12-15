package jade

// OutputMode selects how the compiler emits values and doctypes. It is
// orthogonal to the single Go expression language: parsing, scope binding and
// expression translation are identical in both modes.
type OutputMode int

const (
	// OutputHTML is the default html/template escaping mode.
	OutputHTML OutputMode = iota
	// OutputXML emits XML-escaped text and attributes for XML documents. The
	// emitted source is still html/template, with XML values marked trusted so
	// html/template's HTML contextual escaper does not re-escape or HTML-filter
	// them.
	OutputXML
)

// WithOutputMode configures the compiler output mode. OutputHTML is the
// default. OutputXML makes `doctype xml` emit the XML declaration and escapes
// text and attribute values with XML rules (see docs/compiler-api.md). The
// expression language does not change.
func WithOutputMode(mode OutputMode) Option {
	return func(c *Compiler) {
		c.mode = mode
	}
}
