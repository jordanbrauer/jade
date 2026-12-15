package jade_test

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// The upstream v1/v2 fixtures are executable: each .pug/.jade source is
// compiled, the emitted source is parsed by html/template, the template is
// executed with fixture data, and the rendered HTML is compared with the
// neighbouring .html golden. Partials are compiled and executed through the
// entry template that includes or extends them.
//
// Run the fixture suite with:
//
//	go test -run Fixtures .
//
// Add -update to rewrite the .html goldens after an intentional change.

var updateFixtures = flag.Bool("update", false, "rewrite testdata fixture .html goldens")

type fixtureUser struct {
	Name  string
	Email string
	Kind  string
	Class string
}

type fixturePet struct {
	Name string
	Age  int
}

type fixtureItem struct {
	Title       string
	Description string
	Link        string
}

// upstreamFixture describes one executable fixture. partialOf is set for a
// file that is only meaningful inside another template (an include); that
// entry template proves the partial compiles and renders.
type fixtureVariant struct {
	suffix string // appended to the golden name, e.g. ".else-if"
	data   any
}

type upstreamFixture struct {
	path        string // slash-separated path relative to testdata/
	data        any
	variants    []fixtureVariant
	partialOf   string
	partialWrap string // source that binds the include's variables and includes the partial
	partialWant string // exact output the wrapper-rendered partial must produce
	wantEmitted []string
	notEmitted  []string
}

func eachUsers() []fixtureUser {
	return []fixtureUser{
		{Name: "Ada", Email: "ada@example.com", Kind: "ferret", Class: "user-ada"},
		{Name: "Grace", Email: "grace@example.com", Kind: "cat", Class: "user-grace"},
	}
}

