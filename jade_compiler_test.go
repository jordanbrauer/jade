package jade_test

import (
	"bytes"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade"
)

// preprocessor mirrors a view engine's Preprocessor hook. Both the
// package-level Preprocess function and (*jade.Compiler).Preprocess must stay
// assignable to it, so a consumer adapter only has to change which function it
// uses.
type preprocessor func(name string, source []byte) (string, error)

// compileFromFS compiles name through c, using the fixture bytes on fsys.
func compileFromFS(t *testing.T, c *jade.Compiler, fsys fs.FS, name string) (string, error) {
	t.Helper()
	source, err := fs.ReadFile(fsys, name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return c.Compile(name, source)
}

// executeTemplate parses emitted html/template source and executes it with
// data. Emitted text is never trusted on its own: it must parse and render.
func executeTemplate(t *testing.T, name, emitted string, data any) string {
	t.Helper()
	tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source for %s is not valid html/template: %v\n%s", name, err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute %s: %v\n%s", name, err, emitted)
	}
	return out.String()
}

// compileAndExecute is the compiler-path equivalent of the fixture runner.
func compileAndExecute(t *testing.T, c *jade.Compiler, fsys fs.FS, name string, data any) (string, string) {
	t.Helper()
	emitted, err := compileFromFS(t, c, fsys, name)
	if err != nil {
		t.Fatalf("Compile(%s): %v", name, err)
	}
	return emitted, executeTemplate(t, name, emitted, data)
}

// readGolden reads the .html golden next to a fixture.
func readGolden(t *testing.T, fsys fs.FS, name string) string {
	t.Helper()
	golden := strings.TrimSuffix(name, path.Ext(name)) + ".html"
	want, err := fs.ReadFile(fsys, golden)
	if err != nil {
		t.Fatalf("read golden %s: %v", golden, err)
	}
	return strings.TrimSuffix(string(want), "\n")
}

func fixtureFS(t *testing.T) fs.FS {
	t.Helper()
	return os.DirFS(fixtureRoot(t))
}

// TestCompilerIncludesExecute proves jade.New(fsys) resolves include paths
// relative to the including template over the caller's filesystem and that the
// composed source parses and renders. Coverage: nested directories, the
// .pug-before-.jade precedence, the .jade alias, .js/.css/.tpl/.md raw
// includes, and an include inside a tag.
func TestCompilerIncludesExecute(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)

	cases := []struct {
		name   string
		data   any
		golden string // golden path; empty means want is used
		want   string
	}{
		{
			// Extensionless paths prefer widget.pug over widget.jade, while
			// only-jade.jade proves the alias is still found.
			name: "includes/page.pug",
			want: `<div><p>pug widget</p><p>jade only</p></div>`,
		},
		{
			name:   "v2/includes/index.pug",
			golden: "v2/includes/index.html",
		},
		{
			// style.css and script.js are inlined verbatim, not parsed as Pug.
			name:   "v2/includes/index-a.pug",
			golden: "v2/includes/index-a.html",
		},
		{
			// .tpl and .md are raw extensions too (decision-17).
			name: "includes/raw/page.pug",
			want: "<div class=\"notice\"><em>raw template fragment</em>\n</div>" +
				"<div class=\"notes\"># Notes\n\n- one\n- two\n</div>",
		},
		{
			name: "includes/only-jade.jade",
			want: `<p>jade only</p>`,
		},
		{
			name: "includes/widget.jade",
			want: `<p>jade widget</p>`,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(strings.ReplaceAll(tc.name, "/", "_"), func(t *testing.T) {
			emitted, html := compileAndExecute(t, c, fsys, tc.name, tc.data)
			want := tc.want
			if tc.golden != "" {
				want = readGolden(t, fsys, tc.golden)
			}
			if html != want {
				t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", html, want, emitted)
			}
			if strings.Contains(emitted, "{{ Error ") {
				t.Fatalf("emitted source contains compiler error text:\n%s", emitted)
			}
		})
	}
}

