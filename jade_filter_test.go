package jade_test

import (
	"errors"
	"fmt"
	"html/template"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade"
)

// TestMarkdownFilterDefault proves the built-in :markdown filter is available
// through the package-level Parse and Preprocess entry points, renders Markdown
// to HTML at compile time, emits the result through safeHTML, parses as
// html/template and executes as markup.
func TestMarkdownFilterDefault(t *testing.T) {
	source := []byte(":markdown\n  # Hello\n\n  A **bold** paragraph with `code`.\n")
	for name, compile := range map[string]func(string, []byte) (string, error){
		"Parse":        jade.Parse,
		"Preprocess":   jade.Preprocess,
		"Compiler":     jade.New(nil).Compile,
		"Preprocessor": jade.New(nil).Preprocess,
	} {
		emitted, err := compile("doc.pug", source)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(emitted, `{{ safeHTML (`) {
			t.Errorf("%s emitted markdown without safeHTML:\n%s", name, emitted)
		}
		rendered := executeTemplate(t, "doc.pug", emitted, nil)
		for _, want := range []string{
			"<h1>Hello</h1>",
			"<strong>bold</strong>",
			"<code>code</code>",
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("%s rendered missing %q:\n%s", name, want, rendered)
			}
		}
	}

	// Inline filter syntax is also accepted; only the separating whitespace is
	// stripped from the body.
	emitted, err := jade.Parse("inline.pug", []byte(":markdown **inline**\n"))
	if err != nil {
		t.Fatalf("inline markdown: %v", err)
	}
	if got := executeTemplate(t, "inline.pug", emitted, nil); !strings.Contains(got, "<strong>inline</strong>") {
		t.Fatalf("inline markdown rendered %q", got)
	}

	// :markdown has no options; an argument is a source-located diagnostic.
	emitted, err = jade.Parse("args.pug", []byte(":markdown(inline)\n  # Hi\n"))
	if err == nil {
		t.Fatalf("expected :markdown argument diagnostic, got:\n%s", emitted)
	}
	var diag *jade.Error
	if !errors.As(err, &diag) || diag.Name != "args.pug" || diag.Line != 1 || diag.Col < 1 {
		t.Fatalf("argument diagnostic = %v, want args.pug:1:<col>", err)
	}
	if !strings.Contains(diag.Msg, "filter :markdown") || !strings.Contains(diag.Msg, "does not accept arguments") {
		t.Fatalf("argument diagnostic message = %q", diag.Msg)
	}
}

// TestFilterRegistry proves the registry is per-compiler, extensible through
// WithFilter/WithFilters, receives filter args/subfilters and body text, works
// in included templates, and is isolated from other compilers and the
// package-level API (no mutable global state).
func TestFilterRegistry(t *testing.T) {
	fsys := fstest.MapFS{
		"views/page.pug":  {Data: []byte("include part\n")},
		"views/part.pug":  {Data: []byte(":banner(wide, upper)\n  hello filters\n")},
		"plain/page.pug":  {Data: []byte(":banner\n  hello\n")},
		"sub/page.pug":    {Data: []byte(":wrap:upper(arg)\n  hello\n")},
		"other/page.pug":  {Data: []byte(":banner\n  hello\n")},
		"plain/other.pug": {Data: []byte("p ok\n")},
	}

	banner := func(in jade.FilterInput) (template.HTML, error) {
		if in.Body != "hello filters" {
			return "", fmt.Errorf("unexpected body %q", in.Body)
		}
		if in.Args != "wide, upper" {
			return "", fmt.Errorf("unexpected args %q", in.Args)
		}
		if in.Subfilter != "" {
			return "", fmt.Errorf("unexpected subfilter %q", in.Subfilter)
		}
		return template.HTML("<aside>" + strings.ToUpper(in.Body) + "</aside>"), nil
	}

	custom := jade.New(fsys, jade.WithFilter("banner", banner))
	emitted, err := compileFromFS(t, custom, fsys, "views/page.pug")
	if err != nil {
		t.Fatalf("custom filter compile: %v", err)
	}
	if got := executeTemplate(t, "views/page.pug", emitted, nil); got != "<aside>HELLO FILTERS</aside>" {
		t.Fatalf("custom filter rendered %q", got)
	}

	// The same registered filter is not visible to another compiler or to the
	// package-level entry point.
	defaultCompiler := jade.New(fsys)
	unknown, err := defaultCompiler.Compile("other/page.pug", fsys["other/page.pug"].Data)
	if err == nil {
		t.Fatalf("default compiler unexpectedly accepted custom filter:\n%s", unknown)
	}
	var diag *jade.Error
	if !errors.As(err, &diag) {
		t.Fatalf("unknown filter error is not *jade.Error: %T %v", err, err)
	}
	if diag.Name != "other/page.pug" || diag.Line != 1 || diag.Col < 1 {
		t.Errorf("unknown filter location = %s:%d:%d, want other/page.pug:1:<col>", diag.Name, diag.Line, diag.Col)
	}
	if !strings.Contains(diag.Msg, "unknown filter :banner") {
		t.Errorf("unknown filter message = %q", diag.Msg)
	}
	if unknown != "" {
		t.Errorf("failed compile returned source:\n%s", unknown)
	}
	if _, err := jade.Parse("default.pug", []byte(":banner\n  hello\n")); err == nil {
		t.Fatal("package-level Parse unexpectedly saw a compiler-local filter")
	}

	// WithFilters copies a map of filters and supports subfilters/args.
	wrap := func(in jade.FilterInput) (template.HTML, error) {
		if in.Subfilter != "upper" || in.Args != "arg" || in.Body != "hello" {
			return "", fmt.Errorf("unexpected filter input %#v", in)
		}
		return template.HTML("<b>WRAPPED</b>"), nil
	}
	filters := map[string]jade.Filter{"wrap": wrap}
	withMap := jade.New(fsys, jade.WithFilters(filters))
	filters["banner"] = banner // mutating the caller map after New must not leak.
	emitted, err = compileFromFS(t, withMap, fsys, "sub/page.pug")
	if err != nil {
		t.Fatalf("WithFilters compile: %v", err)
	}
	if got := executeTemplate(t, "sub/page.pug", emitted, nil); got != "<b>WRAPPED</b>" {
		t.Fatalf("WithFilters rendered %q", got)
	}
	if _, err := withMap.Compile("plain/page.pug", fsys["plain/page.pug"].Data); err == nil {
		t.Fatal("mutating the caller's WithFilters map leaked into the compiler")
	}
}

