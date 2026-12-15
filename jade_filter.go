package jade

import (
	"html/template"

	"github.com/jordanbrauer/jade/internal/compile"
)

// FilterInput is the compile-time input to a server-side Pug filter. A filter
// runs on the server while the template is compiled, never as JavaScript in a
// browser or template runtime.
type FilterInput struct {
	// Body is the dedented filter body: the inline text after the filter name,
	// or the indented block below it with its common indentation removed.
	Body string
	// Args is the raw text between the optional parentheses after the filter
	// name (`:name(args)`), without the parentheses. It is empty when omitted.
	Args string
	// Subfilter is the name after a second colon (`:name:sub(...)`), empty when
	// no subfilter was written.
	Subfilter string
}

// Filter renders one Pug filter block to trusted HTML at compile time. The
// returned HTML is inserted into the emitted html/template source through
// safeHTML, so it renders as markup while the caller's app data and template
// syntax stay out of it. Returning an error fails compilation with a
// source-located *Error at the filter statement.
//
// Filters are registered per Compiler with WithFilter or WithFilters; the
// registry is initialized with the built-in :markdown filter and has no
// mutable global state. `:go` remains reserved and rejected by decision-7,
// even if a filter is registered under that name.
type Filter func(FilterInput) (template.HTML, error)

// WithFilter registers or replaces one server-side filter on a Compiler. The
// filter name is the Pug name without the leading colon. An empty name or nil
// filter is ignored. A filter registered here is visible to templates compiled
// by that Compiler, including its includes and extends, and does not affect
// another Compiler or the package-level Parse/Preprocess entry points.
func WithFilter(name string, filter Filter) Option {
	return func(c *Compiler) {
		if name == "" || filter == nil {
			return
		}
		if c.filters == nil {
			c.filters = compile.DefaultFilters()
		}
		c.filters[name] = adaptFilter(filter)
	}
}

// WithFilters registers or replaces a set of server-side filters on a
// Compiler. The map is copied into the compiler's registry, so mutating it
// afterwards has no effect. Empty names and nil filters are ignored.
func WithFilters(filters map[string]Filter) Option {
	return func(c *Compiler) {
		if len(filters) == 0 {
			return
		}
		if c.filters == nil {
			c.filters = compile.DefaultFilters()
		}
		for name, filter := range filters {
			if name == "" || filter == nil {
				continue
			}
			c.filters[name] = adaptFilter(filter)
		}
	}
}

// adaptFilter adapts a public Filter to the internal compile filter boundary.
func adaptFilter(f Filter) compile.Filter {
	return func(in compile.FilterInput) (template.HTML, error) {
		return f(FilterInput{Body: in.Body, Args: in.Args, Subfilter: in.Subfilter})
	}
}