// TestCompilerFilesystemIsAuthoritative proves include resolution reads only
// the caller's fs.FS: an in-memory overlay wins over files on disk, and a
// missing include fails even when an OS file with that path exists. Without
// this, a compiler could silently ignore the theme overlay it was given.
func TestCompilerFilesystemIsAuthoritative(t *testing.T) {
	// The overlay entries deliberately reuse paths that also exist under
	// testdata on disk: testdata/includes/widget.pug says "pug widget" there,
	// while the overlay says "overlay widget". If the compiler read the OS
	// filesystem, the shadowing assertion below would render the disk content.
	shadow := fstest.MapFS{
		"testdata/includes/page.pug":   {Data: []byte("div\n  include widget\n")},
		"testdata/includes/widget.pug": {Data: []byte("p overlay widget\n")},
	}
	_, html := compileAndExecute(t, jade.New(shadow), shadow, "testdata/includes/page.pug", nil)
	const want = `<div><p>overlay widget</p></div>`
	if html != want {
		t.Fatalf("rendered overlay = %q, want %q", html, want)
	}

	// testdata/includes/page.pug includes widget, which exists on disk as both
	// widget.pug and widget.jade. An overlay that provides only the page must
	// fail: the compiler may not fall back to the OS to find the include.
	partial := fstest.MapFS{
		"testdata/includes/page.pug": {Data: []byte("div\n  include widget\n")},
	}
	_, err := jade.New(partial).Compile("testdata/includes/page.pug", partial["testdata/includes/page.pug"].Data)
	if err == nil {
		t.Fatal("compiler resolved an include outside the caller's filesystem")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing include error does not wrap fs.ErrNotExist: %v", err)
	}
	var diag *jade.Error
	if !errors.As(err, &diag) || diag.Name != "testdata/includes/page.pug" || diag.Line != 2 {
		t.Fatalf("diagnostic = %v, want it located in testdata/includes/page.pug line 2", err)
	}

	// Nested MapFS paths and the extension policy also hold in memory: .pug
	// wins over the .jade alias, and an explicit .jade include is parsed.
	nested := fstest.MapFS{
		"pages/home.pug":        {Data: []byte("main\n  include inc/widget\n  include inc/plain.jade\n")},
		"pages/inc/widget.pug":  {Data: []byte("p overlay pug\n")},
		"pages/inc/widget.jade": {Data: []byte("p shadowed jade widget\n")},
		"pages/inc/plain.jade":  {Data: []byte("p explicit jade include\n")},
	}
	_, html = compileAndExecute(t, jade.New(nested), nested, "pages/home.pug", nil)
	const wantNested = `<main><p>overlay pug</p><p>explicit jade include</p></main>`
	if html != wantNested {
		t.Fatalf("rendered nested overlay = %q, want %q", html, wantNested)
	}
}

// TestCompilerDiagnostics pins decision-17 and decision-13 on the compiler
// path: missing includes, include cycles, extends cycles, unsupported raw
// extensions and unsupported filters (unknown names and retired :go) all fail
// with a source-located *jade.Error, and a failed compile returns no template
// source.
func TestCompilerDiagnostics(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)

	cases := []struct {
		name      string
		wantName  string // defaults to name
		wantLine  int
		wantMsg   string
		wantCause error
	}{
		{
			name:      "unsupported/missing-include.pug",
			wantLine:  2,
			wantMsg:   `include "missing-include-target": no`,
			wantCause: fs.ErrNotExist,
		},
		{
			// The diagnostic is raised in the file containing the include that
			// closes the cycle, and names the resolved path chain.
			name:     "unsupported/cycle-a.pug",
			wantName: "unsupported/cycle-b.pug",
			wantLine: 2,
			wantMsg:  "include cycle: unsupported/cycle-a.pug -> unsupported/cycle-b.pug -> unsupported/cycle-a.pug",
		},
		{
			name:     "unsupported/cycle-page.pug",
			wantName: "unsupported/cycle-layout.pug",
			wantLine: 1,
			wantMsg:  "extends cycle: unsupported/cycle-page.pug -> unsupported/cycle-layout.pug -> unsupported/cycle-page.pug",
		},
		{
			// decision-17: only .js/.css/.tpl/.md are raw include extensions.
			name:     "unsupported/include-extension.pug",
			wantLine: 2,
			wantMsg:  `include "data.json": file extension ".json" is not supported`,
		},
		{
			// Filters run registered server-side Go code; an unregistered name
			// is a source-located diagnostic.
			name:     "unsupported/filter-unknown.pug",
			wantLine: 2,
			wantMsg:  "unknown filter :bogus",
		},
		{
			name:     "unsupported/go-filter.pug",
			wantLine: 1,
			wantMsg:  ":go filter is not supported; Go code generation is retired",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(strings.ReplaceAll(tc.name, "/", "_"), func(t *testing.T) {
			emitted, err := compileFromFS(t, c, fsys, tc.name)
			if err == nil {
				t.Fatalf("expected a diagnostic, got none; emitted:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compile returned template source:\n%s", emitted)
			}

			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("diagnostic is not a *jade.Error: %T %v", err, err)
			}
			wantName := tc.wantName
			if wantName == "" {
				wantName = tc.name
			}
			if diag.Name != wantName {
				t.Errorf("diagnostic Name = %q, want %q", diag.Name, wantName)
			}
			if diag.Line != tc.wantLine {
				t.Errorf("diagnostic Line = %d, want %d (%v)", diag.Line, tc.wantLine, err)
			}
			if diag.Col < 1 {
				t.Errorf("diagnostic has no column: %v", err)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic Msg = %q, want it to contain %q", diag.Msg, tc.wantMsg)
			}
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Errorf("errors.Is(%v, %v) = false", err, tc.wantCause)
			}
			wantPrefix := wantName + ":" + strconv.Itoa(tc.wantLine) + ":"
			if !strings.HasPrefix(err.Error(), wantPrefix) {
				t.Errorf("Error() = %q, want prefix %q", err.Error(), wantPrefix)
			}
		})
	}
}

