package parser_test

import (
	"errors"
	"testing"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/parser"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// TestParseBuildsASTWithoutFilesystem proves the parser turns tokens into an
// AST in-process: no resolver, no fs.FS and no file reads are needed for a
// template that has no include/extends.
func TestParseBuildsASTWithoutFilesystem(t *testing.T) {
	source := []byte("div\n  p Hello\n  each val in Items\n    li= val\n")
	res, err := parser.Parse(source, parser.Options{Name: "page.pug", Path: "page.pug", TabSize: 4}, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if res.Source == nil || res.Source.Name != "page.pug" || res.Source.Text != string(source) {
		t.Fatalf("source = %#v", res.Source)
	}
	if res.Root == nil || len(res.Root.Nodes) != 1 {
		t.Fatalf("root nodes = %#v, want one top-level div", res.Root)
	}
	tag, ok := res.Root.Nodes[0].(*ast.Tag)
	if !ok || tag.TagName != "div" || len(tag.Nodes) != 2 {
		t.Fatalf("top node = %#v, want div with p and each children", res.Root.Nodes[0])
	}
	if _, ok := tag.Nodes[1].(*ast.Cond); !ok {
		t.Fatalf("second div child = %T, want *ast.Cond", tag.Nodes[1])
	}
}

type recordingResolver struct {
	reqs   []parser.Request
	inline *ast.List
	err    error
}

func (r *recordingResolver) Resolve(req parser.Request) (*ast.List, error) {
	r.reqs = append(r.reqs, req)
	if r.err != nil {
		return nil, r.err
	}
	return r.inline, nil
}

// TestIncludeAndExtendsUseNarrowResolverBoundary proves include/extends flow
// through the resolver interface with the source path, position, verb and
// mixin depth, and that returned nodes compose into the AST/shared block table.
func TestIncludeAndExtendsUseNarrowResolverBoundary(t *testing.T) {
	resolver := &recordingResolver{}
	resolver.inline = ast.NewList(&ast.Source{Name: "layout.pug"}, 0)
	resolver.inline.Append(ast.NewText(&ast.Source{Name: "layout.pug"}, 0, []byte("<html>"), syntax.TokenHTMLTag))

	source := []byte("extends layout\nblock content\n  p child\n")
	res, err := parser.Parse(source, parser.Options{
		Name:     "page.pug",
		Path:     "pages/page.pug",
		TabSize:  4,
		Resolver: resolver,
	}, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(resolver.reqs) != 1 {
		t.Fatalf("resolver calls = %d, want 1", len(resolver.reqs))
	}
	req := resolver.reqs[0]
	if req.Verb != parser.ExtendsVerb || req.Target != "layout" || req.Path != "pages/page.pug" || req.Pos == 0 {
		t.Fatalf("request = %#v", req)
	}
	if req.Source == nil || req.Source.Name != "page.pug" || req.MixinDepth != 0 {
		t.Fatalf("request source/depth = %#v/%d", req.Source, req.MixinDepth)
	}
	if len(res.Root.Nodes) != 1 || res.Root.Nodes[0] != resolver.inline {
		t.Fatalf("root nodes = %#v, want inline extends result", res.Root.Nodes)
	}
	block := res.Shared.Blocks["content"]
	if block == nil || len(block.Nodes) != 1 {
		t.Fatalf("shared content block = %#v, want child block body", block)
	}
	if len(*res.Shared.BlockOrder) != 1 {
		t.Fatalf("block order length = %d, want 1", len(*res.Shared.BlockOrder))
	}

	includeResolver := &recordingResolver{inline: ast.NewList(&ast.Source{Name: "part.pug"}, 0)}
	_, err = parser.Parse([]byte("p before\ninclude inc/part\n"), parser.Options{
		Name:     "page.pug",
		Path:     "pages/page.pug",
		TabSize:  4,
		Resolver: includeResolver,
	}, nil)
	if err != nil {
		t.Fatalf("Parse include: %v", err)
	}
	if len(includeResolver.reqs) != 1 || includeResolver.reqs[0].Verb != parser.IncludeVerb || includeResolver.reqs[0].Target != "inc/part" {
		t.Fatalf("include requests = %#v", includeResolver.reqs)
	}
}

// TestParseDiagnosticsCarrySourceLocationAndCause proves parser diagnostics use
// the internal Error contract with name, line/column and unwrap cause preserved
// for the public boundary to adapt.
func TestParseDiagnosticsCarrySourceLocationAndCause(t *testing.T) {
	_, err := parser.Parse([]byte("ul\n  while N < 4\n"), parser.Options{Name: "pages/page.pug", Path: "pages/page.pug", TabSize: 4}, nil)
	if err == nil {
		t.Fatal("Parse succeeded, want while diagnostic")
	}
	var diag *parser.Error
	if !errors.As(err, &diag) {
		t.Fatalf("error = %T %v, want *parser.Error", err, err)
	}
	if diag.Name != "pages/page.pug" || diag.Line != 2 || diag.Col != 9 {
		t.Fatalf("diagnostic location = %s:%d:%d, want pages/page.pug:2:9", diag.Name, diag.Line, diag.Col)
	}

	cause := errors.New("resolver boom")
	resolver := &recordingResolver{err: &parser.Error{Name: "pages/page.pug", Line: 2, Col: 1, Msg: `include "part": missing`, Err: cause}}
	_, err = parser.Parse([]byte("p before\ninclude part\n"), parser.Options{
		Name:     "pages/page.pug",
		Path:     "pages/page.pug",
		TabSize:  4,
		Resolver: resolver,
	}, nil)
	if !errors.Is(err, cause) {
		t.Fatalf("resolver diagnostic lost cause %v: %v", cause, err)
	}
}
