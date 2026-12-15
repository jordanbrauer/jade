// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package jade

import (
	"fmt"
	"io/fs"
	"unicode/utf8"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/lexer"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// Tree is the representation of a single parsed template.
type tree struct {
	Name   string    // name of the template represented by the tree.
	Root   *ast.List // top-level root of the tree.
	text   string    // text parsed to create the template (or its parent)
	source *ast.Source

	// Parsing only; cleared after parse.
	lex       *lexer.Lexer
	token     [3]syntax.Token // three-token lookahead for parser.
	peekCount int

	mixin      map[string]*ast.Mixin
	block      map[string]*ast.List
	blockOrder *[]*ast.List
	lowered    bool // lowering pass applied; see lower()
	bound      bool // binding pass applied; see bind()

	// mixinDepth counts the mixin definitions currently being parsed. A bare
	// `block` is Pug's mixin block placeholder only inside that context; at
	// template level it is a named template-inheritance block and needs a name.
	mixinDepth int

	fsys    fs.FS             // filesystem includes and extends resolve through; nil means the OS
	filters map[string]Filter // server-side filter registry, shared with included/extends trees
	path    string            // resolved filesystem path of this template, used for include resolution
	mode    OutputMode        // HTML or XML output escaping/doctype conventions

	stack []string // resolved paths of the templates being parsed, root first
}

// Copy returns a copy of the Tree. Any parsing state is discarded.
func (t *tree) Copy() *tree {
	if t == nil {
		return nil
	}
	return &tree{
		Name:   t.Name,
		Root:   t.Root.CopyList(),
		text:   t.text,
		source: t.source,
		mode:   t.mode,
	}
}

// next returns the next token.
func (t *tree) next() syntax.Token {
	if t.peekCount > 0 {
		t.peekCount--
	} else {
		t.token[0] = t.lex.NextItem()
	}
	return t.token[t.peekCount]
}

// backup backs the input stream up one token.
func (t *tree) backup() {
	t.peekCount++
}

// backup2 backs the input stream up two tokens.
// The zeroth token is already there.
func (t *tree) backup2(t1 syntax.Token) {
	t.token[1] = t1
	t.peekCount = 2
}

// backup3 backs the input stream up three tokens
// The zeroth token is already there.
func (t *tree) backup3(t2, t1 syntax.Token) { // Reverse order: we're pushing back.
	t.token[1] = t1
	t.token[2] = t2
	t.peekCount = 3
}

// peek returns but does not consume the next token.
func (t *tree) peek() syntax.Token {
	if t.peekCount > 0 {
		return t.token[t.peekCount-1]
	}
	t.peekCount = 1
	t.token[0] = t.lex.NextItem()
	return t.token[0]
}

// nextNonSpace returns the next non-space token.
func (t *tree) nextNonSpace() (token syntax.Token) {
	for {
		token = t.next()
		if token.Typ != syntax.TokenIdent && token.Typ != syntax.TokenEndL && token.Typ != syntax.TokenEmptyLine {
			break
		}
	}
	// fmt.Println("\t\tnextNonSpace", token.Val)
	return token
}

// peekNonSpace returns but does not consume the next non-space token.
func (t *tree) peekNonSpace() (token syntax.Token) {
	for {
		token = t.next()
		if token.Typ != syntax.TokenIdent && token.Typ != syntax.TokenEndL && token.Typ != syntax.TokenEmptyLine {
			break
		}
	}
	t.backup()
	return token
}

// errorfAt formats the error at the supplied token's source position and
// terminates processing. Callers that already hold the offending token use it
// so a diagnostic does not drift to the next lookahead token.
func (t *tree) errorfAt(tok syntax.Token, format string, args ...interface{}) {
	t.abort(t.diagnostic(tok.Pos, format, args...))
}

// errorfAtCause is errorfAt with an underlying cause attached, so callers can
// use errors.Is on the returned diagnostic (for example fs.ErrNotExist).
func (t *tree) errorfAtCause(tok syntax.Token, cause error, format string, args ...interface{}) {
	diag := t.diagnostic(tok.Pos, format, args...)
	diag.Err = cause
	t.abort(diag)
}

// abort terminates processing with err. Parse's recover turns it into the
// returned error; abort never escapes the package.
func (t *tree) abort(err error) {
	t.Root = nil
	panic(err)
}

// failAt reports a lowering, binding or emission-time diagnostic at a node's
// source provenance and byte offset.
func (t *tree) failAt(src *ast.Source, p syntax.Pos, format string, args ...interface{}) {
	t.abort(t.diagnosticAt(src, p, format, args...))
}

// diagnostic builds a source-located error for the byte offset p in this
// tree's source.
func (t *tree) diagnostic(p syntax.Pos, format string, args ...interface{}) *Error {
	line, col := t.lineCol(p)
	return &Error{Name: t.Name, Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}

// diagnosticAt builds a source-located error using the source that owns a node,
// so diagnostics in included or extended files name that file and position.
func (t *tree) diagnosticAt(src *ast.Source, p syntax.Pos, format string, args ...interface{}) *Error {
	if src == nil {
		return t.diagnostic(p, format, args...)
	}
	line, col := src.LineCol(p)
	return &Error{Name: src.Name, Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}

// lineCol maps a byte offset in the Pug source to a 1-based line and column.
// Offsets outside the source are clamped instead of panicking.
func (t *tree) lineCol(p syntax.Pos) (line, col int) {
	src := t.text
	off := int(p)
	if off < 0 {
		off = 0
	}
	if off > len(src) {
		off = len(src)
	}
	line = 1
	start := 0
	for i := 0; i < off; i++ {
		if src[i] == '\n' {
			line++
			start = i + 1
		}
	}
	return line, utf8.RuneCountInString(src[start:off]) + 1
}

//
//
//

// recover is the handler that turns panics into returns from the top level of
// Parse and emit. Every panic, including a runtime error, becomes a
// source-located diagnostic: the compiler never panics on caller input.
func (t *tree) recover(errp *error) {
	e := recover()
	if e == nil {
		return
	}
	name := ""
	if t != nil {
		name = t.Name
		if t.lex != nil {
			t.lex.Drain()
			t.lex = nil
		}
	}
	switch v := e.(type) {
	case *Error:
		*errp = v
	case error:
		*errp = &Error{Name: name, Msg: "internal compiler error: " + v.Error(), Err: v}
	default:
		*errp = &Error{Name: name, Msg: fmt.Sprintf("internal compiler error: %v", v)}
	}
}

func (t *tree) Parse(text []byte) (tree *tree, err error) {
	defer t.recover(&err)
	t.lowered = false
	t.bound = false
	t.lex = lexer.New(t.Name, text, TabSize)
	t.text = string(text)
	t.source = &ast.Source{Name: t.Name, Text: t.text}
	if t.path == "" {
		t.path = pathKey(t.Name)
	}
	if len(t.stack) == 0 {
		t.stack = []string{t.path}
	}
	t.topParse()
	t.lex = nil
	return t, nil
}

// newTree allocates a new parse tree with the given name. The compiler
// constructor New is the public entry point; a tree is an internal parse
// representation.
func newTree(name string) *tree {
	return &tree{
		Name:       name,
		mixin:      map[string]*ast.Mixin{},
		block:      map[string]*ast.List{},
		blockOrder: &[]*ast.List{},
		filters:    defaultFilterRegistry(),
	}
}