// upstreamFixtures is the executable manifest for testdata/v1 and testdata/v2.
// It is the source of truth for fixture data and partial relationships; the
// coverage test fails if a fixture is added or removed without updating it.
var upstreamFixtures = []upstreamFixture{
	{
		path: "v1/attributes.pug",
		data: map[string]any{"Name": "Ada", "Class": "user user-ada"},
	},
	{
		path: "v1/code.pug",
		data: map[string]any{
			"Title":    "Things",
			"Subtitle": "Really long list of words",
			"Users":    eachUsers(),
		},
	},
	{
		path: "v1/dynamicscript.pug",
		data: map[string]any{"UsersJSON": template.JS(`[{"name":"Ada"}]`)},
	},
	{
		path: "v1/each.pug",
		data: map[string]any{"Users": eachUsers()},
	},
	{
		// .jade is the compatibility alias for the same canonical .pug source.
		path: "v1/each.jade",
		data: map[string]any{"Users": eachUsers()},
	},
	{
		path: "v1/extend-layout.pug",
		data: map[string]any{"Title": "Pets"},
	},
	{
		path: "v1/extend.pug",
		data: map[string]any{
			"Title": "Pets",
			"Pets":  []fixturePet{{Name: "cat", Age: 3}, {Name: "dog", Age: 5}},
		},
	},
	{
		path: "v1/form.pug",
		data: map[string]any{"User": map[string]any{
			"Name":     "Ada",
			"Email":    "ada@example.com",
			"City":     "Victoria",
			"Province": "BC",
		}},
	},
	{
		path: "v1/includes.pug",
	},
	{
		path: "v1/includes/foot.pug",
	},
	{
		path: "v1/includes/head.pug",
	},
	{
		path: "v1/includes/scripts.pug",
	},
	{
		path: "v1/layout.pug",
	},
	{
		path: "v1/mixins.pug",
		data: map[string]any{"User": map[string]any{
			"Name": "Ada",
			"Pets": []string{"cat", "dog"},
		}},
	},
	{
		path: "v1/mixins/dialog.pug",
	},
	{
		path: "v1/mixins/profile.pug",
	},
	{
		path: "v1/pet.pug",
		// `pet` is the include's loop variable, so the partial only has a
		// meaning inside extend.pug. The wrapper executes it directly as well.
		partialOf:   "v1/extend.pug",
		partialWrap: "each pet in Pets\n  include pet",
		partialWant: `<div class="pet"><h2>cat</h2><p>cat is <em>3</em> year(s) old.</p></div><div class="pet"><h2>dog</h2><p>dog is <em>5</em> year(s) old.</p></div>`,
		data: map[string]any{
			"Pets": []fixturePet{{Name: "cat", Age: 3}, {Name: "dog", Age: 5}},
		},
	},
	{
		path: "v1/rss.pug",
		data: map[string]any{
			"XMLDecl": template.HTML(`<?xml version="1.0" encoding="utf-8"?>`),
			"Items": []fixtureItem{
				{Title: "First", Description: "One", Link: "https://example.com/1"},
				{Title: "Second", Description: "Two", Link: "https://example.com/2"},
			}},
	},
	{
		path: "v1/text.pug",
		data: map[string]any{"Name": "Ada", "Email": "ada@example.com"},
	},
	{
		path: "v1/whitespace.pug",
		data: map[string]any{
			"Title": "Some JavaScript",
			"JS":    template.HTML("<script></script>"),
		},
	},
	{
		path: "v2/attributes.pug",
		data: map[string]any{
			"Href":        "/pug-test.html",
			"ButtonClass": "btn btn-info",
			"Style":       "color:red",
			"Classes":     "foo bar",
			"ActiveClass": "active",
			"AboutClass":  "",
		},
	},
	{
		path: "v2/code.pug",
		data: map[string]any{
			"Items":     []string{"Uno", "Dos"},
			"Groups":    [][]string{{"a", "b"}, {"c"}},
			"Escaped":   "This code is <escaped>!",
			"Unescaped": template.HTML("This code is <strong>not</strong> escaped!"),
		},
	},
	{
		path: "v2/comments.pug",
		// html/template strips HTML comments from the executed output, so the
		// emitted source is checked separately for the buffered/unbuffered
		// comment distinction.
		wantEmitted: []string{
			"just some paragraphs",
			"Comments for your HTML readers.",
		},
		notEmitted: []string{"Comments for your template writers."},
	},
	{
		path: "v2/conditionals.pug",
		data: map[string]any{
			"User": map[string]any{
				"Description": "foo bar baz",
				"Name":        "zxc",
				"IsAnonymous": false,
			},
			"Authorised": false,
		},
		variants: []fixtureVariant{
			{
				suffix: ".else-if",
				data: map[string]any{
					"User": map[string]any{
						"Description": "",
						"Name":        "zxc",
						"IsAnonymous": false,
					},
					"Authorised": true,
				},
			},
			{
				suffix: ".else",
				data: map[string]any{
					"User": map[string]any{
						"Description": "",
						"Name":        "zxc",
						"IsAnonymous": false,
					},
					"Authorised": false,
				},
			},
		},
	},
	{
		path: "v2/doctype.pug",
	},
	{
		path: "v2/includes/inc/foot.pug",
	},
	{
		path: "v2/includes/inc/head.pug",
	},
	{
		path: "v2/includes/index-a.pug",
	},
	{
		path: "v2/includes/index.pug",
	},
	{
		path: "v2/inheritance/layout-b.pug",
	},
	{
		path: "v2/inheritance/layout.pug",
		data: map[string]any{"Title": "Pets"},
	},
	{
		path: "v2/inheritance/page-a.pug",
		data: map[string]any{"Title": "Pets", "Pets": []string{"cat", "dog"}},
	},
	{
		path: "v2/inheritance/page-b.pug",
	},
	{
		path: "v2/inheritance/page-c.pug",
	},
	{
		path: "v2/inheritance/pet.pug",
		// `petName` is page-a's loop variable. The wrapper executes it directly.
		partialOf:   "v2/inheritance/page-a.pug",
		partialWrap: "each petName in Pets\n  include pet.pug",
		partialWant: "<p>cat</p><p>dog</p>",
		data:        map[string]any{"Pets": []string{"cat", "dog"}},
	},
	{
		path: "v2/inheritance/sub-layout.pug",
		data: map[string]any{"Title": "Pets"},
	},
	{
		path: "v2/inheritance/sub-page.pug",
		data: map[string]any{"Title": "Pets"},
	},
	{
		path: "v2/interpolation.pug",
		data: map[string]any{
			"Title":  "On Dogs: Man's Best Friend",
			"Author": "enlore",
			"Great":  "<span>escape!</span>",
			"Upper":  "NOT MY INSIDE VOICE",
			"Risky":  template.HTML("<em>Some of the girls are wearing my mother's clothing.</em>"),
		},
	},
	{
		path: "v2/iteration.pug",
		data: map[string]any{
			"Ints":    []int{1, 2, 3, 4, 5},
			"Strings": []string{"zero", "one", "two"},
			"Map":     map[int]string{1: "one"},
			"Groups":  [][]string{{"one", "two"}, {"three"}},
			"Empty":   []string{},
		},
	},
	{
		path: "v2/mixins.pug",
		data: map[string]any{"Class": "btn"},
	},
	{
		path: "v2/plain-text.pug",
	},
	{
		path: "v2/tags.pug",
	},
	{
		path: "v2/tags.jade",
	},
}

