package compile

import (
	"fmt"
	"strings"
)

// Error is an internal source-located compiler diagnostic. The public package
// converts it to *jade.Error at the facade boundary, preserving the name,
// source position, message and unwrap cause.
type Error struct {
	Name string // template name or resolved include path
	Line int    // 1-based Pug source line; 0 when unknown
	Col  int    // 1-based Pug source column; 0 when unknown
	Msg  string // human-readable message
	Err  error  // optional cause, e.g. the fs error for a missing include
}

// Error renders the diagnostic as "name:line:column: message" (column and line
// are omitted when unknown).
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.Name)
	if e.Name == "" {
		b.WriteString("template")
	}
	if e.Line > 0 {
		fmt.Fprintf(&b, ":%d", e.Line)
		if e.Col > 0 {
			fmt.Fprintf(&b, ":%d", e.Col)
		}
	}
	b.WriteString(": ")
	b.WriteString(e.Msg)
	return b.String()
}

// Unwrap exposes the underlying cause, if any.
func (e *Error) Unwrap() error { return e.Err }
