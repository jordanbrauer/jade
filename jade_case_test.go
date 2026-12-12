package jade_test

// Executable contract for Pug `case expr` / `when value` / `default`.
//
// `case` is a server-side construct, not JavaScript: it compiles to an
// equality chain over one captured value and html/template executes it. These
// tests compile Pug, assert the emitted source parses and executes with stdlib
// html/template, and pin the Go semantics the compiler promises: one
// evaluation of the case expression, first-match selection, no fallthrough, no
// JavaScript coercion, and source-located diagnostics for malformed shapes.

import (
	"bytes"
	"errors"
	"html/template"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade"
)

// caseTemplate compiles source with the requested dialect, then parses and
// executes the emitted source with data.
func caseTemplate(t *testing.T, name string, source []byte, dialect jade.Dialect, funcs template.FuncMap, data any) (emitted, rendered string) {
	t.Helper()
	compiled, err := jade.ParseDialect(name, source, dialect)
	if err != nil {
		t.Fatalf("ParseDialect(%s): %v", name, err)
	}
	return compiled, executeCaseTemplate(t, name, compiled, funcs, data)
}

// executeCaseTemplate parses and executes emitted source. funcs may be nil.
func executeCaseTemplate(t *testing.T, name, emitted string, funcs template.FuncMap, data any) string {
	t.Helper()
	tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(funcs).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute emitted template: %v\n%s", err, emitted)
	}
	return out.String()
}

// TestCaseStringIntBoolValues covers AC #1: a case with string, int and bool
// values compiles and executes.
func TestCaseStringIntBoolValues(t *testing.T) {
	cases := []struct {
		name   string
		source string
		data   any
		want   string
	}{
		{
			name:   "string",
			source: "case .Status\n  when 'draft'\n    p draft\n  when 'live'\n    p live\n  default\n    p other\n",
			data:   map[string]any{"Status": "live"},
			want:   "<p>live</p>",
		},
		{
			// A colon inside a quoted when value belongs to the value, not to
			// an inline branch body.
			name:   "string-with-colon",
			source: "case .Target\n  when '10:30'\n    p time\n  when '/a?b=1:2'\n    p url\n  default\n    p other\n",
			data:   map[string]any{"Target": "/a?b=1:2"},
			want:   "<p>url</p>",
		},
		{
			name:   "inline-branch-body",
			source: "case .Count\n  when 1: p one\n  default: p other\n",
			data:   map[string]any{"Count": 1},
			want:   "<p>one</p>",
		},
		{
			name:   "int",
			source: "case .Count\n  when 1\n    p one\n  when 2\n    p two\n  default\n    p other\n",
			data:   map[string]any{"Count": 2},
			want:   "<p>two</p>",
		},
		{
			name:   "bool",
			source: "case .Enabled\n  when true\n    p on\n  when false\n    p off\n",
			data:   map[string]any{"Enabled": false},
			want:   "<p>off</p>",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, rendered := caseTemplate(t, "views/page.pug", []byte(tc.source), jade.DialectA, nil, tc.data)
			if rendered != tc.want {
				t.Fatalf("rendered HTML = %q, want %q", rendered, tc.want)
			}
		})
	}
}

// TestCaseBranchesAndDefault covers AC #2: several when branches and a default
// branch select exactly one body. It also pins that there is no JavaScript
// fallthrough: with `switch` and no `break` a JavaScript engine would render
// the second branch too.
func TestCaseBranchesAndDefault(t *testing.T) {
	const source = "case .N\n  when 1\n    p one\n  when 2\n    p two\n  default\n    p other\n"
	cases := []struct {
		data map[string]any
		want string
	}{
		{data: map[string]any{"N": 1}, want: "<p>one</p>"},
		{data: map[string]any{"N": 2}, want: "<p>two</p>"},
		{data: map[string]any{"N": 3}, want: "<p>other</p>"},
	}
	for _, tc := range cases {
		_, rendered := caseTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil, tc.data)
		if rendered != tc.want {
			t.Errorf("rendered HTML for N=%v = %q, want %q", tc.data["N"], rendered, tc.want)
		}
	}
}