// TestCompilerInheritanceComposes proves extends/block/append/prepend compose
// into one valid html/template source that executes. A child template that
// extends a base must emit the base exactly once with the child's block bodies
// in place, and an unchanged block keeps the base's default body.
func TestCompilerInheritanceComposes(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)
	data := map[string]any{"Title": "Pets", "Pets": []string{"cat", "dog"}}

	cases := []struct {
		name   string
		golden string
	}{
		{name: "v2/inheritance/page-a.pug", golden: "v2/inheritance/page-a.html"},
		{name: "v2/inheritance/page-b.pug", golden: "v2/inheritance/page-b.html"},
		{name: "v2/inheritance/page-c.pug", golden: "v2/inheritance/page-c.html"},
		{name: "v2/inheritance/sub-page.pug", golden: "v2/inheritance/sub-page.html"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(strings.ReplaceAll(tc.name, "/", "_"), func(t *testing.T) {
			emitted, html := compileAndExecute(t, c, fsys, tc.name, data)
			if want := readGolden(t, fsys, tc.golden); html != want {
				t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", html, want, emitted)
			}
			// decision-11: composition must not duplicate top-level
			// definitions; the layout is inlined once.
			for _, tag := range []string{"<html", "<head", "<body"} {
				if n := strings.Count(emitted, tag); n != 1 {
					t.Errorf("emitted source contains %d %q definitions, want 1\n%s", n, tag, emitted)
				}
			}
		})
	}

	// page-b.pug uses `block append head` and page-c.pug the shorthand
	// `append head`; both must merge with the layout's default head scripts.
	_, pageB := compileAndExecute(t, c, fsys, "v2/inheritance/page-b.pug", data)
	_, pageC := compileAndExecute(t, c, fsys, "v2/inheritance/page-c.pug", data)
	if pageB != pageC {
		t.Fatalf("`block append` and `append` rendered differently:\n%s\n%s", pageB, pageC)
	}
	const appended = "/vendor/three.js"
	if !strings.Contains(pageB, appended) {
		t.Fatalf("appended block content is missing from the rendered page: %s", pageB)
	}

	// `prepend head` and `block prepend head` both insert before the base
	// block body, in a real fixture pair under testdata/compiler.
	prependData := map[string]any{"Title": "Prepend"}
	wantPrepend := readGolden(t, fsys, "compiler/inheritance/page.pug")
	prepended, prependHTML := compileAndExecute(t, c, fsys, "compiler/inheritance/page.pug", prependData)
	if prependHTML != wantPrepend {
		t.Fatalf("prepended block rendered %q, want %q\n%s", prependHTML, wantPrepend, prepended)
	}
	_, blockPrependHTML := compileAndExecute(t, c, fsys, "compiler/inheritance/page-block.pug", prependData)
	if blockPrependHTML != prependHTML {
		t.Fatalf("`prepend` and `block prepend` rendered differently:\n%s\n%s", prependHTML, blockPrependHTML)
	}
	if strings.Index(prependHTML, "/prepended.js") > strings.Index(prependHTML, "/default.js") {
		t.Fatalf("prepended content is not emitted before the base block body: %s", prependHTML)
	}
	for _, tag := range []string{"<html", "<head", "<body"} {
		if n := strings.Count(prepended, tag); n != 1 {
			t.Errorf("prepend fixture emitted %d %q definitions, want 1\n%s", n, tag, prepended)
		}
	}
}

