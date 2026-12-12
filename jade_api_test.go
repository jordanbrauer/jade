package jade_test

// This file is the executable contract for docs/compiler-api.md. It covers the
// documented public surface only (no internals), and every emitted template is
// parsed and executed with stdlib html/template: golden text alone would not
// prove the compiler emits a usable template.

import (
	"bytes"
	"errors"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade"
)

// TestPublicAPIParseAndPreprocess covers Parse and Preprocess: both accept
// (name, source), return the same html/template source, execute, and keep
// reading relative includes through the OS filesystem via ReadFunc.
func TestPublicAPIParseAndPreprocess(t *testing.T) {
	const (
		name        = "greeting.pug"
		wantEmitted = `<p>{{ .Greeting }}</p>`
		wantHTML    = `<p>hello</p>`
	)
	source := []byte("p= .Greeting\n")
	data := map[string]string{"Greeting": "hello"}

	parsed, err := jade.Parse(name, source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed != wantEmitted {
		t.Fatalf("Parse emitted %q, want %q", parsed, wantEmitted)
	}

	preprocessed, err := jade.Preprocess(name, source)
	if err != nil {
		t.Fatalf("Preprocess: %v", err)
	}
	if preprocessed != parsed {
		t.Fatalf("Preprocess output differs from Parse:\n--- preprocess ---\n%s\n--- parse ---\n%s", preprocessed, parsed)
	}
	for label, emitted := range map[string]string{"Parse": parsed, "Preprocess": preprocessed} {
		if got := executeTemplate(t, name, emitted, data); got != wantHTML {
			t.Errorf("%s rendered %q, want %q", label, got, wantHTML)
		}
	}

	// The package-level entry points have no fs.FS parameter; a relative
	// include resolves through the OS filesystem, as documented.
	includeName := filepath.Join(fixtureRoot(t), "includes", "page.pug")
	includeSource, err := os.ReadFile(includeName)
	if err != nil {
		t.Fatalf("read include fixture: %v", err)
	}
	emitted, err := jade.Preprocess(includeName, includeSource)
	if err != nil {
		t.Fatalf("Preprocess with an include: %v", err)
	}
	const wantIncludeHTML = `<div><p>pug widget</p><p>jade only</p></div>`
	if got := executeTemplate(t, includeName, emitted, nil); got != wantIncludeHTML {
		t.Fatalf("Preprocess include rendered %q, want %q\n%s", got, wantIncludeHTML, emitted)
	}

	// A nil fs.FS is documented to fall back to the OS filesystem, so a
	// Compiler can stand in for the package-level API without an FS.
	nilFS, err := jade.New(nil).Compile(includeName, includeSource)
	if err != nil {
		t.Fatalf("New(nil).Compile with an include: %v", err)
	}
	if nilFS != emitted {
		t.Fatalf("nil-filesystem compile differs from Preprocess:\n--- compiler ---\n%s\n--- preprocess ---\n%s", nilFS, emitted)
	}
}

// TestPublicAPIParseDialect covers ParseDialect and explicit dialect selection:
// A is the default and byte-identical to Parse, B translates to RuntimeFuncMap
// helpers and executes, and an unknown dialect is a diagnostic rather than a
// silent fallback.
func TestPublicAPIParseDialect(t *testing.T) {
	aSource := []byte("p= .Greeting\n")
	parsed, err := jade.Parse("dialect-a.pug", aSource)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	explicitA, err := jade.ParseDialect("dialect-a.pug", aSource, jade.DialectA)
	if err != nil {
		t.Fatalf("ParseDialect(A): %v", err)
	}
	if explicitA != parsed {
		t.Fatalf("ParseDialect(A) = %q, want Parse output %q", explicitA, parsed)
	}
	if got := executeTemplate(t, "dialect-a.pug", explicitA, map[string]any{"Greeting": "hello"}); got != `<p>hello</p>` {
		t.Fatalf("ParseDialect(A) rendered %q, want %q", got, "<p>hello</p>")
	}

	bSource := []byte("p= Greeting + \"!\"\n")
	explicitB, err := jade.ParseDialect("dialect-b.pug", bSource, jade.DialectB)
	if err != nil {
		t.Fatalf("ParseDialect(B): %v", err)
	}
	const wantB = `<p>{{ (add .Greeting "!") }}</p>`
	if explicitB != wantB {
		t.Fatalf("ParseDialect(B) = %q, want %q", explicitB, wantB)
	}
	if explicitB == parsed {
		t.Fatal("dialect B emitted the dialect A form; selection is not explicit")
	}
	if got := executeTemplate(t, "dialect-b.pug", explicitB, map[string]any{"Greeting": "Hello"}); got != `<p>Hello!</p>` {
		t.Fatalf("ParseDialect(B) rendered %q, want %q", got, "<p>Hello!</p>")
	}

	for _, tc := range []struct {
		name    string
		compile func() (string, error)
	}{
		{
			name: "ParseDialect",
			compile: func() (string, error) {
				return jade.ParseDialect("unknown.pug", []byte("p hi\n"), jade.Dialect(42))
			},
		},
		{
			name: "Compiler.Compile",
			compile: func() (string, error) {
				return jade.New(fstest.MapFS{}, jade.WithDialect(jade.Dialect(42))).Compile("unknown.pug", []byte("p hi\n"))
			},
		},
	} {
		emitted, err := tc.compile()
		if err == nil {
			t.Fatalf("%s accepted an unknown dialect; emitted %q", tc.name, emitted)
		}
		if emitted != "" {
			t.Fatalf("%s returned source with an error:\n%s", tc.name, emitted)
		}
		var diag *jade.Error
		if !errors.As(err, &diag) {
			t.Fatalf("%s unknown-dialect error is not a *jade.Error: %T %v", tc.name, err, err)
		}
		if !strings.Contains(diag.Msg, "unknown expression dialect") {
			t.Fatalf("%s message = %q, want an unknown dialect diagnostic", tc.name, diag.Msg)
		}
	}
}

// TestPublicAPISafeHTML covers the SafeHTML marker and the safeHTML entry in
// RuntimeFuncMap, plus the documented trust boundary: != requires the helper
// and renders markup, while = stays contextually escaped.
func TestPublicAPISafeHTML(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   any
		want template.HTML
	}{
		{name: "plain string", in: "<b>hi</b>", want: template.HTML("<b>hi</b>")},
		{name: "typed HTML", in: template.HTML("<i>typed</i>"), want: template.HTML("<i>typed</i>")},
		{name: "nil", in: nil, want: ""},
		{name: "non-string", in: 7, want: "7"},
	} {
		if got := jade.SafeHTML(tc.in); got != tc.want {
			t.Errorf("SafeHTML(%s) = %q, want %q", tc.name, got, tc.want)
		}
	}

	// RuntimeFuncMap registers the same helper under the emitted name.
	helpers := jade.RuntimeFuncMap()
	safe, ok := helpers["safeHTML"].(func(any) template.HTML)
	if !ok {
		t.Fatalf("RuntimeFuncMap safeHTML has type %T, want func(any) template.HTML", helpers["safeHTML"])
	}
	if got := safe("<b>registered</b>"); got != template.HTML("<b>registered</b>") {
		t.Fatalf("registered safeHTML = %q", got)
	}

	const name = "trust.pug"
	data := map[string]any{"Markup": "<b>hi</b>"}

	trusted, err := jade.Parse(name, []byte("p!= .Markup\n"))
	if err != nil {
		t.Fatalf("Parse trusted form: %v", err)
	}
	if _, err := template.New(name).Parse(trusted); err == nil {
		t.Fatalf("emitted source for != parsed without RuntimeFuncMap; the helper contract is wrong:\n%s", trusted)
	}
	if got := executeTemplate(t, name, trusted, data); got != `<p><b>hi</b></p>` {
		t.Fatalf("!= rendered %q, want %q\n%s", got, `<p><b>hi</b></p>`, trusted)
	}

	escaped, err := jade.Parse(name, []byte("p= .Markup\n"))
	if err != nil {
		t.Fatalf("Parse escaped form: %v", err)
	}
	const wantEscaped = `<p>&lt;b&gt;hi&lt;/b&gt;</p>`
	if got := executeTemplate(t, name, escaped, data); got != wantEscaped {
		t.Fatalf("= rendered %q, want %q\n%s", got, wantEscaped, escaped)
	}

	// !{...} is the interpolation form of the same trusted marker.
	interpolated, err := jade.Parse(name, []byte("p Trusted: !{.Markup}\n"))
	if err != nil {
		t.Fatalf("Parse !{} form: %v", err)
	}
	const wantInterpolated = `<p>Trusted: <b>hi</b></p>`
	if got := executeTemplate(t, name, interpolated, data); got != wantInterpolated {
		t.Fatalf("!{} rendered %q, want %q\n%s", got, wantInterpolated, interpolated)
	}
}

