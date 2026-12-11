package jade_test

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// commentedRange matches the pre-fix emission, which wrote the loop variables
// into a template comment and never declared them.
var commentedRange = regexp.MustCompile(`\{\{/\*[^*]*\*/\}\}\{\{ range`)

// eachUser is part of the view model shared by the executable each/range
// fixtures under testdata/each/.
type eachUser struct {
	Name  string
	Email string
}

// eachFixtureDir locates testdata/each relative to this test file. The legacy
// golden-text harness changes the process working directory, so the executable
// fixtures must not rely on it.
func eachFixtureDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source file")
	}
	return filepath.Join(filepath.Dir(file), "testdata", "each")
}

func eachFixtureData() map[string]any {
	return map[string]any{
		"Items":  []string{"alpha", "beta"},
		"Users":  []eachUser{{Name: "Ada", Email: "ada@example.com"}, {Name: "Grace", Email: "grace@example.com"}},
		"Groups": [][]string{{"one", "two"}, {"three"}},
		"Empty":  []string{},
		"Name":   "root",
		"Show":   true,
		"Hidden": false,
	}
}

// TestEachFixtures compiles every .pug fixture under testdata/each/, parses the
// emitted source with html/template, executes it with eachFixtureData and
// compares the HTML with the neighbouring .html file.
func TestEachFixtures(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(eachFixtureDir(t), "*.pug"))
	if err != nil {
		t.Fatalf("glob fixtures: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no each fixtures found under testdata/each")
	}

	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".pug")
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			emitted, err := jade.Parse(file, source)
			if err != nil {
				t.Fatalf("jade.Parse(%s): %v", file, err)
			}
			if commentedRange.MatchString(emitted) {
				t.Fatalf("emitted source still comments out a range declaration:\n%s", emitted)
			}

			tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Parse(emitted)
			if err != nil {
				t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
			}
			var out bytes.Buffer
			if err := tpl.Execute(&out, eachFixtureData()); err != nil {
				t.Fatalf("execute emitted template: %v\n%s", err, emitted)
			}

			wantFile := strings.TrimSuffix(file, ".pug") + ".html"
			want, err := os.ReadFile(wantFile)
			if err != nil {
				t.Fatalf("read expected HTML: %v", err)
			}
			if got, want := out.String(), strings.TrimSuffix(string(want), "\n"); got != want {
				t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", got, want, emitted)
			}
		})
	}
}

// TestEachEmission pins the exact range declarations and body rewrites so a
// regression cannot be hidden behind a matching text golden.
func TestEachEmission(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "single-variable",
			source: "ul\n  each val in .Items\n    li= val",
			want:   `<ul>{{ range $val := .Items }}<li>{{ $val }}</li>{{ end }}</ul>`,
		},
		{
			name:   "key-and-value",
			source: "ul\n  each val, key in .Items\n    li= key",
			want:   `<ul>{{ range $key, $val := .Items }}<li>{{ $key }}</li>{{ end }}</ul>`,
		},
		{
			// Pug reuses the name "val"; the nested loop must still declare a
			// distinct Go template variable for it.
			name:   "nested-shadowed",
			source: "ul\n  each val in .Groups\n    li\n      each val in val\n        span= val",
			want:   `<ul>{{ range $val := .Groups }}<li>{{ range $val1 := $val }}<span>{{ $val1 }}</span>{{ end }}</li>{{ end }}</ul>`,
		},
		{
			name:   "each-else",
			source: "ul\n  each val in .Empty\n    li= val\n  else\n    li none",
			want:   `<ul>{{ range $val := .Empty }}<li>{{ $val }}</li>{{ else }}<li>none</li>{{ end }}</ul>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse(tc.name, []byte(tc.source))
			if err != nil {
				t.Fatalf("jade.Parse: %v", err)
			}
			if emitted != tc.want {
				t.Fatalf("emitted source mismatch\n--- got ---\n%s\n--- want ---\n%s", emitted, tc.want)
			}
		})
	}
}

// TestEachReferenceRewriting proves the binding pass is string-, comment- and
// selector-aware: only identifiers that resolve to a loop variable change.
func TestEachReferenceRewriting(t *testing.T) {
	file := filepath.Join(eachFixtureDir(t), "references.pug")
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	emitted, err := jade.Parse(file, source)
	if err != nil {
		t.Fatalf("jade.Parse: %v", err)
	}

	want := []string{
		// Pug comments are emitted verbatim; the loop variable name inside
		// them is not a reference.
		"<!-- val must stay val inside this comment -->",
		"<!-- val must stay val inside this comment too -->",
		// A string literal in the expression keeps its text; the references
		// around it are bound.
		`printf "val=%s %s" $val $val`,
		// Selector field names and explicit root/`$` references are untouched.
		"{{ $Name.Name }}",
		"{{ $.Name }}",
	}
	for _, fragment := range want {
		if !strings.Contains(emitted, fragment) {
			t.Errorf("emitted source is missing %q\n%s", fragment, emitted)
		}
	}

	notWant := []string{
		`"$val`,      // string literal rewritten
		"{{ $Name.$", // selector field rewritten
		"$.$",        // root selector rewritten
	}
	for _, fragment := range notWant {
		if strings.Contains(emitted, fragment) {
			t.Errorf("emitted source contains rewritten %q\n%s", fragment, emitted)
		}
	}
}
