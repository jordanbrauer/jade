package jade_test

// Executable contract for Pug rest mixin parameters.
//
// A mixin declaration may end in `...rest`; the call's trailing arguments bind
// to one template-data list variable, built by the documented `list` helper,
// and are usable anywhere template data is (each, index, len, interpolation,
// attributes). Fixed parameters keep their previous binding and default
// behaviour. Arity and malformed-rest errors are source-located diagnostics.

import (
	"errors"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

func compileMixinRest(t *testing.T, name, source string, data any) (emitted, rendered string) {
	t.Helper()
	compiled, err := jade.Parse(name, []byte(source))
	if err != nil {
		t.Fatalf("Parse(%s): %v", name, err)
	}
	return compiled, executeMixinBlockTemplate(t, name, compiled, data)
}

// TestMixinRestBindsTemplateData covers AC #1 and #2: a ...rest parameter
// receives zero, one or many trailing arguments, mixed fixed+rest calls keep
// fixed parameters, and the rest value behaves as template data.
func TestMixinRestBindsTemplateData(t *testing.T) {
	const source = `mixin list(id, ...items)
  ul(id=id)
    each item in items
      li= item

mixin summary(label, ...items)
  p.label= label
  p.count= len(items)
  p.first= items[0]
  p.second= items[1]
  each item in items
    span.item= item

mixin optional(label='default', ...items)
  p.optional-label= label
  p.optional-count= len(items)

+list('zero')
+list('one', 'alpha')
+list('many', 'a', 'b', 'c')
+list('mixed', Value, Count, Items[0])
+list('ternary', (Count > 2 ? 'many' : 'few'))
+summary('Tags', 'first', 'second', 'third')
+optional()
+optional('given', 'a')
`
	data := map[string]any{
		"Value": "Ada",
		"Count": 3,
		"Items": []string{"one", "two"},
	}
	emitted, rendered := compileMixinRest(t, "views/page.pug", source, data)
	for _, want := range []string{
		`<ul id="zero"></ul>`,
		`<ul id="one"><li>alpha</li></ul>`,
		`<ul id="many"><li>a</li><li>b</li><li>c</li></ul>`,
		`<ul id="mixed"><li>Ada</li><li>3</li><li>one</li></ul>`,
		`<ul id="ternary"><li>many</li></ul>`,
		`<p class="label">Tags</p><p class="count">3</p><p class="first">first</p><p class="second">second</p>`,
		`<span class="item">first</span><span class="item">second</span><span class="item">third</span>`,
		`<p class="optional-label">default</p><p class="optional-count">0</p>`,
		`<p class="optional-label">given</p><p class="optional-count">1</p>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	for _, want := range []string{
		`{{ $id := "zero" }}{{ $items := (list) }}`,
		`{{ $id := "one" }}{{ $items := (list "alpha") }}`,
		`{{ $id := "mixed" }}{{ $items := (list .Value .Count (index .Items 0)) }}`,
		`{{ $id := "ternary" }}{{ $items := (list ((ternary (gt .Count 2) "many" "few"))) }}`,
		`{{ $items := (list "first" "second" "third") }}`,
		`{{ $label := "default" }}{{ $items := (list) }}`,
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing %q\n%s", want, emitted)
		}
	}
	assertNoJavaScript(t, emitted)
}

// TestMixinRestWithBlockAndNestedCall proves rest parameters compose with the
// existing mixin block placeholder and with nested mixin calls.
func TestMixinRestWithBlockAndNestedCall(t *testing.T) {
	const source = `mixin box(title, ...items)
  .box
    h2= title
    each item in items
      span= item
    block

mixin inner(values)
  b= len(values)

mixin outer(...items)
  +inner(items)
  each item in items
    i= item

+box('One', 'a', 'b')
  p body
+outer('x', 'y')
`
	emitted, rendered := compileMixinRest(t, "views/page.pug", source, nil)
	for _, want := range []string{
		`<div class="box"><h2>One</h2><span>a</span><span>b</span><p>body</p></div>`,
		`<b>2</b><i>x</i><i>y</i>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	assertNoJavaScript(t, emitted)
}

// TestMixinRestArityDiagnostics covers AC #3 and malformed rest declarations:
// too few required fixed arguments, too many arguments without a rest
// parameter, and invalid rest declarations are source-located *jade.Error
// values with no emitted source.
func TestMixinRestArityDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantLine int
		wantMsg  string
	}{
		{
			name:     "too-few-fixed",
			source:   "mixin pair(a, b)\n  p= a\n+pair(1)\n",
			wantLine: 3,
			wantMsg:  `mixin "pair" needs at least 2 argument(s), got 1`,
		},
		{
			name:     "too-few-fixed-with-rest",
			source:   "mixin list(id, ...items)\n  ul(id=id)\n+list()\n",
			wantLine: 3,
			wantMsg:  `mixin "list" needs at least 1 argument(s), got 0`,
		},
		{
			name:     "too-few-required-after-default",
			source:   "mixin pair(a='x', b)\n  p= a\n+pair(1)\n",
			wantLine: 3,
			wantMsg:  `mixin "pair" needs at least 2 argument(s), got 1`,
		},
		{
			name:     "too-many-fixed",
			source:   "mixin pair(a, b)\n  p= a\n+pair(1, 2, 3)\n",
			wantLine: 3,
			wantMsg:  `mixin "pair" accepts at most 2 argument(s), got 3`,
		},
		{
			name:     "too-many-no-params",
			source:   "mixin bare\n  p x\n+bare(1)\n",
			wantLine: 3,
			wantMsg:  `mixin "bare" accepts at most 0 argument(s), got 1`,
		},
		{
			name:     "rest-not-last",
			source:   "mixin bad(...rest, last)\n  p= last\n",
			wantLine: 1,
			wantMsg:  "must be the last parameter",
		},
		{
			name:     "rest-without-name",
			source:   "mixin bad(...)\n  p x\n",
			wantLine: 1,
			wantMsg:  "rest mixin parameter needs a name after '...'",
		},
		{
			name:     "rest-with-default",
			source:   "mixin bad(...rest='x')\n  p= rest\n",
			wantLine: 1,
			wantMsg:  "cannot have a default value",
		},
		{
			name:     "unsupported-rest-argument",
			source:   "mixin m(...xs)\n  p= len(xs)\n+m([]int{1,2})\n",
			wantLine: 3,
			wantMsg:  `unsupported expression "[]int{1,2}": composite literals are not supported`,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatalf("expected a diagnostic, got emitted source:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compilation returned emitted source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("error is not a *jade.Error: %T %v", err, err)
			}
			if diag.Name != "views/page.pug" {
				t.Errorf("diagnostic file = %q, want views/page.pug", diag.Name)
			}
			if diag.Line != tc.wantLine {
				t.Errorf("diagnostic line = %d, want %d (%v)", diag.Line, tc.wantLine, err)
			}
			if diag.Col < 1 {
				t.Errorf("diagnostic has no column: %v", err)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic %q does not contain %q", diag.Msg, tc.wantMsg)
			}
			if want := "views/page.pug:"; !strings.Contains(err.Error(), want) {
				t.Errorf("diagnostic %q does not report %q", err, want)
			}
		})
	}
}