// TestPublicAPICompiler covers New, WithDir, WithDialect and Compile: template
// names and include resolution are scoped to the compiler root, .pug/.jade
// includes compose, raw includes stay verbatim, and the selected dialect
// applies to the whole include tree.
func TestPublicAPICompiler(t *testing.T) {
	fsys := fixtureFS(t)

	// WithDir scopes names to includes/, so the same fixture compiles as
	// "page.pug" instead of "includes/page.pug".
	scoped := jade.New(fsys, jade.WithDir("includes"))
	source, err := fs.ReadFile(fsys, "includes/page.pug")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	emitted, err := scoped.Compile("page.pug", source)
	if err != nil {
		t.Fatalf("Compile with WithDir: %v", err)
	}
	const wantIncludes = `<div><p>pug widget</p><p>jade only</p></div>`
	if got := executeTemplate(t, "page.pug", emitted, nil); got != wantIncludes {
		t.Fatalf("WithDir compile rendered %q, want %q\n%s", got, wantIncludes, emitted)
	}

	// The method form is the documented preprocessor binding and must be the
	// same pipeline as Compile.
	viaMethod, err := scoped.Preprocess("page.pug", source)
	if err != nil {
		t.Fatalf("Compiler.Preprocess: %v", err)
	}
	if viaMethod != emitted {
		t.Fatalf("Compiler.Preprocess differs from Compile:\n--- preprocess ---\n%s\n--- compile ---\n%s", viaMethod, emitted)
	}

	// Raw includes are copied verbatim, not compiled as Pug (include policy).
	raw, err := compileFromFS(t, jade.New(fsys), fsys, "v2/includes/index-a.pug")
	if err != nil {
		t.Fatalf("Compile raw includes: %v", err)
	}
	if got, want := executeTemplate(t, "v2/includes/index-a.pug", raw, nil), readGolden(t, fsys, "v2/includes/index-a.html"); got != want {
		t.Fatalf("raw include rendered %q, want %q\n%s", got, want, raw)
	}

	// WithDialect(B) applies to the page and every included partial.
	bSource, err := fs.ReadFile(fsys, "b/includes/page.pug")
	if err != nil {
		t.Fatalf("read dialect B fixture: %v", err)
	}
	bCompiler := jade.New(fsys, jade.WithDir("b/includes"), jade.WithDialect(jade.DialectB))
	bEmitted, err := bCompiler.Compile("page.pug", bSource)
	if err != nil {
		t.Fatalf("Compile with WithDialect(B): %v", err)
	}
	if !strings.Contains(bEmitted, "{{ (add .Title \"!\") }}") {
		t.Fatalf("WithDialect(B) did not translate the page expression:\n%s", bEmitted)
	}
	if got, want := executeTemplate(t, "page.pug", bEmitted, bFixtureData()), readGolden(t, fsys, "b/includes/page.html"); got != want {
		t.Fatalf("WithDialect(B) rendered %q, want %q\n%s", got, want, bEmitted)
	}
}

