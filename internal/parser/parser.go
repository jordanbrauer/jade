// Package parser converts a Pug token stream into the internal syntax tree.
//
// Parsing is a pure token-to-AST stage: it never reads files or owns an fs.FS.
// Include and extends statements are resolved through the narrow Resolver
// boundary, so the filesystem loader owns path resolution, extension policy,
// raw includes, cycles and template composition.
package parser

import (
	"fmt"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/lexer"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// Error is a source-located parser or loader diagnostic. The root compiler
// converts it to the public *jade.Error at the package boundary.
type Error struct {
	Name string // template name or resolved include path
	Line int    // 1-based Pug source line; 0 when unknown
	Col  int    // 1-based Pug source column; 0 when unknown
	Msg  string // human-readable message
	Err  error  // optional cause, e.g. fs.ErrNotExist for a missing include
}

// Error renders the diagnostic as "name:line:column: message".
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

// Verb identifies the include or extends statement being resolved.
type Verb int

const (
	// IncludeVerb is Pug's `include` statement.
	IncludeVerb Verb = iota
	// ExtendsVerb is Pug's `extends` statement.
	ExtendsVerb
)

// String returns the Pug keyword for the verb.
func (v Verb) String() string {
	if v == ExtendsVerb {
		return "extends"
	}
	return "include"
}

// Request describes one include or extends statement handed to a Resolver.
type Request struct {
	Verb       Verb
	Path       string      // resolved path of the template containing the statement
	Target     string      // raw target text from the include/extends statement
	Source     *ast.Source // source containing the statement, for diagnostics
	Pos        syntax.Pos  // position of the statement token in Source
	MixinDepth int         // mixin nesting depth at the statement
}

// Resolver is the narrow boundary the parser uses for include and extends. It
// owns filesystem access, path normalization, extension policy, raw includes,
// cycle detection and template composition; the parser never reads files.
type Resolver interface {
	Resolve(req Request) (*ast.List, error)
}

// FilterInput is the compile-time input to a server-side Pug filter.
type FilterInput struct {
	Body      string
	Args      string
	Subfilter string
}

// Filter renders one Pug filter block to trusted HTML at compile time.
type Filter func(FilterInput) (string, error)

// FilterLookup resolves a registered server-side filter by name.
type FilterLookup func(name string) (Filter, bool)

// Options configures one parser run for one template source.
type Options struct {
	Name       string
	Path       string
	TabSize    int
	XML        bool
	Filters    FilterLookup
	Resolver   Resolver
	MixinDepth int
}

// Shared holds the parse tables shared across a template and its includes and
// extends. The loader creates one per compilation and passes it to every parser
// run so mixin declarations and block overrides compose across files.
type Shared struct {
	Mixins     map[string]*ast.Mixin
	Blocks     map[string]*ast.List
	BlockOrder *[]*ast.List
}

// NewShared allocates empty shared parse tables.
func NewShared() *Shared {
	return &Shared{
		Mixins:     map[string]*ast.Mixin{},
		Blocks:     map[string]*ast.List{},
		BlockOrder: &[]*ast.List{},
	}
}

// Result is the parsed representation of one template file.
type Result struct {
	Root   *ast.List
	Source *ast.Source
	Shared *Shared
}

type parser struct {
	name       string
	path       string
	opts       Options
	Root       *ast.List
	text       string
	source     *ast.Source
	lex        *lexer.Lexer
	token      [3]syntax.Token // three-token lookahead for parser.
	peekCount  int
	mixin      map[string]*ast.Mixin
	block      map[string]*ast.List
	blockOrder *[]*ast.List
	mixinDepth int
}

// Parse lexes and parses one template source into an AST. Include and extends
// statements are resolved through opts.Resolver when present. shared may be nil
// for a standalone parse; a loader passes one Shared across a template graph.
func Parse(source []byte, opts Options, shared *Shared) (res *Result, err error) {
	if shared == nil {
		shared = NewShared()
	}
	if shared.Mixins == nil {
		shared.Mixins = map[string]*ast.Mixin{}
	}
	if shared.Blocks == nil {
		shared.Blocks = map[string]*ast.List{}
	}
	if shared.BlockOrder == nil {
		shared.BlockOrder = &[]*ast.List{}
	}
	p := &parser{
		name:       opts.Name,
		path:       opts.Path,
		opts:       opts,
		mixin:      shared.Mixins,
		block:      shared.Blocks,
		blockOrder: shared.BlockOrder,
		mixinDepth: opts.MixinDepth,
	}
	defer p.recover(&err)
	if p.path == "" {
		p.path = p.name
	}
	p.lex = lexer.New(p.name, source, opts.TabSize)
	p.text = string(source)
	p.source = &ast.Source{Name: p.name, Text: p.text}
	p.topParse()
	p.lex = nil
	return &Result{Root: p.Root, Source: p.source, Shared: shared}, nil
}

// next returns the next token.
func (p *parser) next() syntax.Token {
	if p.peekCount > 0 {
		p.peekCount--
	} else {
		p.token[0] = p.lex.NextItem()
	}
	return p.token[p.peekCount]
}

// backup backs the input stream up one token.
func (p *parser) backup() {
	p.peekCount++
}

// peek returns but does not consume the next token.
func (p *parser) peek() syntax.Token {
	if p.peekCount > 0 {
		return p.token[p.peekCount-1]
	}
	p.peekCount = 1
	p.token[0] = p.lex.NextItem()
	return p.token[0]
}

// nextNonSpace returns the next non-space token.
func (p *parser) nextNonSpace() (token syntax.Token) {
	for {
		token = p.next()
		if token.Typ != syntax.TokenIdent && token.Typ != syntax.TokenEndL && token.Typ != syntax.TokenEmptyLine {
			break
		}
	}
	return token
}

// errorfAt formats the error at the supplied token's source position and
// terminates processing. Callers that already hold the offending token use it
// so a diagnostic does not drift to the next lookahead token.
func (p *parser) errorfAt(tok syntax.Token, format string, args ...interface{}) {
	p.abort(p.diagnostic(tok.Pos, format, args...))
}

// errorfAtCause is errorfAt with an underlying cause attached, so callers can
// use errors.Is on the returned diagnostic (for example fs.ErrNotExist).
func (p *parser) errorfAtCause(tok syntax.Token, cause error, format string, args ...interface{}) {
	diag := p.diagnostic(tok.Pos, format, args...)
	diag.Err = cause
	p.abort(diag)
}

// failAt reports a parse-time validation diagnostic at a node's source
// provenance and byte offset.
func (p *parser) failAt(src *ast.Source, pos syntax.Pos, format string, args ...interface{}) {
	p.abort(diagnosticAt(src, pos, format, args...))
}

// abort terminates processing with err. Parse's recover turns it into the
// returned error; abort never escapes the package.
func (p *parser) abort(err error) {
	p.Root = nil
	panic(err)
}

// diagnostic builds a source-located error for the byte offset pos in this
// parser's source.
func (p *parser) diagnostic(pos syntax.Pos, format string, args ...interface{}) *Error {
	return diagnosticAt(p.source, pos, format, args...)
}

// diagnosticAt builds a source-located error using the source that owns a node,
// so diagnostics in included or extended files name that file and position.
func diagnosticAt(src *ast.Source, pos syntax.Pos, format string, args ...interface{}) *Error {
	line, col := 0, 0
	name := ""
	if src != nil {
		name = src.Name
		line, col = src.LineCol(pos)
	}
	return &Error{Name: name, Line: line, Col: col, Msg: fmt.Sprintf(format, args...)}
}

// recover is the handler that turns panics into returns from Parse. Every
// panic, including a runtime error, becomes a source-located diagnostic: the
// parser never panics on caller input.
func (p *parser) recover(errp *error) {
	e := recover()
	if e == nil {
		return
	}
	name := ""
	if p != nil {
		name = p.name
		if p.lex != nil {
			p.lex.Drain()
			p.lex = nil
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