// TestCaseNoDefaultRendersNothing covers the documented default-less shape: a
// case without a default renders nothing when no when matches, and does not
// fall through to surrounding markup.
func TestCaseNoDefaultRendersNothing(t *testing.T) {
	const source = "div\n  case .Status\n    when 'archived'\n      p archived\n  p after\n"
	_, rendered := caseTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil, map[string]any{"Status": "live"})
	if want := "<div><p>after</p></div>"; rendered != want {
		t.Fatalf("rendered HTML = %q, want %q", rendered, want)
	}
}

// TestCaseNestedCase covers AC #4's nested requirement: an inner case runs only
// inside the matched outer branch and keeps the outer data in scope.
func TestCaseNestedCase(t *testing.T) {
	const source = `case .Status
  when 'live'
    case .Level
      when 2
        p live-two
      default
        p live-other
  default
    p not-live
`
	cases := []struct {
		data map[string]any
		want string
	}{
		{data: map[string]any{"Status": "live", "Level": 2}, want: "<p>live-two</p>"},
		{data: map[string]any{"Status": "live", "Level": 9}, want: "<p>live-other</p>"},
		{data: map[string]any{"Status": "draft", "Level": 2}, want: "<p>not-live</p>"},
	}
	for _, tc := range cases {
		_, rendered := caseTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil, tc.data)
		if rendered != tc.want {
			t.Errorf("rendered HTML for %v = %q, want %q", tc.data, rendered, tc.want)
		}
	}
}

// TestCaseEvaluatesExpressionOnce proves the emitted equality chain captures
// the case expression in one template variable instead of re-evaluating it per
// branch: a helper call in the case head runs exactly once.
func TestCaseEvaluatesExpressionOnce(t *testing.T) {
	calls := 0
	funcs := template.FuncMap{
		"next": func() string {
			calls++
			return "b"
		},
	}
	const source = "case next\n  when 'a'\n    p a\n  when 'b'\n    p b\n  default\n    p other\n"
	_, rendered := caseTemplate(t, "views/page.pug", []byte(source), jade.DialectA, funcs, nil)
	if rendered != "<p>b</p>" {
		t.Fatalf("rendered HTML = %q, want %q", rendered, "<p>b</p>")
	}
	if calls != 1 {
		t.Fatalf("case expression evaluated %d times, want 1", calls)
	}
}

// TestCaseUsesLoopVariables proves the case expression and when values go
// through the binding pass, so each/mixin variables resolve inside a case.
func TestCaseUsesLoopVariables(t *testing.T) {
	const source = `ul
  each kind in .Kinds
    case kind
      when 'a'
        li a
      when $.Wanted
        li wanted
      default
        li other
`
	data := map[string]any{"Kinds": []string{"a", "b", "c"}, "Wanted": "b"}
	emitted, rendered := caseTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil, data)
	if want := "<ul><li>a</li><li>wanted</li><li>other</li></ul>"; rendered != want {
		t.Fatalf("rendered HTML = %q, want %q\n%s", rendered, want, emitted)
	}
	for _, want := range []string{"{{ range $kind := .Kinds }}", "{{ $__case1 := $kind }}", `{{ else if eq $__case1 ($.Wanted) }}`} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing %q\n%s", want, emitted)
		}
	}
}

// TestCaseInMixinIsCopied proves a case inside a mixin body works for every
// use: each expansion gets its own template variable, so the copies cannot
// declare the same name twice.
func TestCaseInMixinIsCopied(t *testing.T) {
	const source = `mixin status(value)
  case value
    when 'a'
      span a
    default
      span other
+status('a')
+status('z')
`
	emitted, rendered := caseTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil, nil)
	for _, want := range []string{"{{ $__case1 := $value }}", "{{ $__case2 := $value }}"} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing %q\n%s", want, emitted)
		}
	}
	if want := []string{"<span>a</span>", "<span>other</span>"}; !strings.Contains(rendered, want[0]) || !strings.Contains(rendered, want[1]) {
		t.Fatalf("rendered HTML = %q, want it to contain %q and %q", rendered, want[0], want[1])
	}
}

