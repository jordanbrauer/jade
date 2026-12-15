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

// exprUser exercises selector and method-call translation.
type exprUser struct {
	Name  string
	Email string
}

func (u exprUser) Greeting(prefix string) string { return prefix + ", " + u.Name }

// expressionFuncs are application funcs a template can call by name. In a
// consumer these come from the view engine, merged after RuntimeFuncMap.
func expressionFuncs() template.FuncMap {
	return template.FuncMap{"Upper": strings.ToUpper}
}

func expressionFixtureData() map[string]any {
	return map[string]any{
		"Title":    "Jade",
		"Count":    5,
		"Price":    1.5,
		"Greeting": "Hello",
		"User":     exprUser{Name: "Ada", Email: "ada@example.com"},
		"Users":    []exprUser{{Name: "Ada", Email: "ada@example.com"}, {Name: "Grace", Email: "grace@example.com"}},
		"Items":    []string{"alpha", "beta", "gamma", "delta"},
		"Settings": map[string]string{"Theme": "dark", "Home": "/home"},
		"Enabled":  true,
		"Hidden":   false,
	}
}

// executeExpressionTemplate parses emitted source with the documented
// RuntimeFuncMap and the application FuncMap, executes it, and returns the HTML.
func executeExpressionTemplate(t *testing.T, name, emitted string, data any) string {
	t.Helper()
	tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(expressionFuncs()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted expression source for %s is not valid html/template: %v\n%s", name, err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute %s: %v\n%s", name, err, emitted)
	}
	return out.String()
}

// compileAndExecuteExpression compiles a fixture, parses the emitted source,
// executes it and compares the rendered HTML with its .html golden.
func compileAndExecuteExpression(t *testing.T, fsys fs.FS, c *jade.Compiler, name string, data any) (string, string) {
	t.Helper()
	emitted, err := compileFromFS(t, c, fsys, name)
	if err != nil {
		t.Fatalf("Compile(%s) in the expression language: %v", name, err)
	}
	return emitted, executeExpressionTemplate(t, name, emitted, data)
}

// TestExpressionFixtures is the expression acceptance path: a real .pug fixture
// compiles, the emitted source parses as html/template with RuntimeFuncMap,
// executes with fixture data, and matches its golden. The emitted-source
// assertions pin the translation itself so a matching golden cannot hide a
// rewrite.
func TestExpressionFixtures(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)

	cases := []struct {
		name  string
		wants []string
	}{
		{
			name: "expressions/expressions.pug",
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
			name: "expressions/control.pug",
			wants: []string{
				`{{ if (and (gt .Count 2) .Enabled) }}`,
				`{{ else if (eq .Count 2) }}`,
				`{{ if not .Hidden }}`,
				`{{ if (eq $item "alpha") }}`,
				`{{ $label := (Upper .Title) }}`,
			},
		},
		{
			// The included file compiles with the same expression language.
			name: "expressions/includes/page.pug",
			wants: []string{
				`{{ (add .Count 1) }}`,
				`{{ (add .Title "!") }}`,
			},
		},
		{
			// The extended layout and the child block both translate.
			name: "expressions/includes/page-extends.pug",
			wants: []string{
				`{{ (add .Title "!") }}`,
				`{{ (add .Count 1) }}`,
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(strings.ReplaceAll(tc.name, "/", "_"), func(t *testing.T) {
			emitted, rendered := compileAndExecuteExpression(t, fsys, c, tc.name, expressionFixtureData())
			for _, want := range tc.wants {
				if !strings.Contains(emitted, want) {
					t.Errorf("emitted expression source is missing %q\n%s", want, emitted)
				}
			}
			if strings.Contains(emitted, "{{ Error ") {
				t.Fatalf("emitted expression source contains compiler error text:\n%s", emitted)
			}

			golden := strings.TrimSuffix(tc.name, ".pug") + ".html"
			if *updateFixtures {
				path := filepath.Join(fixtureRoot(t), filepath.FromSlash(golden))
				if err := os.WriteFile(path, []byte(rendered+"\n"), 0o644); err != nil {
					t.Fatalf("write golden %s: %v", golden, err)
				}
			}
			if want := readGolden(t, fsys, golden); rendered != want {
				t.Fatalf("rendered expression fixture mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", rendered, want, emitted)
			}
		})
	}
}

// TestExpressionUnescapedOutput proves the decision-14 marker: = stays
// escaped, != emits safeHTML in text, and unescaped attribute values remain
// attribute-context escaped.
func TestExpressionUnescapedOutput(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)
	data := map[string]any{"Markup": "<b>hi</b>", "Greeting": "Hello"}

	emitted, rendered := compileAndExecuteExpression(t, fsys, c, "expressions/trusted.pug", data)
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
			t.Errorf("emitted expression source is missing %q\n%s", want, emitted)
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
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
}

// TestExpressionDiagnostics proves unsupported expressions fail with a
// source-located *jade.Error and return no template source. Index/slice are
// supported and covered by TestExpressionFixtures; closures, composites,
// statements and type assertions are diagnostics. Included and extended files
// keep their own name and line, so an expression error in a widget is not
// blamed on the page that pulled it in.
func TestExpressionDiagnostics(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)

	cases := []struct {
		name     string
		wantName string // defaults to name
		wantLine int    // defaults to 1
		wantMsg  string
	}{
		{name: "expressions/unsupported-closure.pug", wantMsg: "closures (function literals) are not supported"},
		{name: "expressions/unsupported-composite.pug", wantMsg: "composite literals are not supported"},
		{name: "expressions/unsupported-statement.pug", wantMsg: "not a supported Go expression"},
		{name: "expressions/unsupported-type-assert.pug", wantMsg: "type assertions are not supported"},
		{name: "expressions/unsupported-selector.pug", wantMsg: "selector on a literal or predeclared value is not supported"},
		{
			name:     "expressions/unsupported-include.pug",
			wantName: "expressions/unsupported-widget.pug",
			wantLine: 2,
			wantMsg:  "composite literals are not supported",
		},
		{
			name:     "expressions/unsupported-extends-page.pug",
			wantName: "expressions/unsupported-layout.pug",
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
				t.Fatalf("expected an expression diagnostic for %s, got none; emitted:\n%s", tc.name, emitted)
			}
			if emitted != "" {
				t.Fatalf("failed expression compile returned template source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("expression diagnostic is not a *jade.Error: %T %v", err, err)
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

// TestRuntimeFuncMapExecution covers every documented RuntimeFuncMap helper
// through html/template execution, including the type errors that keep the
// expression language on Go semantics instead of JavaScript coercion.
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
		{name: "list", source: `{{ index (list 0 1 "two") 2 }}`, want: "two"},
		{name: "list empty", source: `{{ len (list) }}`, want: "0"},
		// safeHTML marks any value trusted for HTML text, including template.HTML
		// and nil.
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