// TestPublicAPIErrors covers the documented error behavior on both entry
// points: a failed compile returns no source, diagnostics are *jade.Error
// values with the resolved template name and Pug position, and a missing
// include wraps the underlying fs error.
func TestPublicAPIErrors(t *testing.T) {
	// Package-level Parse reads includes from the OS filesystem.
	emitted, err := jade.Parse("missing.pug", []byte("p before\ninclude no-such-file\n"))
	if err == nil {
		t.Fatalf("Parse accepted a missing include; emitted:\n%s", emitted)
	}
	if emitted != "" {
		t.Fatalf("failed Parse returned template source:\n%s", emitted)
	}
	var parsedDiag *jade.Error
	if !errors.As(err, &parsedDiag) {
		t.Fatalf("Parse error is not a *jade.Error: %T %v", err, err)
	}
	if parsedDiag.Name != "missing.pug" || parsedDiag.Line != 2 || parsedDiag.Col < 1 {
		t.Fatalf("Parse diagnostic = %s:%d:%d, want missing.pug:2:<col>", parsedDiag.Name, parsedDiag.Line, parsedDiag.Col)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Parse missing-include error does not wrap fs.ErrNotExist: %v", err)
	}
	if !strings.HasPrefix(err.Error(), "missing.pug:2:") {
		t.Fatalf("Parse error text = %q, want a missing.pug:2: prefix", err)
	}

	// The compiler path reports the resolved path inside its filesystem and
	// honours WithDir in the diagnostic.
	overlay := fstest.MapFS{
		"views/pages/page.pug": {Data: []byte("p before\ninclude missing\n")},
	}
	emitted, err = jade.New(overlay, jade.WithDir("views")).Compile("pages/page.pug", overlay["views/pages/page.pug"].Data)
	if err == nil {
		t.Fatalf("Compile accepted a missing include; emitted:\n%s", emitted)
	}
	if emitted != "" {
		t.Fatalf("failed Compile returned template source:\n%s", emitted)
	}
	var compileDiag *jade.Error
	if !errors.As(err, &compileDiag) {
		t.Fatalf("Compile error is not a *jade.Error: %T %v", err, err)
	}
	if compileDiag.Name != "views/pages/page.pug" || compileDiag.Line != 2 || compileDiag.Col < 1 {
		t.Fatalf("Compile diagnostic = %s:%d:%d, want views/pages/page.pug:2:<col>", compileDiag.Name, compileDiag.Line, compileDiag.Col)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Compile missing-include error does not wrap fs.ErrNotExist: %v", err)
	}

	// Include policy: only .pug/.jade and the raw .js/.css/.tpl/.md
	// extensions are accepted.
	emitted, err = jade.New(fstest.MapFS{}).Compile("page.pug", []byte("include data.json\n"))
	if err == nil {
		t.Fatalf("Compile accepted an unsupported include extension; emitted:\n%s", emitted)
	}
	var extDiag *jade.Error
	if !errors.As(err, &extDiag) {
		t.Fatalf("include-extension error is not a *jade.Error: %T %v", err, err)
	}
	if !strings.Contains(extDiag.Msg, `file extension ".json" is not supported`) || extDiag.Line != 1 {
		t.Fatalf("include-extension diagnostic = %s:%d: %s", extDiag.Name, extDiag.Line, extDiag.Msg)
	}
}

// TestPublicAPIRuntimeFuncMap covers the documented RuntimeFuncMap names, the
// fresh-map guarantee, and merging app funcs without leaking them into another
// caller's map.
func TestPublicAPIRuntimeFuncMap(t *testing.T) {
	names := []string{"safeHTML", "add", "sub", "mul", "div", "mod", "neg", "pos", "ternary"}
	funcs := jade.RuntimeFuncMap()
	for _, name := range names {
		if funcs[name] == nil {
			t.Errorf("RuntimeFuncMap is missing %q", name)
		}
	}

	funcs["Upper"] = strings.ToUpper
	tpl, err := template.New("merge").Funcs(funcs).Parse(`{{ Upper .Name }}`)
	if err != nil {
		t.Fatalf("parse with merged app funcs: %v", err)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, map[string]string{"Name": "ada"}); err != nil {
		t.Fatalf("execute with merged app funcs: %v", err)
	}
	if got := out.String(); got != "ADA" {
		t.Fatalf("merged app func rendered %q, want %q", got, "ADA")
	}
	if _, ok := jade.RuntimeFuncMap()["Upper"]; ok {
		t.Fatal("RuntimeFuncMap leaked an app func into a later caller's map")
	}
}