// TestFilterErrorsAreSourceLocated proves a filter error or panic fails
// compilation with a source-located *jade.Error and no emitted source, and
// preserves errors.Is for a filter's wrapped cause.
func TestFilterErrorsAreSourceLocated(t *testing.T) {
	boom := errors.New("boom")
	fsys := fstest.MapFS{
		"fail.pug":  {Data: []byte("div\n  :bad\n    body\n")},
		"panic.pug": {Data: []byte("div\n  :panic\n    body\n")},
	}
	c := jade.New(fsys,
		jade.WithFilter("bad", func(jade.FilterInput) (template.HTML, error) {
			return "", boom
		}),
		jade.WithFilter("panic", func(jade.FilterInput) (template.HTML, error) {
			panic("kaboom")
		}),
	)

	for _, tc := range []struct {
		name      string
		wantMsg   string
		wantCause error
	}{
		{name: "fail.pug", wantMsg: "filter :bad: boom", wantCause: boom},
		{name: "panic.pug", wantMsg: "filter :panic: filter panicked: kaboom"},
	} {
		emitted, err := compileFromFS(t, c, fsys, tc.name)
		if err == nil {
			t.Fatalf("%s: expected a diagnostic, got:\n%s", tc.name, emitted)
		}
		if emitted != "" {
			t.Errorf("%s: failed compile returned source:\n%s", tc.name, emitted)
		}
		var diag *jade.Error
		if !errors.As(err, &diag) {
			t.Fatalf("%s: error is not *jade.Error: %T %v", tc.name, err, err)
		}
		if diag.Name != tc.name || diag.Line != 2 || diag.Col < 1 {
			t.Errorf("%s: diagnostic location = %s:%d:%d, want %s:2:<col>", tc.name, diag.Name, diag.Line, diag.Col, tc.name)
		}
		if !strings.Contains(diag.Msg, tc.wantMsg) {
			t.Errorf("%s: diagnostic message %q does not contain %q", tc.name, diag.Msg, tc.wantMsg)
		}
		if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
			t.Errorf("%s: errors.Is(%v, %v) = false", tc.name, err, tc.wantCause)
		}
	}
}

// TestGoFilterRemainsRetired proves :go is rejected even when a filter is
// registered under that name: decision-7 retires Go code generation, so the
// name stays reserved and fails with the source-located diagnostic.
func TestGoFilterRemainsRetired(t *testing.T) {
	c := jade.New(nil, jade.WithFilter("go", func(jade.FilterInput) (template.HTML, error) {
		return template.HTML("GENERATED GO CODE"), nil
	}))
	emitted, err := c.Compile("go.pug", []byte(":go:func(arg) title string\nh1= Title\n"))
	if err == nil {
		t.Fatalf("expected :go rejection, got:\n%s", emitted)
	}
	if emitted != "" {
		t.Fatalf("failed :go compile returned source:\n%s", emitted)
	}
	var diag *jade.Error
	if !errors.As(err, &diag) || diag.Name != "go.pug" || diag.Line != 1 || diag.Col < 1 {
		t.Fatalf(":go diagnostic = %v, want go.pug:1:<col>", err)
	}
	if !strings.Contains(diag.Msg, ":go filter is not supported; Go code generation is retired") {
		t.Fatalf(":go diagnostic message = %q", diag.Msg)
	}
}

// TestFilterDoesNotExecuteJavaScript proves filter output is server-generated
// data rendered through safeHTML: raw HTML in Markdown is omitted, no script is
// emitted, and template actions inside the filter body are not re-evaluated as
// template source.
func TestFilterDoesNotExecuteJavaScript(t *testing.T) {
	source := []byte(":markdown\n  # Safe\n\n  <script>window.pwned = true</script>\n\n  Literal: `{{ Value }}`\n")
	emitted, err := jade.Parse("safe.pug", source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	rendered := executeTemplate(t, "safe.pug", emitted, map[string]any{"Value": "LEAKED"})
	for _, unwanted := range []string{"<script", "window.pwned", "LEAKED"} {
		if strings.Contains(emitted, unwanted) {
			t.Errorf("emitted source unexpectedly contains %q:\n%s", unwanted, emitted)
		}
		if strings.Contains(rendered, unwanted) {
			t.Errorf("rendered HTML unexpectedly contains %q:\n%s", unwanted, rendered)
		}
	}
	if want := "<code>{{ Value }}</code>"; !strings.Contains(rendered, want) {
		t.Errorf("rendered HTML is missing literal template text %q:\n%s", want, rendered)
	}
}
