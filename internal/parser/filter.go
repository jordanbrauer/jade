package parser

import (
	"fmt"
	"strings"
)

// invokeFilter runs a filter and turns a panic into an error, so a faulty
// custom filter still produces a source-located compiler diagnostic instead of
// crashing the compiler.
func invokeFilter(filter Filter, in FilterInput) (html string, err error) {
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
