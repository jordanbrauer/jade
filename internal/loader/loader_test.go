package loader_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/loader"
	"github.com/jordanbrauer/jade/internal/parser"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// TestLoadResolvesIncludesExtendsAndRawFiles proves the loader owns extension
// preference (.pug before .jade), raw .md includes, extends composition and the
// shared block/mixin tables assembled across the template graph.
func TestLoadResolvesIncludesExtendsAndRawFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"views/layout.pug":      {Data: []byte("html\n  body\n    block content\n")},
		"views/page.pug":        {Data: []byte("extends layout\nblock content\n  include inc/widget\n  include inc/notes.md\n")},
		"views/inc/widget.pug":  {Data: []byte("p pug widget\n")},
		"views/inc/widget.jade": {Data: []byte("p jade widget\n")},
		"views/inc/notes.md":    {Data: []byte("raw notes\n")},
	}
	source := fsys["views/page.pug"].Data
	res, err := loader.New(loader.Config{FS: fsys, TabSize: 4}).Load("views/page.pug", source)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if res.Source == nil || res.Source.Name != "views/page.pug" {
		t.Fatalf("source = %#v", res.Source)
	}
	if len(res.Root.Nodes) != 1 {
		t.Fatalf("root nodes = %d, want composed layout root", len(res.Root.Nodes))
	}
	layoutList, ok := res.Root.Nodes[0].(*ast.List)
	if !ok || len(layoutList.Nodes) != 1 {
		t.Fatalf("composed layout = %#v, want layout root list", res.Root.Nodes[0])
	}
	htmlTag, ok := layoutList.Nodes[0].(*ast.Tag)
	if !ok || htmlTag.TagName != "html" {
		t.Fatalf("layout node = %#v, want html tag", layoutList.Nodes[0])
	}
	block := res.Blocks["content"]
	if block == nil || len(block.Nodes) != 2 {
		t.Fatalf("content block = %#v, want included widget and raw notes", block)
	}
	first, ok := block.Nodes[0].(*ast.List)
	if !ok || len(first.Nodes) != 1 {
		t.Fatalf("widget include = %#v, want inlined pug list", block.Nodes[0])
	}
	widget, ok := first.Nodes[0].(*ast.Tag)
	if !ok || widget.TagName != "p" || len(widget.Nodes) != 1 {
		t.Fatalf("widget node = %#v, want p tag", first.Nodes[0])
	}
	widgetText, ok := widget.Nodes[0].(*ast.Text)
	if !ok || string(widgetText.Text) != "pug widget" {
		t.Fatalf("widget text = %#v, want .pug preferred over .jade", widget.Nodes[0])
	}
	raw, ok := block.Nodes[1].(*ast.List)
	if !ok || len(raw.Nodes) != 1 {
		t.Fatalf("raw include = %#v, want raw text list", block.Nodes[1])
	}
	rawText, ok := raw.Nodes[0].(*ast.Text)
	if !ok || rawText.TextType != syntax.TokenHTMLTag || string(rawText.Text) != "raw notes\n" {
		t.Fatalf("raw node = %#v, want verbatim HTMLTag text", raw.Nodes[0])
	}
}

// TestLoadDiagnosticsPreserveNameLineColumnAndCause proves loader diagnostics
// keep the including template name, line/column, cycle chain and fs error cause.
func TestLoadDiagnosticsPreserveNameLineColumnAndCause(t *testing.T) {
	fsys := fstest.MapFS{
		"views/cycle-a.pug": {Data: []byte("p a\ninclude cycle-b\n")},
		"views/cycle-b.pug": {Data: []byte("p b\ninclude cycle-a\n")},
		"views/missing.pug": {Data: []byte("p before\ninclude nope\n")},
		"views/bad-ext.pug": {Data: []byte("p before\ninclude data.json\n")},
	}
	l := loader.New(loader.Config{FS: fsys, TabSize: 4})

	_, err := l.Load("views/cycle-a.pug", fsys["views/cycle-a.pug"].Data)
	if err == nil {
		t.Fatal("Load cycle succeeded")
	}
	var diag *parser.Error
	if !errors.As(err, &diag) {
		t.Fatalf("cycle error = %T %v, want *parser.Error", err, err)
	}
	if diag.Name != "views/cycle-b.pug" || diag.Line != 2 || diag.Col < 1 {
		t.Fatalf("cycle location = %s:%d:%d, want views/cycle-b.pug:2:<col>", diag.Name, diag.Line, diag.Col)
	}
	const wantCycle = "include cycle: views/cycle-a.pug -> views/cycle-b.pug -> views/cycle-a.pug"
	if diag.Msg != wantCycle {
		t.Fatalf("cycle message = %q, want %q", diag.Msg, wantCycle)
	}

	_, err = l.Load("views/missing.pug", fsys["views/missing.pug"].Data)
	if err == nil {
		t.Fatal("Load missing include succeeded")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing include error does not unwrap fs.ErrNotExist: %v", err)
	}
	diag = nil
	if !errors.As(err, &diag) {
		t.Fatalf("missing error = %T %v, want *parser.Error", err, err)
	}
	if diag.Name != "views/missing.pug" || diag.Line != 2 || diag.Col < 1 {
		t.Fatalf("missing location = %s:%d:%d, want views/missing.pug:2:<col>", diag.Name, diag.Line, diag.Col)
	}
	if !strings.Contains(diag.Msg, `include "nope": no views/nope.pug or views/nope.jade file found`) {
		t.Fatalf("missing message = %q", diag.Msg)
	}

	_, err = l.Load("views/bad-ext.pug", fsys["views/bad-ext.pug"].Data)
	if err == nil {
		t.Fatal("Load unsupported extension succeeded")
	}
	diag = nil
	if !errors.As(err, &diag) {
		t.Fatalf("extension error = %T %v, want *parser.Error", err, err)
	}
	if diag.Name != "views/bad-ext.pug" || diag.Line != 2 || diag.Col < 1 || !strings.Contains(diag.Msg, `file extension ".json" is not supported`) {
		t.Fatalf("extension diagnostic = %#v", diag)
	}
}

// TestLoadFallsBackToOSFilesystem proves a nil fs.FS reads includes through the
// OS, matching the package-level Parse/Preprocess entry points.
func TestLoadFallsBackToOSFilesystem(t *testing.T) {
	dir := t.TempDir()
	layout := filepath.Join(dir, "layout.pug")
	page := filepath.Join(dir, "page.pug")
	if err := os.WriteFile(layout, []byte("div\n  block content\n"), 0o644); err != nil {
		t.Fatalf("write layout: %v", err)
	}
	source := []byte("extends layout\nblock content\n  p os child\n")
	if err := os.WriteFile(page, source, 0o644); err != nil {
		t.Fatalf("write page: %v", err)
	}
	res, err := loader.New(loader.Config{TabSize: 4}).Load(page, source)
	if err != nil {
		t.Fatalf("Load over OS: %v", err)
	}
	if res.Source == nil || res.Source.Name != page {
		t.Fatalf("source = %#v, want OS page path", res.Source)
	}
	if block := res.Blocks["content"]; block == nil || len(block.Nodes) != 1 {
		t.Fatalf("content block = %#v, want child block from OS layout", block)
	}
}
