package jade_test

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// bUser exercises selector and method-call translation in dialect B.
type bUser struct {
	Name  string
	Email string
}

func (u bUser) Greeting(prefix string) string { return prefix + ", " + u.Name }

// bDialectFuncs are the application funcs a B template can call by name. In a
// consumer these would come from the view engine, merged after RuntimeFuncMap.
func bDialectFuncs() template.FuncMap {
	return template.FuncMap{"Upper": strings.ToUpper}
}

func bFixtureData() map[string]any {
	return map[string]any{
		"Title":    "Jade",
		"Count":    5,
		"Price":    1.5,
		"Greeting": "Hello",
		"User":     bUser{Name: "Ada", Email: "ada@example.com"},
		"Users":    []bUser{{Name: "Ada", Email: "ada@example.com"}, {Name: "Grace", Email: "grace@example.com"}},
		"Items":    []string{"alpha", "beta", "gamma", "delta"},
		"Settings": map[string]string{"Theme": "dark", "Home": "/home"},
		"Enabled":  true,
		"Hidden":   false,
	}
}

// executeBDialect parses emitted B source with the documented RuntimeFuncMap
// and the application FuncMap, executes it, and returns the HTML.
func executeBDialect(t *testing.T, name, emitted string, data any) string {
	t.Helper()
	tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(bDialectFuncs()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted B source for %s is not valid html/template: %v\n%s", name, err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute %s: %v\n%s", name, err, emitted)
	}
	return out.String()
}

// compileAndExecuteB compiles a fixture in dialect B, parses the emitted
// source, executes it and compares the rendered HTML with its .html golden.
func compileAndExecuteB(t *testing.T, fsys fs.FS, c *jade.Compiler, name string, data any) (string, string) {
	t.Helper()
	emitted, err := compileFromFS(t, c, fsys, name)
	if err != nil {
		t.Fatalf("Compile(%s) in dialect B: %v", name, err)
	}
	return emitted, executeBDialect(t, name, emitted, data)
}