// TestCaseEmitsNoJavaScript covers AC #4's "no JavaScript execution" half. The
// emitted source is a Go template equality chain: no switch/case/when keyword,
// no script tag, no compiler comment placeholder, and no JavaScript is
// evaluated anywhere. The fixture-backed matrix row
// (testdata/matrix/case.pug) is executed by TestSupportMatrixExecution.
func TestCaseEmitsNoJavaScript(t *testing.T) {
	source, err := fs.ReadFile(fixtureFS(t), "matrix/case.pug")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	emitted, err := jade.Parse("views/case.pug", source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, want := range []string{"{{ $__case1 := .Status }}", `{{ if eq $__case1 ("draft") }}`, `{{ else if eq $__case1 ("live") }}`, "{{ else }}"} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing %q\n%s", want, emitted)
		}
	}
	for _, unwanted := range []string{"switch", "when", "<script", "{{/*", "javascript:"} {
		if strings.Contains(emitted, unwanted) {
			t.Errorf("emitted source unexpectedly contains %q\n%s", unwanted, emitted)
		}
	}
	// The fixture renders, and only the matched branches appear.
	rendered := executeCaseTemplate(t, "views/case.pug", emitted, nil, matrixData())
	for _, want := range []string{"<p id=\"case-live\">live branch</p>", "<p id=\"case-two\">two</p>"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	for _, unwanted := range []string{"draft branch", "case-int-default", "case-off", "archived"} {
		if strings.Contains(rendered, unwanted) {
			t.Errorf("rendered HTML unexpectedly contains %q\n%s", unwanted, rendered)
		}
	}
}

// TestCaseNeedsNoRuntimeHelpers proves the emitted equality chain uses only
// html/template built-ins: a case template parses and executes without merging
// RuntimeFuncMap, so `case` does not add a helper requirement of its own.
func TestCaseNeedsNoRuntimeHelpers(t *testing.T) {
	source := []byte("case .N\n  when 1\n    p one\n  default\n    p other\n")
	emitted, err := jade.Parse("views/page.pug", source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	tpl, err := template.New("page").Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, map[string]any{"N": 1}); err != nil {
		t.Fatalf("execute: %v\n%s", err, emitted)
	}
	if want := "<p>one</p>"; out.String() != want {
		t.Fatalf("rendered HTML = %q, want %q", out.String(), want)
	}
}

// TestCaseInIncludeIsUnique proves the binding pass allocates case variables
// across inlined include files, so a case in an included file nested inside an
// outer case cannot reuse its variable name or its value.
func TestCaseInIncludeIsUnique(t *testing.T) {
	source := []byte("case .Status\n  when 'live'\n    div\n      include widget\n  default\n    p nope\n")
	fsys := fstest.MapFS{
		"views/page.pug":   {Data: source},
		"views/widget.pug": {Data: []byte("case .Level\n  when 2\n    p nested\n  default\n    p other\n")},
	}
	emitted, err := jade.New(fsys).Compile("views/page.pug", source)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if strings.Count(emitted, "$__case1") != 2 || strings.Count(emitted, "$__case2") != 2 {
		t.Fatalf("included case must get its own variable, want one declaration and one test per case\n%s", emitted)
	}
	if rendered := executeCaseTemplate(t, "views/page.pug", emitted, nil, map[string]any{"Status": "live", "Level": 2}); rendered != "<div><p>nested</p></div>" {
		t.Fatalf("rendered HTML = %q, want %q\n%s", rendered, "<div><p>nested</p></div>", emitted)
	}
}

// TestCaseVariableDoesNotShadowAuthorVariables proves the generated case
// variable avoids loop and mixin bindings that are already visible: an author
// variable spelled like a reserved `__case<N>` name keeps its own value.
func TestCaseVariableDoesNotShadowAuthorVariables(t *testing.T) {
	source := []byte("each __case1 in .Items\n  case $.Wanted\n    when __case1\n      p hit\n    default\n      p miss\n")
	emitted, rendered := caseTemplate(t, "views/page.pug", source, jade.DialectA, nil, map[string]any{"Items": []string{"z"}, "Wanted": "a"})
	if want := "<p>miss</p>"; rendered != want {
		t.Fatalf("rendered HTML = %q, want %q\n%s", rendered, want, emitted)
	}
}

