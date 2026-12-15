// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jordanbrauer/jade/internal/syntax"
)

const (
	eof        = -1
	spaceChars = " \t\r\n" // These are the space characters defined by Go itself.
)

// stateFn represents the state of the scanner as a function that returns the next state.
type stateFn func(*Lexer) stateFn

// Lexer holds the state of the scanner.
type Lexer struct {
	name  string            // the name of the input; used only for error reports
	input string            // the string being scanned
	pos   syntax.Pos        // current position in the input
	start syntax.Pos        // start position of this token
	width syntax.Pos        // width of last rune read from input
	items chan syntax.Token // channel of scanned tokens
	line  int               // 1+number of newlines seen

	depth         int  // current tag depth
	interpolation int  // interpolation depth
	longtext      bool // long text flag

	indentStack []int // enclosing source indentation widths in spaces, innermost last
	tabSize     int   // width in spaces of one tab for indentation
}

// next returns the next rune in the input.
func (l *Lexer) next() rune {
	if int(l.pos) >= len(l.input) {
		l.width = 0
		return eof
	}
	r, w := utf8.DecodeRuneInString(l.input[l.pos:])
	l.width = syntax.Pos(w)
	l.pos += l.width
	if r == '\n' {
		l.line++
	}
	return r
}

// peek returns but does not consume the next rune in the input.
func (l *Lexer) peek() rune {
	// backup must undo the rune that next returned, so restore the previous
	// width. Without this, a backup after peek steps over the peeked rune's
	// width and can move pos before start.
	width := l.width
	r := l.next()
	l.backup()
	l.width = width
	return r
}

// backup steps back one rune. Can only be called once per call of next.
func (l *Lexer) backup() {
	l.pos -= l.width
	// Correct newline count.
	if l.width == 1 && l.input[l.pos] == '\n' {
		l.line--
	}
}

// emit passes a token back to the client.
func (l *Lexer) emit(t syntax.TokenType) {
	l.items <- syntax.Token{Typ: t, Pos: l.start, Val: l.input[l.start:l.pos], Line: l.line, Depth: l.depth}
	// Some tokens contain text internally. If so, count their newlines.
	switch t {
	case syntax.TokenText:
		l.line += strings.Count(l.input[l.start:l.pos], "\n")
	}
	l.start = l.pos
}

// ignore skips over the pending input before this point.
func (l *Lexer) ignore() {
	l.line += strings.Count(l.input[l.start:l.pos], "\n")
	l.start = l.pos
}

// accept consumes the next rune if it's from the valid set.
func (l *Lexer) accept(valid string) bool {
	if strings.ContainsRune(valid, l.next()) {
		return true
	}
	l.backup()
	return false
}

// acceptRun consumes a run of runes from the valid set.
func (l *Lexer) acceptRun(valid string) {
	for strings.ContainsRune(valid, l.next()) {
	}
	l.backup()
}

// errorf returns an error token and terminates the scan by passing
// back a nil pointer that will be the next state, terminating l.NextItem.
func (l *Lexer) errorf(format string, args ...interface{}) stateFn {
	l.items <- syntax.Token{Typ: syntax.TokenError, Pos: l.start, Val: fmt.Sprintf(format, args...), Line: l.line, Depth: l.depth}
	return nil
}

// NextItem returns the next token from the input.
// Called by the parser, not in the lexing goroutine.
func (l *Lexer) NextItem() syntax.Token {
	return <-l.items
}

// Drain drains the output so the lexing goroutine will exit.
// Called by the parser, not in the lexing goroutine.
func (l *Lexer) Drain() {
	for range l.items {
	}
}

// New creates a new scanner for the input string. tabSize is the indentation
// width in spaces of one tab character and is supplied by the caller rather
// than read from a package global.
func New(name string, input []byte, tabSize int) *Lexer {
	l := &Lexer{
		name:        name,
		input:       string(input),
		items:       make(chan syntax.Token),
		line:        1,
		indentStack: []int{0},
		tabSize:     tabSize,
	}
	go l.run()
	return l
}

func (l *Lexer) run() {
	// A panic in the scanning goroutine cannot be recovered by the parser, so
	// it is turned into an error token (which the parser reports with its
	// source position) instead of crashing the process.
	defer func() {
		if e := recover(); e != nil {
			l.items <- syntax.Token{Typ: syntax.TokenError, Pos: l.start, Val: fmt.Sprintf("internal compiler error: lexer panic: %v", e), Line: l.line, Depth: l.depth}
		}
		close(l.items)
	}()
	for state := lexIndents; state != nil; {
		state = state(l)
	}
}

// atTerminator reports whether the input is at valid termination character to
// appear after an identifier. Breaks .X.Y into two pieces. Also catches cases
// like "$x+2" not being acceptable without a space, in case we decide one
// day to implement arithmetic.
func (l *Lexer) atTerminator() bool {
	r := l.peek()
	if isSpace(r) || isEndOfLine(r) {
		return true
	}
	switch r {
	case eof, '.', ',', '|', ':', ')', '(':
		return true
	}

	return false
}

func (l *Lexer) scanNumber() bool {
	// Optional leading sign.
	l.accept("+-")
	// Is it hex?
	digits := "0123456789"
	if l.accept("0") && l.accept("xX") {
		digits = "0123456789abcdefABCDEF"
	}
	l.acceptRun(digits)
	if l.accept(".") {
		l.acceptRun(digits)
	}
	if l.accept("eE") {
		l.accept("+-")
		l.acceptRun("0123456789")
	}
	// Is it imaginary?
	l.accept("i")
	// Next thing mustn't be alphanumeric.
	if isAlphaNumeric(l.peek()) {
		l.next()
		return false
	}
	return true
}

// isSpace reports whether r is a space character.
func isSpace(r rune) bool {
	return r == ' ' || r == '\t'
}

// isEndOfLine reports whether r is an end-of-line character.
func isEndOfLine(r rune) bool {
	return r == '\r' || r == '\n'
}

// isAlphaNumeric reports whether r is an alphabetic, digit, or underscore.
func isAlphaNumeric(r rune) bool {
	return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
