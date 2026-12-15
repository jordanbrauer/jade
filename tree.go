package jade

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/bind"
	"github.com/jordanbrauer/jade/internal/loader"
	"github.com/jordanbrauer/jade/internal/parser"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// tree is the root compiler's per-compilation state after loading: the
// composed syntax tree, shared block table, and lowering/binding flags. The
// grammar itself lives in internal/parser and filesystem/include resolution in
// internal/loader.
type tree struct {
	Name   string    // name of the template represented by the tree.
	Root   *ast.List // top-level root of the tree.
	text   string    // text parsed to create the template (or its parent)
	source *ast.Source

	block      map[string]*ast.List
	blockOrder *[]*ast.List
	lowered    bool // lowering pass applied; see lower()
	bound      bool // binding pass applied; see bind()

	mode OutputMode // HTML or XML output escaping/doctype conventions
}

// newTree allocates a new compile tree with the given name. Loading populates
// it through the internal loader/parser pipeline.
func newTree(name string) *tree {
	return &tree{
		Name:       name,
		block:      map[string]*ast.List{},
		blockOrder: &[]*ast.List{},
	}
}

// load runs the internal loader/parser pipeline for source into t, replacing
// any previous parse result and diagnostics state. It is the root bridge used
// by the public compile entry points and the parse-reuse test.
func (t *tree) load(l *loader.Loader, text []byte) error {
	t.lowered = false
	t.bound = false
	res, err := l.Load(t.Name, text)
	if err != nil {
		t.Root = nil
		return convertParserError(err)
	}
	t.Name = res.Source.Name
	t.Root = res.Root
	t.text = res.Source.Text
	t.source = res.Source
	t.block = res.Blocks
	t.blockOrder = res.BlockOrder
	return nil
}

// convertParserError adapts an internal parser/loader diagnostic to the public
// *jade.Error contract, preserving the name, source position, message and
// unwrap cause.
func convertParserError(err error) error {
	if err == nil {
		return nil
	}
	var pe *parser.Error
	if errors.As(err, &pe) {
		return &Error{Name: pe.Name, Line: pe.Line, Col: pe.Col, Msg: pe.Msg, Err: pe.Err}
	}
	return err
}

// bind applies the internal lexical binding pass once per loaded tree and
// converts its diagnostics to the public *Error contract. Loading resets the
// guard so a reused tree binds its new parse again.
func (t *tree) bind() error {
	if t.bound {
		return nil
	}
	t.bound = true
	err := bind.Bind(t.Root, t.block)
	if err == nil {
		return nil
	}
	var be *bind.Error
	if errors.As(err, &be) {
		return t.diagnosticAt(be.Source, be.Pos, "%s", be.Msg)
	}
	return t.diagnostic(0, "%v", err)
}

// abort terminates processing with err. emit's recover turns it into the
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

// recover is the handler that turns panics into returns from emit. Every
// panic, including a runtime error, becomes a source-located diagnostic: the
// compiler never panics on caller input.
func (t *tree) recover(errp *error) {
	e := recover()
	if e == nil {
		return
	}
	name := ""
	if t != nil {
		name = t.Name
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