// TestCaseInExtendedBlock proves a case inside an extends/block body compiles
// and renders through the block composition path.
func TestCaseInExtendedBlock(t *testing.T) {
	layout := []byte("html\n  body\n    block content\n")
	page := []byte("extends layout\nblock content\n  case .Status\n    when 'live'\n      p live\n    default\n      p other\n")
	fsys := fstest.MapFS{
		"views/layout.pug": {Data: layout},
		"views/page.pug":   {Data: page},
	}
	emitted, err := jade.New(fsys).Compile("views/page.pug", page)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if rendered := executeCaseTemplate(t, "views/page.pug", emitted, nil, map[string]any{"Status": "live"}); rendered != "<html><body><p>live</p></body></html>" {
		t.Fatalf("rendered HTML = %q\n%s", rendered, emitted)
	}
}

// TestCaseComparisonIsGoEquality pins decision-2's Go semantics: comparisons use
// html/template's eq, so an int is never coerced to a string (JavaScript `==`
// would match `case "1"` against `when 1`) and a non-comparable value is an
// execution error instead of a silent match.
func TestCaseComparisonIsGoEquality(t *testing.T) {
	cases := []struct {
		name   string
		source string
		data   any
	}{
		{
			name:   "int-and-string",
			source: "case .Numeric\n  when 1\n    p matched\n  default\n    p other\n",
			data:   map[string]any{"Numeric": "1"},
		},
		{
			name:   "non-comparable",
			source: "case .Items\n  when 'a'\n    p matched\n  default\n    p other\n",
			data:   map[string]any{"Items": []string{"a"}},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			tpl, err := template.New("page").Funcs(jade.RuntimeFuncMap()).Parse(emitted)
			if err != nil {
				t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
			}
			var out bytes.Buffer
			err = tpl.Execute(&out, tc.data)
			if err == nil {
				t.Fatalf("expected a Go comparison error, rendered %q\n%s", out.String(), emitted)
			}
			if !strings.Contains(err.Error(), "incompatible types for comparison") {
				t.Fatalf("execute error = %v, want a Go comparison error instead of JavaScript coercion", err)
			}
		})
	}
}

// TestCaseDialectB proves the optional B dialect reaches case expressions and
// when values, including bare identifiers mapped to the data root, and that a B
// expression outside the documented subset is a source-located diagnostic.
func TestCaseDialectB(t *testing.T) {
	source := []byte("case Status\n  when \"draft\"\n    p draft\n  when \"live\"\n    p live\n  default\n    p other\n")
	emitted, rendered := caseTemplate(t, "views/page.pug", source, jade.DialectB, nil, map[string]any{"Status": "draft"})
	if rendered != "<p>draft</p>" {
		t.Fatalf("rendered HTML = %q, want %q\n%s", rendered, "<p>draft</p>", emitted)
	}
	if want := `{{ $__case1 := .Status }}{{ if eq $__case1 ("draft") }}`; !strings.Contains(emitted, want) {
		t.Fatalf("emitted source is missing %q\n%s", want, emitted)
	}

	// A when value B cannot translate fails at compile time, not at execution.
	bad := []byte("case Status\n  when func() {}\n    p nope\n")
	compiled, err := jade.ParseDialect("views/page.pug", bad, jade.DialectB)
	if err == nil {
		t.Fatalf("expected a dialect B diagnostic, got emitted:\n%s", compiled)
	}
	var diag *jade.Error
	if !errors.As(err, &diag) {
		t.Fatalf("error is not a *jade.Error: %T %v", err, err)
	}
	if diag.Name != "views/page.pug" || diag.Line != 2 || diag.Col < 1 {
		t.Errorf("diagnostic location = %s:%d:%d, want views/page.pug:2:<col>", diag.Name, diag.Line, diag.Col)
	}
	if !strings.Contains(diag.Msg, "dialect B expression") {
		t.Errorf("diagnostic %q does not name the dialect B expression", diag.Msg)
	}
}
