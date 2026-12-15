package jade

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"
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
			c.filters = defaultFilterRegistry()
		}
		c.filters[name] = filter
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
			c.filters = defaultFilterRegistry()
		}
		for name, filter := range filters {
			if name == "" || filter == nil {
				continue
			}
			c.filters[name] = filter
		}
	}
}

// defaultFilterRegistry returns a fresh per-compiler registry holding the
// built-in server-side filters. Returning a new map on every call keeps the
// registry free of mutable global state: one compiler cannot change another's
// filters.
func defaultFilterRegistry() map[string]Filter {
	return map[string]Filter{
		"markdown": markdownFilter,
	}
}

// markdownFilter renders a :markdown block with goldmark's default CommonMark
// parser and HTML renderer. Goldmark runs in its safe mode, so raw HTML in the
// Markdown source is omitted rather than passed through as executable markup.
// There are no arguments or subfilters for :markdown.
func markdownFilter(in FilterInput) (template.HTML, error) {
	if in.Subfilter != "" {
		return "", errors.New("does not accept a subfilter")
	}
	if strings.TrimSpace(in.Args) != "" {
		return "", errors.New("does not accept arguments")
	}
	var out bytes.Buffer
	if err := goldmark.New().Convert([]byte(in.Body), &out); err != nil {
		return "", fmt.Errorf("render Markdown: %w", err)
	}
	return template.HTML(out.String()), nil
}

// invokeFilter runs a filter and turns a panic into an error, so a faulty
// custom filter still produces a source-located compiler diagnostic instead of
// crashing the compiler.
func invokeFilter(filter Filter, in FilterInput) (html template.HTML, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("filter panicked: %v", r)
		}
	}()
	return filter(in)
}

// dedentFilterBody normalizes a raw filter text token. A block body starts
// with a newline; its common leading indentation is removed while relative
// indentation (nested Markdown lists, code blocks) is preserved. An inline body
// starts on the filter line itself; only the separating leading whitespace is
// removed. Internal blank lines and trailing spaces are preserved because they
// are meaningful to Markdown (for example, a hard line break).
func dedentFilterBody(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	if !strings.HasPrefix(raw, "\n") {
		return strings.TrimLeft(raw, " \t")
	}
	raw = strings.TrimPrefix(raw, "\n")
	lines := strings.Split(raw, "\n")

	common := ""
	haveCommon := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := leadingFilterIndent(line)
		if !haveCommon {
			common = indent
			haveCommon = true
			continue
		}
		common = commonPrefix(common, indent)
	}
	if common == "" {
		return strings.Join(lines, "\n")
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = ""
			continue
		}
		if strings.HasPrefix(line, common) {
			lines[i] = strings.TrimPrefix(line, common)
		}
	}
	return strings.Join(lines, "\n")
}

func leadingFilterIndent(line string) string {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	return line[:i]
}

func commonPrefix(a, b string) string {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]
}
