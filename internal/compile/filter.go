package compile

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"strings"

	"github.com/jordanbrauer/jade/internal/parser"
	"github.com/yuin/goldmark"
)

// FilterInput is the compile-time input to a server-side Pug filter. The
// public package adapts its FilterInput to this internal type at the facade
// boundary.
type FilterInput struct {
	Body      string
	Args      string
	Subfilter string
}

// Filter renders one Pug filter block to trusted HTML at compile time.
type Filter func(FilterInput) (template.HTML, error)

// DefaultFilters returns a fresh per-compiler registry holding the built-in
// server-side filters. Returning a new map on every call keeps the registry
// free of mutable global state: one compiler cannot change another's filters.
func DefaultFilters() map[string]Filter {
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

// filterLookup adapts the compiler's filter registry to the narrow parser
// filter-lookup boundary, where filters execute at compile time.
func filterLookup(filters map[string]Filter) parser.FilterLookup {
	if filters == nil {
		filters = DefaultFilters()
	}
	return func(name string) (parser.Filter, bool) {
		f, ok := filters[name]
		if !ok || f == nil {
			return nil, false
		}
		return func(in parser.FilterInput) (string, error) {
			html, err := f(FilterInput{Body: in.Body, Args: in.Args, Subfilter: in.Subfilter})
			return string(html), err
		}, true
	}
}