// TestCompilerWithDir proves WithDir scopes template names and relative
// include resolution to a subdirectory without changing diagnostics being
// source-located.
func TestCompilerWithDir(t *testing.T) {
	fsys := fixtureFS(t)
	rooted := jade.New(fsys)
	scoped := jade.New(fsys, jade.WithDir("v2/inheritance"))
	data := map[string]any{"Title": "Pets", "Pets": []string{"cat", "dog"}}

	for _, name := range []string{"page-a.pug", "sub-page.pug"} {
		want, err := compileFromFS(t, rooted, fsys, "v2/inheritance/"+name)
		if err != nil {
			t.Fatalf("compile %s from the filesystem root: %v", name, err)
		}
		source, err := fs.ReadFile(fsys, "v2/inheritance/"+name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		got, err := scoped.Compile(name, source)
		if err != nil {
			t.Fatalf("compile %s with WithDir: %v", name, err)
		}
		if got != want {
			t.Fatalf("WithDir output for %s differs from the root-relative compile\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
		}
		if html := executeTemplate(t, name, got, data); html != readGolden(t, fsys, "v2/inheritance/"+name) {
			t.Fatalf("WithDir rendered HTML mismatch for %s:\n%s", name, html)
		}
	}

	// A diagnostic from a scoped compile names the resolved path inside the
	// filesystem, so it still points at the file the caller must fix.
	overlay := fstest.MapFS{
		"views/pages/page.pug": {Data: []byte("extends layout\n")},
	}
	_, err := jade.New(overlay, jade.WithDir("views")).Compile("pages/page.pug", overlay["views/pages/page.pug"].Data)
	if err == nil {
		t.Fatal("expected a missing-extends diagnostic")
	}
	var diag *jade.Error
	if !errors.As(err, &diag) {
		t.Fatalf("diagnostic is not a *jade.Error: %v", err)
	}
	if want := "views/pages/page.pug"; diag.Name != want {
		t.Errorf("diagnostic Name = %q, want %q", diag.Name, want)
	}
	if diag.Line != 1 {
		t.Errorf("diagnostic Line = %d, want 1", diag.Line)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing extends error does not wrap fs.ErrNotExist: %v", err)
	}
}

// TestCompilerHasNoPageMarker covers decision-11: every .pug file is an
// ordinary template and the caller decides what to render. A layout compiles
// and renders on its own, an include partial renders on its own, and the same
// layout is also used by an extending page. The compiler needs no marker,
// option or metadata to tell them apart.
func TestCompilerHasNoPageMarker(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)
	data := map[string]any{"Title": "Pets", "Pets": []string{"cat", "dog"}}

	layout, layoutHTML := compileAndExecute(t, c, fsys, "v2/inheritance/layout.pug", data)
	const wantLayout = `<html><head><title>My Site - Pets</title><script src="/jquery.js"></script></head>` +
		`<body><div id="footer"><p>some footer content</p></div></body></html>`
	if layoutHTML != wantLayout {
		t.Fatalf("standalone layout rendered %q, want %q", layoutHTML, wantLayout)
	}
	if n := strings.Count(layout, "<html"); n != 1 {
		t.Fatalf("standalone layout emitted %d <html> definitions:\n%s", n, layout)
	}

	_, footHTML := compileAndExecute(t, c, fsys, "v2/includes/inc/foot.pug", nil)
	const wantFoot = `<footer id="footer"><p>Copyright (c) foobar</p></footer>`
	if footHTML != wantFoot {
		t.Fatalf("standalone include partial rendered %q, want %q", footHTML, wantFoot)
	}

	// The same layout file, now used as the base of an extending page.
	page, pageHTML := compileAndExecute(t, c, fsys, "v2/inheritance/page-a.pug", data)
	if pageHTML == layoutHTML {
		t.Fatal("extending page rendered the unmodified layout")
	}
	if !strings.Contains(pageHTML, `<h1>Pets</h1>`) {
		t.Fatalf("extending page did not override the content block:\n%s", page)
	}
	if n := strings.Count(page, "<html"); n != 1 {
		t.Fatalf("extending page emitted %d <html> definitions:\n%s", n, page)
	}
}

// TestPreprocessCompatibility covers decision-3 and AC4: the package-level
// Preprocess keeps working for callers without an FS, its output matches
// Parse, and both it and the Compiler method satisfy the preprocessor shape.
func TestPreprocessCompatibility(t *testing.T) {
	root := fixtureRoot(t)
	fsys := fixtureFS(t)
	c := jade.New(fsys)

	// Both function shapes must be assignable to the adapter type.
	var packagePreprocessor preprocessor = jade.Preprocess
	var compilerPreprocessor preprocessor = c.Preprocess

	name := "v1/text.pug"
	source, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	wantEmitted, err := jade.Parse(name, source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	gotEmitted, err := packagePreprocessor(name, source)
	if err != nil {
		t.Fatalf("package Preprocess: %v", err)
	}
	if gotEmitted != wantEmitted {
		t.Fatalf("package Preprocess output differs from Parse:\n--- preprocess ---\n%s\n--- parse ---\n%s", gotEmitted, wantEmitted)
	}
	data := map[string]any{"Name": "Ada", "Email": "ada@example.com"}
	if html := executeTemplate(t, name, gotEmitted, data); html != readGolden(t, fsys, name) {
		t.Fatalf("package Preprocess rendered HTML mismatch:\n%s", html)
	}

	// The compiler method and Compile are the same pipeline.
	compiled, err := compilerPreprocessor("includes/page.pug", []byte("div\n  include widget\n  include only-jade\n"))
	if err != nil {
		t.Fatalf("compiler Preprocess: %v", err)
	}
	direct, err := c.Compile("includes/page.pug", []byte("div\n  include widget\n  include only-jade\n"))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if compiled != direct {
		t.Fatalf("Compiler.Preprocess output differs from Compile:\n--- preprocess ---\n%s\n--- compile ---\n%s", compiled, direct)
	}
	if html := executeTemplate(t, "includes/page.pug", compiled, nil); html != `<div><p>pug widget</p><p>jade only</p></div>` {
		t.Fatalf("compiler Preprocess rendered HTML mismatch: %s", html)
	}

	// A package-level caller that does use a relative include keeps resolving
	// through the OS filesystem via ReadFunc, as Parse always has.
	includesName := filepath.Join(root, "v1", "includes.pug")
	includesSource, err := os.ReadFile(includesName)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	includesEmitted, err := packagePreprocessor(includesName, includesSource)
	if err != nil {
		t.Fatalf("package Preprocess with includes: %v", err)
	}
	if html := executeTemplate(t, includesName, includesEmitted, nil); html != readGolden(t, fsys, "v1/includes.pug") {
		t.Fatalf("package Preprocess rendered include HTML mismatch:\n%s", html)
	}

	// A nil filesystem is documented to fall back to the OS, so a compiler can
	// stand in for the package-level API without a caller-supplied FS.
	nilFS, err := jade.New(nil).Compile(includesName, includesSource)
	if err != nil {
		t.Fatalf("Compile with a nil filesystem: %v", err)
	}
	if nilFS != includesEmitted {
		t.Fatalf("nil-filesystem compile differs from package Preprocess:\n--- compiler ---\n%s\n--- preprocess ---\n%s", nilFS, includesEmitted)
	}
}

// TestLegacyFileSystemAPI keeps ParseWithFileSystem and
// ParseFileFromFileSystem working through the io/fs-based include pipeline.
func TestLegacyFileSystemAPI(t *testing.T) {
	fsys := fixtureFS(t)
	hfs := http.FS(fsys)
	source, err := fs.ReadFile(fsys, "includes/page.pug")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	emitted, err := jade.ParseWithFileSystem("includes/page.pug", source, hfs)
	if err != nil {
		t.Fatalf("ParseWithFileSystem: %v", err)
	}
	const want = `<div><p>pug widget</p><p>jade only</p></div>`
	if html := executeTemplate(t, "includes/page.pug", emitted, nil); html != want {
		t.Fatalf("ParseWithFileSystem rendered %q, want %q", html, want)
	}

	emitted, err = jade.ParseFileFromFileSystem("includes/page.pug", hfs)
	if err != nil {
		t.Fatalf("ParseFileFromFileSystem: %v", err)
	}
	if html := executeTemplate(t, "includes/page.pug", emitted, nil); html != want {
		t.Fatalf("ParseFileFromFileSystem rendered %q, want %q", html, want)
	}
}

// TestCompilerConcurrentUse proves a Compiler holds no per-compile state: the
// same value can compile different templates concurrently and always produces
// the same source. Run under -race.
func TestCompilerConcurrentUse(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)
	data := map[string]any{"Title": "Pets", "Pets": []string{"cat", "dog"}}

	want, err := compileFromFS(t, c, fsys, "v2/inheritance/page-a.pug")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if html := executeTemplate(t, "page-a.pug", want, data); html != readGolden(t, fsys, "v2/inheritance/page-a.html") {
		t.Fatalf("rendered HTML mismatch:\n%s", html)
	}

	var wg sync.WaitGroup
	results := make([]string, 8)
	errs := make([]error, 8)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = compileFromFS(t, c, fsys, "v2/inheritance/page-a.pug")
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent compile %d: %v", i, err)
		}
		if results[i] != want {
			t.Fatalf("concurrent compile %d produced different source", i)
		}
	}
}