// unsupportedFixture is a construct outside the supported matrix, or malformed
// input. Compilation must fail with a real, source-located diagnostic instead
// of emitting a template that renders the wrong HTML. TestUnsupportedFixtures
// asserts the Pug file, line, column and message of the *jade.Error.
// wantFile defaults to path; set it when the diagnostic is raised in an
// included or extended file rather than in the entry template.
//
// feature names the exact PLAN.md §4.4 matrix row for a deferred/rejected
// construct and task names the deferred task that row links (m-6, or m-7 for
// Lua L2/L3). Malformed input and
// include resolution failures leave both empty; TestSupportMatrixCoverage
// keeps the deferred/rejected pairs complete and honest.
type unsupportedFixture struct {
	path     string
	wantFile string
	wantErr  string
	wantLine int
	xmlMode  bool // compile with jade.WithOutputMode(jade.OutputXML)
	feature  string
	task     string
}

var unsupportedFixtures = []unsupportedFixture{
	{path: "unsupported/while.pug", wantErr: "while is not supported", wantLine: 2, feature: featureWhile, task: "TASK-22"},
	{path: "unsupported/attr-spread-non-map.pug", wantErr: "&attributes expects a map", wantLine: 1},
	{path: "unsupported/mixin-block-outside.pug", wantErr: "block can only be used inside a mixin definition", wantLine: 2},
	{path: "unsupported/go-filter.pug", wantErr: ":go filter is not supported", wantLine: 1, feature: featureGoFilter, task: "TASK-16"},
	{path: "unsupported/filter-unknown.pug", wantErr: "unknown filter :bogus", wantLine: 2},
	{path: "unsupported/unbuffered-code.pug", wantErr: "unbuffered code is not supported", wantLine: 1, feature: featureUnbuffered, task: "TASK-13"},
	{path: "unsupported/doctype-xml-html-mode.pug", wantErr: "doctype xml requires XML output mode", wantLine: 1},
	{path: "unsupported/doctype-xml-args.pug", wantErr: "doctype xml does not accept arguments", wantLine: 1, xmlMode: true},
	{path: "unsupported/xml-script-element.pug", wantErr: `element "script" is not supported in XML output mode`, wantLine: 3, xmlMode: true},
	{path: "unsupported/xml-style-element.pug", wantErr: `element "style" is not supported in XML output mode`, wantLine: 3, xmlMode: true},
	{path: "unsupported/xml-filter.pug", wantErr: "filters are not supported in XML output mode", wantLine: 3, xmlMode: true},
	{path: "unsupported/xml-attr-spread.pug", wantErr: "&attributes is not supported in XML output mode", wantLine: 2, xmlMode: true},
	{path: "unsupported/xml-title-nested.pug", wantErr: "nested element <b> inside <title> is not supported in XML output mode", wantLine: 4, xmlMode: true},
	{path: "unsupported/xml-title-raw.pug", wantErr: "raw XML markup or comment inside <title> is not supported in XML output mode", wantLine: 4, xmlMode: true},
	{path: "unsupported/xml-invalid-attr.pug", wantErr: `attribute "@click" is not a valid XML attribute name`, wantLine: 2, xmlMode: true},
	{path: "unsupported/xml-invalid-element.pug", wantErr: `element "_ok" is not a valid XML element name`, wantLine: 2, xmlMode: true},
	{path: "unsupported/escaped-interpolation-unterminated.pug", wantErr: "unterminated escaped interpolation", wantLine: 1},
	{path: "unsupported/escaped-interpolation-attr-unterminated.pug", wantErr: "unterminated escaped interpolation", wantLine: 1},
	{path: "unsupported/attr-interpolation-unterminated.pug", wantErr: "unterminated attribute-value interpolation", wantLine: 1},
	{path: "unsupported/attr-interpolation-empty.pug", wantErr: "attribute-value interpolation (#{...}) is missing an expression", wantLine: 1},
	{path: "unsupported/attr-interpolation-invalid-expression.pug", wantErr: "not a supported Go expression", wantLine: 1},
	{path: "unsupported/mixin-undeclared.pug", wantErr: `mixin "not-declared" must be declared before use`, wantLine: 1},
	{path: "unsupported/missing-include.pug", wantErr: `include "missing-include-target": no`, wantLine: 2},
	{path: "unsupported/include-extension.pug", wantErr: `file extension ".json" is not supported`, wantLine: 2},
	// Malformed indentation: a dedent must return to an enclosing level, and a
	// single line may not mix tabs and spaces.
	{path: "unsupported/indent-dedent.pug", wantErr: "inconsistent indentation", wantLine: 3},
	{path: "unsupported/indent-mixed.pug", wantErr: "line mixes tabs and spaces", wantLine: 2},
	// Malformed expressions are rejected instead of being emitted verbatim.
	{path: "unsupported/malformed-each.pug", wantErr: "malformed each", wantLine: 2},
	{path: "unsupported/empty-code.pug", wantErr: "buffered code is missing an expression", wantLine: 2},
	{path: "unsupported/empty-interpolation.pug", wantErr: "buffered code is missing an expression", wantLine: 1},
	// Include and extends cycles are reported at the include statement that
	// closes the cycle, in the file that contains it.
	{path: "unsupported/cycle-a.pug", wantFile: "unsupported/cycle-b.pug", wantErr: "include cycle", wantLine: 2},
	{path: "unsupported/cycle-b.pug", wantFile: "unsupported/cycle-a.pug", wantErr: "include cycle", wantLine: 2},
	{path: "unsupported/cycle-page.pug", wantFile: "unsupported/cycle-layout.pug", wantErr: "extends cycle", wantLine: 1},
	{path: "unsupported/cycle-layout.pug", wantFile: "unsupported/cycle-page.pug", wantErr: "extends cycle", wantLine: 1},
}

func fixtureRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source file")
	}
	return filepath.Join(filepath.Dir(file), "testdata")
}

// TestUpstreamFixtures compiles, parses and executes every ported v1/v2
// fixture, then compares the rendered HTML with its .html golden.
func TestUpstreamFixtures(t *testing.T) {
	root := fixtureRoot(t)
	for _, tc := range upstreamFixtures {
		tc := tc
		t.Run(strings.ReplaceAll(tc.path, "/", "_"), func(t *testing.T) {
			if tc.partialOf != "" {
				// The partial is a real include fixture: compile it through a
				// wrapper that binds the loop variable the include expects,
				// then parse, execute and assert its output. The coverage test
				// also proves the upstream entry template includes it.
				runPartialFixture(t, root, tc)
				return
			}
			runExecutableFixture(t, root, tc, "", tc.data)
			for _, variant := range tc.variants {
				variant := variant
				t.Run(strings.TrimPrefix(variant.suffix, "."), func(t *testing.T) {
					runExecutableFixture(t, root, tc, variant.suffix, variant.data)
				})
			}
		})
	}
}

// runPartialFixture compiles a partial through a small wrapper that binds the
// loop variable the partial expects, then parses, executes and asserts the
// rendered fragment. The partial itself remains a real file on disk.
func runPartialFixture(t *testing.T, root string, tc upstreamFixture) {
	t.Helper()
	if tc.partialWrap == "" || tc.partialWant == "" {
		t.Fatalf("partial fixture %s needs partialWrap and partialWant", tc.path)
	}
	name := filepath.Join(filepath.Dir(filepath.Join(root, filepath.FromSlash(tc.path))), "_partial_wrapper.pug")
	emitted, err := jade.Parse(name, []byte(tc.partialWrap))
	if err != nil {
		t.Fatalf("jade.Parse partial wrapper for %s: %v", tc.path, err)
	}
	tpl, err := template.New(tc.path).Funcs(jade.RuntimeFuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted partial source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, tc.data); err != nil {
		t.Fatalf("execute partial template: %v\n%s", err, emitted)
	}
	if got := out.String(); got != tc.partialWant {
		t.Fatalf("rendered partial mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", got, tc.partialWant, emitted)
	}
}

