package compile

import (
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/bind"
	"github.com/jordanbrauer/jade/internal/emit"
	"github.com/jordanbrauer/jade/internal/loader"
	"github.com/jordanbrauer/jade/internal/parser"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// tree is the per-compilation state after loading: the composed syntax tree,
// shared block table, explicit emit configuration and lowering/binding flags.
// The grammar itself lives in internal/parser and filesystem/include
// resolution in internal/loader.
type tree struct {
	Name   string    // name of the template represented by the tree.
	Root   *ast.List // top-level root of the tree.
	text   string    // text parsed to create the template (or its parent)
	source *ast.Source

	block      map[string]*ast.List
	blockOrder *[]*ast.List
	lowered    bool // lowering pass applied; see lower()
	bound      bool // binding pass applied; see bind()

	emitCfg emit.Config // explicit format/output-mode configuration for this compile
}

// newTree allocates a new compile tree with the given name and emit config.
// Loading populates it through the internal loader/parser pipeline.
func newTree(name string, cfg emit.Config) *tree {
	return &tree{
		Name:       name,
		block:      map[string]*ast.List{},
		blockOrder: &[]*ast.List{},
		emitCfg:    cfg,
	}
}

// load runs the internal loader/parser pipeline for source into t, replacing
// any previous parse result and diagnostics state.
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

// convertParserError adapts an internal parser/loader diagnostic to the
// internal compile diagnostic, preserving the name, source position, message
// and unwrap cause. The public facade converts it to *jade.Error.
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
// converts its diagnostics to the internal compile Error contract. Loading
// resets the guard so a reused tree binds its new parse again.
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

// emit runs lowering, binding and post-bind finalization, then writes the tree's
// html/template source through internal/emit with explicit configuration.
// Failures are source-located diagnostics: emission never panics out of the
// package and never writes compiler error text into the template.
func (t *tree) emit(b io.Writer) (err error) {
	defer t.recover(&err)
	t.lower()
	if err := t.bind(); err != nil {
		return err
	}
	t.finalize()
	out, err := emit.Emit(t.Root, t.emitCfg)
	if err != nil {
		if ee, ok := err.(*emit.Error); ok {
			return t.diagnosticAt(ee.Source, ee.Pos, "%s", ee.Msg)
		}
		return t.diagnostic(0, "%v", err)
	}
	_, err = io.WriteString(b, out)
	return err
}
