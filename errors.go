package jade

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jordanbrauer/jade/internal/compile"
)

// Error is a source-located compiler diagnostic.
//
// A diagnostic always names the template: the name passed to Parse, or the
// resolved path of an included or extended file. Line and column are 1-based
// and refer to the Pug source, not to the emitted html/template text. Column is
// zero when the offending position is not known precisely.
//
// Callers can use errors.As to inspect a diagnostic:
//
//	var diag *jade.Error
//	if errors.As(err, &diag) {
//		log.Printf("%s:%d:%d: %s", diag.Name, diag.Line, diag.Col, diag.Msg)
//	}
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

// convertError adapts an internal compile diagnostic to the public *Error
// contract, preserving name, source position, message and unwrap cause. Other
// errors (for example legacy file reads) are returned unchanged.
func convertError(err error) error {
	if err == nil {
		return nil
	}
	var ce *compile.Error
	if errors.As(err, &ce) {
		return &Error{Name: ce.Name, Line: ce.Line, Col: ce.Col, Msg: ce.Msg, Err: ce.Err}
	}
	return err
}
