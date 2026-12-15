package compile_test

import (
	"bytes"
	"errors"
	"html/template"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade/internal/compile"
	"github.com/jordanbrauer/jade/internal/emit"
	"github.com/jordanbrauer/jade/internal/runtime"
)

// TestCompileOrchestratesPipeline proves internal/compile runs compile-time
// filters, lowering, binding and emission as one pipeline and returns
// executable html/template source.
func TestCompileOrchestratesPipeline(t *testing.T) {
	called := 0
	cfg := compile.Config{
		TabSize: 4,
		Emit:    emit.Config{Format: emit.DefaultFormat(), OutputMode: emit.OutputHTML},
		Filters: map[string]compile.Filter{
			"upper": func(in compile.FilterInput) (template.HTML, error) {
				called++
				return template.HTML("<b>" + strings.ToUpper(in.Body) + "</b>"), nil
			},
		},
	}
	source := []byte(":upper\n  hello\nul\n  each item in Items\n    li= item\n")
	emitted, err := compile.Compile(cfg, "page.pug", source)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if called != 1 {
		t.Fatalf("filter called %d times during compile, want 1", called)
	}
	const wantEmitted = `{{ safeHTML ("<b>HELLO</b>") }}<ul>{{ range $item := .Items }}<li>{{ $item }}</li>{{ end }}</ul>`
	if emitted != wantEmitted {
		t.Fatalf("emitted = %q, want %q", emitted, wantEmitted)
	}
	tpl, err := template.New("page").Funcs(runtime.FuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source does not parse: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, map[string]any{"Items": []string{"a", "b"}}); err != nil {
		t.Fatalf("execute emitted source: %v", err)
	}
	if got, want := out.String(), "<b>HELLO</b><ul><li>a</li><li>b</li></ul>"; got != want {
		t.Fatalf("rendered = %q, want %q", got, want)
	}
}

// TestCompileReportsInternalDiagnostic proves internal/compile returns no
// source and a source-located internal Error with its unwrap cause preserved.
func TestCompileReportsInternalDiagnostic(t *testing.T) {
	cfg := compile.Config{
		FS:      fstest.MapFS{},
		TabSize: 4,
		Emit:    emit.Config{Format: emit.DefaultFormat(), OutputMode: emit.OutputHTML},
	}
	emitted, err := compile.Compile(cfg, "bad.pug", []byte("p before\ninclude nope\n"))
	if err == nil {
		t.Fatalf("Compile accepted a missing include:\n%s", emitted)
	}
	if emitted != "" {
		t.Fatalf("failed Compile returned source:\n%s", emitted)
	}
	var diag *compile.Error
	if !errors.As(err, &diag) {
		t.Fatalf("error is not *compile.Error: %T %v", err, err)
	}
	if diag.Name != "bad.pug" || diag.Line != 2 || diag.Col < 1 {
		t.Fatalf("diagnostic = %s:%d:%d, want bad.pug:2:<col>", diag.Name, diag.Line, diag.Col)
	}
	if !strings.Contains(diag.Msg, `include "nope"`) {
		t.Fatalf("diagnostic message = %q", diag.Msg)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing-include diagnostic does not wrap fs.ErrNotExist: %v", err)
	}
}