func runExecutableFixture(t *testing.T, root string, tc upstreamFixture, suffix string, data any) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(tc.path))
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	emitted, err := jade.Parse(file, source)
	if err != nil {
		t.Fatalf("jade.Parse(%s): %v", tc.path, err)
	}
	if commentedRange.MatchString(emitted) {
		t.Fatalf("emitted source still comments out a range declaration:\n%s", emitted)
	}
	if strings.Contains(emitted, "{{ Error ") {
		t.Fatalf("emitted source contains a compiler error fallback:\n%s", emitted)
	}
	for _, fragment := range tc.wantEmitted {
		if !strings.Contains(emitted, fragment) {
			t.Errorf("emitted source is missing %q\n%s", fragment, emitted)
		}
	}
	for _, fragment := range tc.notEmitted {
		if strings.Contains(emitted, fragment) {
			t.Errorf("emitted source unexpectedly contains %q\n%s", fragment, emitted)
		}
	}

	tpl, err := template.New(tc.path).Funcs(jade.RuntimeFuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute emitted template: %v\n%s", err, emitted)
	}

	golden := strings.TrimSuffix(file, filepath.Ext(file)) + suffix + ".html"
	if *updateFixtures {
		if err := os.WriteFile(golden, []byte(out.String()+"\n"), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read expected HTML (run go test -run TestUpstreamFixtures -update): %v", err)
	}
	if got, want := out.String(), strings.TrimSuffix(string(want), "\n"); got != want {
		t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", got, want, emitted)
	}
}