// TestDialectBFixtures is the B acceptance path: a real .pug fixture compiles
// with the explicitly selected dialect, the emitted source parses as
// html/template with RuntimeFuncMap, executes with fixture data, and matches
// its golden. The emitted-source assertions pin the translation itself so a
// matching golden cannot hide a rewrite.
func TestDialectBFixtures(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys, jade.WithDialect(jade.DialectB))

	cases := []struct {
		name  string
		wants []string
	}{
		{
			name: "b/expressions.pug",
			wants: []string{
				`{{ (add .Count 1) }}`,
				`{{ (add 2 (mul 3 4)) }}`,
				`{{ (mul ((add 2 3)) 4) }}`,
				`{{ (add (add .Greeting ", ") .User.Name) }}`,
				`{{ (and .Enabled (not .Hidden)) }}`,
				`{{ (ternary (gt .Count 4) "many" "few") }}`,
				`{{ .User.Name }}`,
				`{{ (Upper .User.Name) }}`,
				`{{ (.User.Greeting "Hello") }}`,
				`{{ (index .Items 0) }}`,
				`{{ (index .Users 0).Name }}`,
				`{{ (index (slice .Items 1 3) 0) }}`,
				`{{ (index .Settings "Theme") }}`,
				`{{ (len .Items) }}`,
				`{{ (or .Hidden .Enabled) }}`,
				`Hello {{ .User.Name }}!`,
				`href="{{ print (index .Settings "Home") }}"`,
				`title="{{ print (Upper .User.Name) }}"`,
				`data-note="Count + 1"`,
				`title="{{ print (ternary (gt .Count 2) "many" "few") }}"`,
				`@click="count += 1"`,
				`:class="open ? &#39;a&#39; : &#39;b&#39;"`,
				`class="alpha beta"`,
				`class="{{ print (print "alpha" " " .Greeting) }}"`,
				`class="{{ print (print .Greeting " " .User.Name) }}"`,
				`class="{{ print (print "foo" " " (add (add .Greeting " ") .User.Name)) }}"`,
				`href="C:\Users\jorb"`,
				`@click="re = /\d+/g"`,
				`{{ range $item := (slice .Items 1 3) }}`,
				`{{ range $i, $item := .Items }}`,
				`{{ $item }}`,
			},
		},
		{
			name: "b/control.pug",
			wants: []string{
				`{{ if (and (gt .Count 2) .Enabled) }}`,
				`{{ else if (eq .Count 2) }}`,
				`{{ if not .Hidden }}`,
				`{{ if (eq $item "alpha") }}`,
				`{{ $label := (Upper .Title) }}`,
			},
		},
		{
			// The included file inherits dialect B from the including template.
			name: "b/includes/page.pug",
			wants: []string{
				`{{ (add .Count 1) }}`,
				`{{ (add .Title "!") }}`,
			},
		},
		{
			// The extended layout and the child block both translate in B.
			name: "b/includes/page-extends.pug",
			wants: []string{
				`{{ (add .Title "!") }}`,
				`{{ (add .Count 1) }}`,
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(strings.ReplaceAll(tc.name, "/", "_"), func(t *testing.T) {
			emitted, rendered := compileAndExecuteB(t, fsys, c, tc.name, bFixtureData())
			for _, want := range tc.wants {
				if !strings.Contains(emitted, want) {
					t.Errorf("emitted B source is missing %q\n%s", want, emitted)
				}
			}
			if strings.Contains(emitted, "{{ Error ") {
				t.Fatalf("emitted B source contains compiler error text:\n%s", emitted)
			}

			golden := strings.TrimSuffix(tc.name, ".pug") + ".html"
			if *updateFixtures {
				path := filepath.Join(fixtureRoot(t), filepath.FromSlash(golden))
				if err := os.WriteFile(path, []byte(rendered+"\n"), 0o644); err != nil {
					t.Fatalf("write golden %s: %v", golden, err)
				}
			}
			if want := readGolden(t, fsys, golden); rendered != want {
				t.Fatalf("rendered B fixture mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", rendered, want, emitted)
			}
		})
	}
}

// TestDialectBUnescapedOutput proves dialect B uses the same decision-14
// marker as A: = stays escaped, != emits safeHTML in text, and unescaped
// attribute values remain attribute-context escaped.
func TestDialectBUnescapedOutput(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys, jade.WithDialect(jade.DialectB))
	data := map[string]any{"Markup": "<b>hi</b>", "Greeting": "Hello"}

	emitted, rendered := compileAndExecuteB(t, fsys, c, "b/trusted.pug", data)
	wantEmitted := []string{
		`<p id="escaped">{{ .Markup }}</p>`,
		`<p id="unescaped">{{ safeHTML (.Markup) }}</p>`,
		`title="{{ print .Markup }}"`,
		`data-unescaped="{{ safeHTML (.Markup) }}"`,
		// A merged duplicate attribute is one translated print expression; the
		// explicit != fragment marks the whole merged value trusted.
		`a="{{ safeHTML ((print .Markup " " .Greeting)) }}"`,
	}
	for _, want := range wantEmitted {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted B source is missing %q\n%s", want, emitted)
		}
	}
	wantRendered := []string{
		`<p id="escaped">&lt;b&gt;hi&lt;/b&gt;</p>`,
		`<p id="unescaped"><b>hi</b></p>`,
		`title="&lt;b&gt;hi&lt;/b&gt;"`,
		`data-unescaped="hi"`,
		`a="hi Hello"`,
	}
	for _, want := range wantRendered {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered B HTML is missing %q\n%s", want, rendered)
		}
	}
}