// TestFixturesCoverage keeps the manifest honest: every v1/v2 fixture is
// either executed or declared as a partial of an executed fixture, and every
// manifest entry exists on disk.
func TestFixturesCoverage(t *testing.T) {
	root := fixtureRoot(t)
	entries := map[string]bool{}
	partials := map[string]string{}
	for _, tc := range upstreamFixtures {
		if tc.partialOf != "" {
			partials[tc.path] = tc.partialOf
		} else {
			entries[tc.path] = true
		}
	}
	for _, tc := range upstreamFixtures {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(tc.path))); err != nil {
			t.Errorf("manifest entry %s: %v", tc.path, err)
		}
	}
	for partial, entry := range partials {
		if !entries[entry] {
			t.Errorf("partial %s names entry %s, which is not an executable fixture", partial, entry)
			continue
		}
		entrySource, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(entry)))
		if err != nil {
			t.Errorf("read partial entry %s: %v", entry, err)
			continue
		}
		base := strings.TrimSuffix(filepath.Base(partial), filepath.Ext(partial))
		if !strings.Contains(string(entrySource), "include "+base) && !strings.Contains(string(entrySource), "extends "+base) {
			t.Errorf("partial %s is not included or extended by %s", partial, entry)
		}
	}

	var found []string
	for _, dir := range []string{"v1", "v2"} {
		err := filepath.Walk(filepath.Join(root, dir), func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			switch filepath.Ext(path) {
			case ".pug", ".jade":
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				found = append(found, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}
	sort.Strings(found)
	for _, path := range found {
		if !entries[path] && partials[path] == "" {
			t.Errorf("fixture %s is not in the executable manifest", path)
		}
	}
	if len(found) != len(entries)+len(partials) {
		t.Errorf("found %d fixtures but manifest has %d entries and %d partials", len(found), len(entries), len(partials))
	}

	unsupported := map[string]bool{}
	for _, tc := range unsupportedFixtures {
		unsupported[tc.path] = true
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(tc.path))); err != nil {
			t.Errorf("unsupported manifest entry %s: %v", tc.path, err)
		}
	}
	var foundUnsupported []string
	err := filepath.Walk(filepath.Join(root, "unsupported"), func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".pug" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		foundUnsupported = append(foundUnsupported, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk unsupported: %v", err)
	}
	for _, path := range foundUnsupported {
		if !unsupported[path] {
			t.Errorf("unsupported fixture %s is not in the unsupported manifest", path)
		}
	}
	if len(foundUnsupported) != len(unsupported) {
		t.Errorf("found %d unsupported fixtures but manifest has %d", len(foundUnsupported), len(unsupported))
	}
}

// TestUnsupportedFixtures proves unsupported constructs and malformed input
// fail with a real, source-located diagnostic (file, line, column and message)
// instead of silently emitting wrong output, and that a failed compile returns
// no template source at all.
func TestUnsupportedFixtures(t *testing.T) {
	root := fixtureRoot(t)
	for _, tc := range unsupportedFixtures {
		tc := tc
		t.Run(strings.TrimSuffix(filepath.Base(tc.path), ".pug"), func(t *testing.T) {
			file := filepath.Join(root, filepath.FromSlash(tc.path))
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			var emitted string
			if tc.xmlMode {
				emitted, err = jade.New(nil, jade.WithOutputMode(jade.OutputXML)).Compile(file, source)
			} else {
				emitted, err = jade.Parse(file, source)
			}
			if err == nil {
				t.Fatalf("expected a diagnostic, got none; emitted:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compilation returned emitted source:\n%s", emitted)
			}

			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("diagnostic is not a *jade.Error: %T %v", err, err)
			}
			wantFile := tc.wantFile
			if wantFile == "" {
				wantFile = tc.path
			}
			wantPath := filepath.Join(root, filepath.FromSlash(wantFile))
			if diag.Name != wantPath {
				t.Errorf("diagnostic file = %q, want %q", diag.Name, wantPath)
			}
			if diag.Line != tc.wantLine {
				t.Errorf("diagnostic line = %d, want %d (%v)", diag.Line, tc.wantLine, err)
			}
			if diag.Col < 1 {
				t.Errorf("diagnostic has no column: %v", err)
			}
			if !strings.Contains(diag.Msg, tc.wantErr) {
				t.Errorf("diagnostic %q does not contain %q", diag.Msg, tc.wantErr)
			}
			// Callers see the same location in the rendered error text.
			if want := fmt.Sprintf("%s:%d:", wantPath, tc.wantLine); !strings.Contains(err.Error(), want) {
				t.Errorf("diagnostic %q does not report %q", err, want)
			}
		})
	}
}