// TestDialectADefaultUnchanged proves selection is explicit and A output is
// byte-identical to the pre-B compiler path: Parse, ParseDialect(A) and a
// compiler with no dialect option all emit the A form, while the same source
// under B emits the translated form.
func TestDialectADefaultUnchanged(t *testing.T) {
	fsys := fixtureFS(t)
	source := []byte("p= Title\n")

	const wantA = `<p>{{ Title }}</p>`
	const wantB = `<p>{{ .Title }}</p>`

	a, err := jade.Parse("default.pug", source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if a != wantA {
		t.Fatalf("default Parse output = %q, want %q", a, wantA)
	}

	explicitA, err := jade.ParseDialect("default.pug", source, jade.DialectA)
	if err != nil {
		t.Fatalf("ParseDialect(A): %v", err)
	}
	if explicitA != a {
		t.Fatalf("ParseDialect(A) = %q, want %q", explicitA, a)
	}

	compilerA, err := jade.New(fsys).Compile("default.pug", source)
	if err != nil {
		t.Fatalf("Compile(A): %v", err)
	}
	if compilerA != a {
		t.Fatalf("compiler default output = %q, want unchanged A output %q", compilerA, a)
	}

	b, err := jade.ParseDialect("default.pug", source, jade.DialectB)
	if err != nil {
		t.Fatalf("ParseDialect(B): %v", err)
	}
	if b != wantB {
		t.Fatalf("ParseDialect(B) output = %q, want %q", b, wantB)
	}

	compilerB, err := jade.New(fsys, jade.WithDialect(jade.DialectB)).Compile("default.pug", source)
	if err != nil {
		t.Fatalf("Compile(B): %v", err)
	}
	if compilerB != b {
		t.Fatalf("compiler B output = %q, want %q", compilerB, b)
	}
	if compilerB == compilerA {
		t.Fatal("dialect B emitted the dialect A form; selection is not explicit")
	}
}

// TestDialectBDiagnostics proves unsupported B expressions fail with a
// source-located *jade.Error and return no template source. Index/slice are
// supported and covered by TestDialectBFixtures; closures, composites,
// statements and type assertions are diagnostics. Included and extended files
// keep their own name and line, so a B error in a widget is not blamed on the
// page that pulled it in.
func TestDialectBDiagnostics(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys, jade.WithDialect(jade.DialectB))

	cases := []struct {
		name     string
		wantName string // defaults to name
		wantLine int    // defaults to 1
		wantMsg  string
	}{
		{name: "b/unsupported-closure.pug", wantMsg: "closures (function literals) are not supported"},
		{name: "b/unsupported-composite.pug", wantMsg: "composite literals are not supported"},
		{name: "b/unsupported-statement.pug", wantMsg: "not a supported Go expression"},
		{name: "b/unsupported-type-assert.pug", wantMsg: "type assertions are not supported"},
		{name: "b/unsupported-selector.pug", wantMsg: "selector on a literal or predeclared value is not supported"},
		{
			name:     "b/unsupported-include.pug",
			wantName: "b/unsupported-widget.pug",
			wantLine: 2,
			wantMsg:  "composite literals are not supported",
		},
		{
			name:     "b/unsupported-extends-page.pug",
			wantName: "b/unsupported-layout.pug",
			wantLine: 3,
			wantMsg:  "composite literals are not supported",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(strings.ReplaceAll(tc.name, "/", "_"), func(t *testing.T) {
			wantName := tc.wantName
			if wantName == "" {
				wantName = tc.name
			}
			wantLine := tc.wantLine
			if wantLine == 0 {
				wantLine = 1
			}

			emitted, err := compileFromFS(t, c, fsys, tc.name)
			if err == nil {
				t.Fatalf("expected a B diagnostic for %s, got none; emitted:\n%s", tc.name, emitted)
			}
			if emitted != "" {
				t.Fatalf("failed B compile returned template source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("B diagnostic is not a *jade.Error: %T %v", err, err)
			}
			if diag.Name != wantName {
				t.Errorf("diagnostic Name = %q, want %q", diag.Name, wantName)
			}
			if diag.Line != wantLine {
				t.Errorf("diagnostic Line = %d, want %d (%v)", diag.Line, wantLine, err)
			}
			if diag.Col < 1 {
				t.Errorf("diagnostic has no column: %v", err)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic Msg = %q, want it to contain %q", diag.Msg, tc.wantMsg)
			}
			wantPrefix := fmt.Sprintf("%s:%d:", wantName, wantLine)
			if !strings.HasPrefix(err.Error(), wantPrefix) {
				t.Errorf("Error() = %q, want a %s prefix", err, wantPrefix)
			}
		})
	}
}

// TestDialectUnknown proves a dialect must be one the compiler implements.
func TestDialectUnknown(t *testing.T) {
	fsys := fixtureFS(t)
	_, err := jade.New(fsys, jade.WithDialect(jade.Dialect(42))).Compile("unknown.pug", []byte("p hi\n"))
	if err == nil {
		t.Fatal("unknown dialect compiled without an error")
	}
	var diag *jade.Error
	if !errors.As(err, &diag) {
		t.Fatalf("unknown dialect error is not a *jade.Error: %T %v", err, err)
	}
	if !strings.Contains(diag.Msg, "unknown expression dialect") {
		t.Fatalf("unknown dialect message = %q", diag.Msg)
	}
	if _, err := jade.ParseDialect("unknown.pug", []byte("p hi\n"), jade.Dialect(42)); err == nil {
		t.Fatal("ParseDialect accepted an unknown dialect")
	}
}

// TestRuntimeFuncMapExecution covers every documented RuntimeFuncMap helper
// through html/template execution, including the type errors that keep B on Go
// semantics instead of JavaScript coercion.
func TestRuntimeFuncMapExecution(t *testing.T) {
	cases := []struct {
		name    string
		source  string
		data    any
		want    string
		wantErr string
	}{
		{name: "add ints", source: `{{ add 2 3 }}`, want: "5"},
		{name: "add strings", source: `{{ add "a" "b" }}`, want: "ab"},
		{name: "add int64", source: `{{ add .A .B }}`, data: map[string]any{"A": int64(2), "B": int64(3)}, want: "5"},
		{name: "add mixed types", source: `{{ add .A 1 }}`, data: map[string]any{"A": int64(2)}, wantErr: "mismatched types"},
		{name: "sub", source: `{{ sub 5 3 }}`, want: "2"},
		{name: "mul float", source: `{{ mul 2.0 3.0 }}`, want: "6"},
		{name: "div truncates", source: `{{ div 5 2 }}`, want: "2"},
		{name: "div by zero", source: `{{ div .A .B }}`, data: map[string]any{"A": 1, "B": 0}, wantErr: "integer divide by zero"},
		{name: "mod", source: `{{ mod 5 3 }}`, want: "2"},
		{name: "mod float", source: `{{ mod 5.0 2.0 }}`, wantErr: "not defined for float64"},
		{name: "neg", source: `{{ neg 5 }}`, want: "-5"},
		{name: "neg unsigned wraps", source: `{{ neg .A }}`, data: map[string]any{"A": uint64(1)}, want: "18446744073709551615"},
		{name: "pos", source: `{{ pos 5 }}`, want: "5"},
		{name: "ternary true", source: `{{ ternary true "a" "b" }}`, want: "a"},
		{name: "ternary false", source: `{{ ternary false "a" "b" }}`, want: "b"},
		{name: "ternary needs bool", source: `{{ ternary 1 "a" "b" }}`, wantErr: "expected bool"},
		// safeHTML is shared by A and B; it marks any value trusted for HTML
		// text, including template.HTML and nil.
		{name: "safeHTML string", source: `{{ safeHTML .Markup }}`, data: map[string]any{"Markup": "<b>hi</b>"}, want: "<b>hi</b>"},
		{name: "safeHTML html", source: `{{ safeHTML .Typed }}`, data: map[string]any{"Typed": template.HTML("<b>typed</b>")}, want: "<b>typed</b>"},
		{name: "safeHTML nil", source: `{{ safeHTML .Missing }}`, data: map[string]any{}, want: ""},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tpl, err := template.New(tc.name).Funcs(jade.RuntimeFuncMap()).Parse(tc.source)
			if err != nil {
				t.Fatalf("parse %s: %v", tc.source, err)
			}
			var out bytes.Buffer
			err = tpl.Execute(&out, tc.data)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an execution error containing %q, got output %q", tc.wantErr, out.String())
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("execution error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("execute %s: %v", tc.source, err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("output = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestRuntimeFuncMapIsFresh proves callers can merge and mutate their map
// without changing another template set.
func TestRuntimeFuncMapIsFresh(t *testing.T) {
	first := jade.RuntimeFuncMap()
	if first["add"] == nil {
		t.Fatal("RuntimeFuncMap is missing add")
	}
	if first["safeHTML"] == nil {
		t.Fatal("RuntimeFuncMap is missing safeHTML")
	}
	delete(first, "add")
	delete(first, "safeHTML")
	fresh := jade.RuntimeFuncMap()
	if fresh["add"] == nil || fresh["safeHTML"] == nil {
		t.Fatal("RuntimeFuncMap returns shared mutable state")
	}
}
