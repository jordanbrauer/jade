package jade_test

// Executable contract for Pug attribute spread: `&attributes(expr)` spreads a
// Go map of attributes onto a tag. The compiler emits ordinary html/template
// source plus the documented spreadAttrs runtime helper; those tests compile
// Pug, parse and execute the emitted source with stdlib html/template, and pin
// class/id merge rules, boolean/escaping behaviour, scope binding, and the
// compile-time/runtime diagnostics for non-map values.

import (
	"bytes"
	"errors"
	"html/template"
	"regexp"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// spreadStringer is a non-string scalar whose String() returns executable
// JavaScript text; the spread helper must still JSON/JS-quote it for on*
// attributes rather than emitting it raw.
type spreadStringer int

func (spreadStringer) String() string { return "alert(1)" }

// attrSpreadTemplate compiles source and parses/executes it with the runtime
// helpers and optional app funcs. An execution error is returned to the caller
// so the helper-error contract can be asserted.
func attrSpreadTemplate(t *testing.T, name, source string, funcs template.FuncMap, data any) (emitted, rendered string, err error) {
	t.Helper()
	emitted, cerr := jade.Parse(name, []byte(source))
	if cerr != nil {
		t.Fatalf("Parse(%s): %v", name, cerr)
	}
	if strings.Contains(emitted, "{{ Error ") {
		t.Fatalf("emitted source contains compiler error fallback:\n%s", emitted)
	}
	tpl, perr := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(funcs).Parse(emitted)
	if perr != nil {
		t.Fatalf("emitted spread source is not valid html/template: %v\n%s", perr, emitted)
	}
	var out bytes.Buffer
	err = tpl.Execute(&out, data)
	return emitted, out.String(), err
}

// TestAttributeSpreadEmitsMapEntries covers AC #1 and AC #3: every supported
// map entry becomes an attribute, scalar values are escaped in attribute
// context, true booleans render name="name", and false/nil entries are omitted.
func TestAttributeSpreadEmitsMapEntries(t *testing.T) {
	source := "div#card(data-base=\"base\")&attributes(Attrs)\n"
	data := map[string]any{
		"Attrs": map[string]any{
			"data-role":  "primary",
			"aria-label": `Save "now" & <later>`,
			"hidden":     true,
			"disabled":   false,
			"data-empty": "",
			"data-none":  nil,
			"data-count": 3,
			"data-ratio": 1.5,
		},
	}
	emitted, rendered, err := attrSpreadTemplate(t, "views/page.pug", source, nil, data)
	if err != nil {
		t.Fatalf("execute spread template: %v\n%s", err, emitted)
	}
	want := `<div id="card" aria-label="Save &#34;now&#34; &amp; &lt;later&gt;" data-base="base" data-count="3" data-empty="" data-ratio="1.5" data-role="primary" hidden="hidden"></div>`
	if rendered != want {
		t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", rendered, want, emitted)
	}
	if !strings.Contains(emitted, `{{ spreadAttrs (list "id" "card" "lit" "data-base" "base" "lit") .Attrs }}`) {
		t.Errorf("emitted source does not route the spread through spreadAttrs\n%s", emitted)
	}
	if strings.Contains(rendered, "disabled") || strings.Contains(rendered, "data-none") {
		t.Errorf("false/nil boolean entries were not omitted: %s", rendered)
	}
	if strings.Contains(rendered, "<later>") {
		t.Errorf("attribute value was not escaped in attribute context: %s", rendered)
	}

	attrs := elementAttributes(t, rendered)["card"]
	if attrs == nil {
		t.Fatalf("#card is missing from rendered HTML: %s", rendered)
	}
	if got, want := attrs["aria-label"], `Save "now" & <later>`; got != want {
		t.Errorf("aria-label = %q, want %q", got, want)
	}
	if got, want := attrs["hidden"], "hidden"; got != want {
		t.Errorf("hidden = %q, want %q", got, want)
	}
	if _, ok := attrs["disabled"]; ok {
		t.Error("disabled=false rendered an attribute")
	}
	if _, ok := attrs["data-none"]; ok {
		t.Error("data-none=nil rendered an attribute")
	}
	assertNoJavaScript(t, emitted)
}

// TestAttributeSpreadMapTypes covers the supported Go map shapes and empty/nil
// maps, including map[string]string, map[string]bool and a typed string key.
func TestAttributeSpreadMapTypes(t *testing.T) {
	type attrKey string
	cases := []struct {
		name   string
		source string
		data   any
		want   string
	}{
		{
			name:   "map string string",
			source: "div&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[string]string{"data-x": "1", "title": "a&b"}},
			want:   `<div data-x="1" title="a&amp;b"></div>`,
		},
		{
			name:   "map string bool",
			source: "input&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[string]bool{"checked": true, "disabled": false}},
			want:   `<input checked="checked"/>`,
		},
		{
			name:   "named string key",
			source: "div&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[attrKey]string{"data-key": "typed"}},
			want:   `<div data-key="typed"></div>`,
		},
		{
			name:   "nil map",
			source: "div&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[string]any(nil)},
			want:   `<div></div>`,
		},
		{
			name:   "empty map",
			source: "div&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[string]string{}},
			want:   `<div></div>`,
		},
		{
			// A later spread entry overrides an earlier attribute with the same
			// non-class/id name; the HTML never contains duplicate attributes.
			name:   "spread overrides base attribute last-wins",
			source: "div(data-bar=\"foo\" data-keep=\"yes\")&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[string]string{"data-bar": "bar", "data-x": "1"}},
			want:   `<div data-bar="bar" data-keep="yes" data-x="1"></div>`,
		},
		{
			// A static quoted literal with != stays raw author text even when
			// the tag also spreads; a normal quoted literal stays escaped.
			name:   "base literal modes survive spread",
			source: "div(raw!=\"<b>raw</b>\" title=\"a&b\")&attributes(Attrs)\n",
			data:   map[string]any{"Attrs": map[string]string{"data-x": "1"}},
			want:   `<div data-x="1" raw="<b>raw</b>" title="a&amp;b"></div>`,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, rendered, err := attrSpreadTemplate(t, "views/page.pug", tc.source, nil, tc.data)
			if err != nil {
				t.Fatalf("execute spread template: %v\n%s", err, emitted)
			}
			if rendered != tc.want {
				t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", rendered, tc.want, emitted)
			}
			if tc.name == "spread overrides base attribute last-wins" && strings.Count(rendered, "data-bar=") != 1 {
				t.Errorf("rendered duplicate data-bar attributes: %s", rendered)
			}
			assertNoJavaScript(t, emitted)
		})
	}
}

// TestAttributeSpreadClassAndIDMerges covers AC #2: class values from shorthand,
// expression attributes and spreads join with spaces; a spread id overrides the
// tag's id, later spreads override earlier ones, and false removes id.
func TestAttributeSpreadClassAndIDMerges(t *testing.T) {
	cases := []struct {
		name   string
		source string
		data   any
		want   string
	}{
		{
			name:   "class shorthand expression and spread slice",
			source: "div.base.alpha(class=BaseClass)&attributes(SpreadAttrs)\n",
			data: map[string]any{
				"BaseClass":   "from-expr",
				"SpreadAttrs": map[string]any{"class": []string{"from-spread", "tail"}, "data-k": "v"},
			},
			want: `<div class="base alpha from-expr from-spread tail" data-k="v"></div>`,
		},
		{
			name:   "spread id overrides shorthand id",
			source: "div#first&attributes(IDAttrs)\n",
			data:   map[string]any{"IDAttrs": map[string]any{"id": "spread-id"}},
			want:   `<div id="spread-id"></div>`,
		},
		{
			name:   "spread id false removes tag id",
			source: "div#first&attributes(RemoveIDAttrs)\n",
			data:   map[string]any{"RemoveIDAttrs": map[string]any{"id": false}},
			want:   `<div></div>`,
		},
		{
			name:   "spread id nil removes tag id",
			source: "div#first&attributes(NilIDAttrs)\n",
			data:   map[string]any{"NilIDAttrs": map[string]any{"id": nil}},
			want:   `<div></div>`,
		},
		{
			name:   "later spread id overrides earlier",
			source: "div#first&attributes(FirstIDAttrs)&attributes(SecondIDAttrs)\n",
			data: map[string]any{
				"FirstIDAttrs":  map[string]any{"id": "one"},
				"SecondIDAttrs": map[string]any{"id": "two"},
			},
			want: `<div id="two"></div>`,
		},
		{
			name:   "spread class nil leaves base class",
			source: "div.foo&attributes(ClassNil)\n",
			data:   map[string]any{"ClassNil": map[string]any{"class": nil}},
			want:   `<div class="foo"></div>`,
		},
		{
			name:   "spread class false omits class",
			source: "div&attributes(ClassFalse)\n",
			data:   map[string]any{"ClassFalse": map[string]any{"class": false}},
			want:   `<div></div>`,
		},
		{
			name:   "base empty class remains observable",
			source: "div(class=EmptyClass)&attributes(NoClass)\n",
			data:   map[string]any{"EmptyClass": "", "NoClass": map[string]any{}},
			want:   `<div class=""></div>`,
		},
		{
			name:   "base class false omits class",
			source: "div(class=Flag)&attributes(Attrs)\n",
			data:   map[string]any{"Flag": false, "Attrs": map[string]any{}},
			want:   `<div></div>`,
		},
		{
			name:   "base empty class slice omits class",
			source: "div(class=Classes)&attributes(Attrs)\n",
			data:   map[string]any{"Classes": []string{}, "Attrs": map[string]any{}},
			want:   `<div></div>`,
		},
		{
			name:   "static class literal merges with spread class",
			source: "div#x.foo(class=\"bar\")&attributes(ClassString)\n",
			data:   map[string]any{"ClassString": map[string]any{"class": "baz"}},
			want:   `<div class="foo bar baz" id="x"></div>`,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, rendered, err := attrSpreadTemplate(t, "views/page.pug", tc.source, nil, tc.data)
			if err != nil {
				t.Fatalf("execute spread template: %v\n%s", err, emitted)
			}
			if rendered != tc.want {
				t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", rendered, tc.want, emitted)
			}
			assertNoJavaScript(t, emitted)
		})
	}
}

// TestAttributeSpreadEscapingAndURLSafety covers AC #3's escaping requirement:
// quotes, angle brackets and ampersands cannot break out of an attribute, an
// unsafe URL scheme is defanged, and dynamic/base attributes keep working
// alongside a spread.
func TestAttributeSpreadEscapingAndURLSafety(t *testing.T) {
	source := "a#link(href=URL)&attributes(Attrs)\n"
	data := map[string]any{
		"URL": "/u?a=1&b=2",
		"Attrs": map[string]any{
			"title":       `"><script>alert(1)</script>`,
			"data-inject": `" onmouseover="alert(1)`,
			"data-amp":    "x & y",
			"href":        "javascript:alert(1)",
		},
	}
	emitted, rendered, err := attrSpreadTemplate(t, "views/page.pug", source, nil, data)
	if err != nil {
		t.Fatalf("execute spread template: %v\n%s", err, emitted)
	}
	assertNoJavaScript(t, emitted)
	if strings.Contains(rendered, "<script") {
		t.Fatalf("attribute value broke out into markup: %s", rendered)
	}
	if strings.Contains(rendered, "javascript:") {
		t.Fatalf("unsafe URL scheme was not defanged: %s", rendered)
	}
	if !strings.Contains(rendered, `href="#ZgotmplZ"`) {
		t.Errorf("rendered HTML is missing defanged href: %s", rendered)
	}
	attrs := elementAttributes(t, rendered)["link"]
	if attrs == nil {
		t.Fatalf("#link is missing from rendered HTML: %s", rendered)
	}
	if got, want := attrs["title"], `"><script>alert(1)</script>`; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := attrs["data-inject"], `" onmouseover="alert(1)`; got != want {
		t.Errorf("data-inject = %q, want %q", got, want)
	}
	if got, want := attrs["data-amp"], "x & y"; got != want {
		t.Errorf("data-amp = %q, want %q", got, want)
	}
	if _, ok := attrs["onmouseover"]; ok {
		t.Error("escaped value injected an onmouseover attribute")
	}

	// Safe URLs are preserved (entity-escaped in source, decoded in the DOM),
	// and a template.URL value is explicitly trusted for a non-http scheme.
	_, rendered, err = attrSpreadTemplate(t, "views/page.pug", "a#safe&attributes(Attrs)\n", nil, map[string]any{
		"Attrs": map[string]any{"href": "/a?x=1&y=2", "title": "ok"},
	})
	if err != nil {
		t.Fatalf("execute safe URL spread: %v", err)
	}
	if got := elementAttributes(t, rendered)["safe"]["href"]; got != "/a?x=1&y=2" {
		t.Errorf("safe href = %q, want %q", got, "/a?x=1&y=2")
	}
	_, rendered, err = attrSpreadTemplate(t, "views/page.pug", "a#trusted&attributes(Attrs)\n", nil, map[string]any{
		"Attrs": map[string]any{"href": template.URL("javascript:void(0)")},
	})
	if err != nil {
		t.Fatalf("execute trusted URL spread: %v", err)
	}
	if got := elementAttributes(t, rendered)["trusted"]["href"]; got != "javascript:void(0)" {
		t.Errorf("trusted template.URL href = %q, want %q", got, "javascript:void(0)")
	}
}

// rawAttr extracts the source-escaped attribute value from rendered HTML so
// spread output can be compared byte-for-byte with html/template's own dynamic
// attribute escaping.
func rawAttr(t *testing.T, rendered, name string) string {
	t.Helper()
	re := regexp.MustCompile(`(?:^|\s)` + regexp.QuoteMeta(name) + `="([^"]*)"`)
	match := re.FindStringSubmatch(rendered)
	if match == nil {
		t.Fatalf("attribute %q is missing from rendered HTML: %s", name, rendered)
	}
	return match[1]
}

// TestAttributeSpreadEscapingParity covers AC #3's attribute-context boundary:
// a spread value and a base dynamic attribute routed through spreadAttrs use
// the same escaping html/template applies on the non-spread path, including
// on* event handlers, URI-like attributes (data-*/namespaced/heuristic), style,
// srcset candidates, and URL normalization.
func TestAttributeSpreadEscapingParity(t *testing.T) {
	type parityCase struct {
		name       string
		plain      string
		spread     string
		baseSpread string
		data       map[string]any
		attr       string
		want       string
	}
	cases := []parityCase{
		{
			name:       "onclick event handler",
			plain:      "div#plain(onclick=Code)\n",
			spread:     "div#spread&attributes(Attrs)\n",
			baseSpread: "div#base(onclick=Code)&attributes(Attrs)\n",
			data:       map[string]any{"Code": `alert("x")`, "Attrs": map[string]any{"onclick": `alert("x")`}, "Empty": map[string]any{}},
			attr:       "onclick",
			want:       `&#34;alert(\&#34;x\&#34;)&#34;`,
		},
		{
			name:       "onclick numeric stringer value",
			plain:      "div#plain(onclick=Code)\n",
			spread:     "div#spread&attributes(Attrs)\n",
			baseSpread: "div#base(onclick=Code)&attributes(Empty)\n",
			data:       map[string]any{"Code": spreadStringer(1), "Attrs": map[string]any{"onclick": spreadStringer(1)}, "Empty": map[string]any{}},
			attr:       "onclick",
			want:       `&#34;alert(1)&#34;`,
		},
		{
			name:       "data-href URL attribute",
			plain:      "a#plain(data-href=URL)\n",
			spread:     "a#spread&attributes(Attrs)\n",
			baseSpread: "a#base(data-href=URL)&attributes(Empty)\n",
			data:       map[string]any{"URL": "javascript:alert(1)", "Attrs": map[string]any{"data-href": "javascript:alert(1)"}, "Empty": map[string]any{}},
			attr:       "data-href",
			want:       "#ZgotmplZ",
		},
		{
			name:       "namespaced xlink href",
			plain:      "svg#plain(xlink:href=URL)\n",
			spread:     "svg#spread&attributes(Attrs)\n",
			baseSpread: "svg#base(xlink:href=URL)&attributes(Empty)\n",
			data:       map[string]any{"URL": "javascript:alert(1)", "Attrs": map[string]any{"xlink:href": "javascript:alert(1)"}, "Empty": map[string]any{}},
			attr:       "xlink:href",
			want:       "#ZgotmplZ",
		},
		{
			name:       "srcset candidates",
			plain:      "img#plain(srcset=Code)\n",
			spread:     "img#spread&attributes(Attrs)\n",
			baseSpread: "img#base(srcset=Code)&attributes(Empty)\n",
			data:       map[string]any{"Code": "javascript:alert(1) 1x, /ok.png 2x", "Attrs": map[string]any{"srcset": "javascript:alert(1) 1x, /ok.png 2x"}, "Empty": map[string]any{}},
			attr:       "srcset",
			want:       "#ZgotmplZ, /ok.png 2x",
		},
		{
			name:       "style CSS value",
			plain:      "div#plain(style=Code)\n",
			spread:     "div#spread&attributes(Attrs)\n",
			baseSpread: "div#base(style=Code)&attributes(Empty)\n",
			data:       map[string]any{"Code": "color:red", "Attrs": map[string]any{"style": "color:red"}, "Empty": map[string]any{}},
			attr:       "style",
			want:       "color:red",
		},
		{
			name:       "stylesheet style filter",
			plain:      "div#plain(style=Code)\n",
			spread:     "div#spread&attributes(Attrs)\n",
			baseSpread: "div#base(style=Code)&attributes(Empty)\n",
			data:       map[string]any{"Code": "color: red; background: blue", "Attrs": map[string]any{"style": "color: red; background: blue"}, "Empty": map[string]any{}},
			attr:       "style",
			want:       "ZgotmplZ",
		},
		{
			name:       "URL normalization",
			plain:      "a#plain(href=URL)\n",
			spread:     "a#spread&attributes(Attrs)\n",
			baseSpread: "a#base(href=URL)&attributes(Empty)\n",
			data:       map[string]any{"URL": "/a b?x=1&y=2", "Attrs": map[string]any{"href": "/a b?x=1&y=2"}, "Empty": map[string]any{}},
			attr:       "href",
			want:       "/a%20b?x=1&amp;y=2",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			data := map[string]any{
				"Code":  tc.data["Code"],
				"URL":   tc.data["URL"],
				"Attrs": tc.data["Attrs"],
				"Empty": tc.data["Empty"],
			}
			_, plain, err := attrSpreadTemplate(t, "views/plain.pug", tc.plain, nil, data)
			if err != nil {
				t.Fatalf("execute plain template: %v", err)
			}
			_, spread, err := attrSpreadTemplate(t, "views/spread.pug", tc.spread, nil, data)
			if err != nil {
				t.Fatalf("execute spread template: %v", err)
			}
			_, baseSpread, err := attrSpreadTemplate(t, "views/base.pug", tc.baseSpread, nil, data)
			if err != nil {
				t.Fatalf("execute base-with-spread template: %v", err)
			}
			plainVal := rawAttr(t, plain, tc.attr)
			if got := rawAttr(t, spread, tc.attr); got != plainVal {
				t.Errorf("spread %s = %q, want parity with plain %q", tc.attr, got, plainVal)
			}
			if got := rawAttr(t, baseSpread, tc.attr); got != plainVal {
				t.Errorf("base-with-spread %s = %q, want parity with plain %q", tc.attr, got, plainVal)
			}
			if plainVal != tc.want {
				t.Errorf("plain %s = %q, want %q", tc.attr, plainVal, tc.want)
			}
		})
	}
}

// TestAttributeSpreadBaseAttributeModes proves base attributes keep their
// existing != and opaque-literal semantics when the tag also has a spread:
// dynamic != values keep html/template's trusted-HTML attribute handling
// (strip tags, normalizing entity table), and static != class/id literals stay
// raw. Without this, adding a spread would silently change an existing
// attribute's escaping.
func TestAttributeSpreadBaseAttributeModes(t *testing.T) {
	const markup = `<b>hi</b> & <i>bye</i>`
	data := map[string]any{"Markup": markup, "Empty": map[string]any{}}

	// Dynamic != title: plain and base-with-spread must match html/template.
	_, plainTitle, err := attrSpreadTemplate(t, "views/plain.pug", "div(title!=Markup)\n", nil, data)
	if err != nil {
		t.Fatalf("execute plain != title: %v", err)
	}
	_, spreadTitle, err := attrSpreadTemplate(t, "views/spread.pug", "div(title!=Markup)&attributes(Empty)\n", nil, data)
	if err != nil {
		t.Fatalf("execute base-with-spread != title: %v", err)
	}
	wantTitle := "hi & bye"
	if got := rawAttr(t, plainTitle, "title"); got != wantTitle {
		t.Fatalf("plain != title = %q, want %q", got, wantTitle)
	}
	if got := rawAttr(t, spreadTitle, "title"); got != wantTitle {
		t.Errorf("base-with-spread != title = %q, want parity with plain %q", got, wantTitle)
	}

	// Static != class/id literals: opaque author text stays raw with a spread.
	const rawSource = `div(class!="a&b" id!="x&y")`
	_, plainRaw, err := attrSpreadTemplate(t, "views/plain.pug", rawSource+"\n", nil, data)
	if err != nil {
		t.Fatalf("execute plain raw class/id: %v", err)
	}
	_, spreadRaw, err := attrSpreadTemplate(t, "views/spread.pug", rawSource+"&attributes(Empty)\n", nil, data)
	if err != nil {
		t.Fatalf("execute base-with-spread raw class/id: %v", err)
	}
	if want := `<div class="a&b" id="x&y"></div>`; plainRaw != want {
		t.Fatalf("plain raw class/id = %q, want %q", plainRaw, want)
	}
	if spreadRaw != plainRaw {
		t.Errorf("base-with-spread raw class/id = %q, want parity with plain %q", spreadRaw, plainRaw)
	}

	// Dynamic != class also keeps trusted-HTML attribute semantics.
	_, plainClass, err := attrSpreadTemplate(t, "views/plain.pug", "div(class!=Markup)\n", nil, data)
	if err != nil {
		t.Fatalf("execute plain != class: %v", err)
	}
	_, spreadClass, err := attrSpreadTemplate(t, "views/spread.pug", "div(class!=Markup)&attributes(Empty)\n", nil, data)
	if err != nil {
		t.Fatalf("execute base-with-spread != class: %v", err)
	}
	if plainClass != spreadClass {
		t.Errorf("base-with-spread != class = %q, want parity with plain %q", spreadClass, plainClass)
	}
}

// TestAttributeSpreadScopeAndExpressionParsing proves a spread expression is an
// ordinary Go expression translated in the active scope: it resolves loop and
// mixin variables, and nested parentheses or a ')' inside a string do not end
// the spread group.
func TestAttributeSpreadScopeAndExpressionParsing(t *testing.T) {
	const source = `mixin tile(attrs)
  section.tile&attributes(attrs)
each item in Items
  +tile(item)
div&attributes(Pick("a)b"))
`
	data := map[string]any{
		"Items": []map[string]any{
			{"data-id": "one", "class": "first"},
			{"data-id": "two", "class": "second"},
		},
	}
	funcs := template.FuncMap{
		"Pick": func(s string) map[string]string {
			return map[string]string{"data-picked": s}
		},
	}
	emitted, rendered, err := attrSpreadTemplate(t, "views/page.pug", source, funcs, data)
	if err != nil {
		t.Fatalf("execute scoped spread template: %v\n%s", err, emitted)
	}
	for _, want := range []string{
		`<section class="tile first" data-id="one"></section>`,
		`<section class="tile second" data-id="two"></section>`,
		`<div data-picked="a)b"></div>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	assertNoJavaScript(t, emitted)
}

// TestAttributeSpreadRuntimeDiagnostics covers AC #4's dynamic non-map boundary:
// the template compiles, then execution fails loudly through spreadAttrs rather
// than rendering wrong HTML.
func TestAttributeSpreadRuntimeDiagnostics(t *testing.T) {
	type badKey int64
	cases := []struct {
		name    string
		source  string
		data    any
		wantErr string
	}{
		{
			name:    "string is not a map",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": "not a map"},
			wantErr: "&attributes expects a map with string keys, got string",
		},
		{
			name:    "nil is not a map",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": nil},
			wantErr: "&attributes expects a map with string keys, got nil",
		},
		{
			name:    "non-string map key",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": map[int]string{1: "x"}},
			wantErr: "&attributes expects a map with string keys, got map[int]string",
		},
		{
			name:    "named non-string map key",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": map[badKey]string{1: "x"}},
			wantErr: "&attributes expects a map with string keys",
		},
		{
			name:    "invalid attribute name",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": map[string]any{"bad name": "x"}},
			wantErr: `&attributes: invalid attribute name "bad name"`,
		},
		{
			name:    "unsupported attribute value",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": map[string]any{"data-x": struct{}{}}},
			wantErr: `&attributes: attribute "data-x" has unsupported value type struct {}`,
		},
		{
			name:    "unsupported class value",
			source:  "div&attributes(Attrs)\n",
			data:    map[string]any{"Attrs": map[string]any{"class": map[string]string{"a": "b"}}},
			wantErr: "&attributes: class value has unsupported type map[string]string",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, _, err := attrSpreadTemplate(t, "views/page.pug", tc.source, nil, tc.data)
			if err == nil {
				t.Fatalf("expected an execution error, got none; emitted:\n%s", emitted)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("execution error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

// TestAttributeSpreadCompileDiagnostics covers AC #4's compile-time side:
// malformed spreads and statically non-map values fail with source-located
// *jade.Error diagnostics and return no template source.
func TestAttributeSpreadCompileDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantLine int
		wantCol  int
		wantMsg  string
	}{
		{
			name:     "string literal",
			source:   "div&attributes('not-a-map')\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "&attributes expects a map value, got string literal",
		},
		{
			name:     "number literal",
			source:   "div&attributes(42)\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "&attributes expects a map value, got number literal",
		},
		{
			name:     "bool literal",
			source:   "div&attributes(true)\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "&attributes expects a map value, got bool literal",
		},
		{
			name:     "nil literal",
			source:   "div&attributes(nil)\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "&attributes expects a map value, got nil",
		},
		{
			name:     "arithmetic expression",
			source:   "div&attributes(Count + 1)\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "&attributes expects a map value, got number or string expression",
		},
		{
			name:     "empty expression",
			source:   "div&attributes()\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "&attributes is missing an expression",
		},
		{
			name:     "unterminated expression",
			source:   "div&attributes(Attrs\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "unterminated &attributes expression",
		},
		{
			name:     "bad attribute suffix",
			source:   "div&x(Attrs)\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "expected 'attributes(' after '&'",
		},
		{
			name:     "unsupported composite literal expression",
			source:   "div&attributes([]int{1, 2})\n",
			wantLine: 1,
			wantCol:  4,
			wantMsg:  "composite literals are not supported",
		},
		{
			name:     "spread on mixin call",
			source:   "mixin m(a)\n  p= a\n+m(Attrs)&attributes(Attrs)\n",
			wantLine: 3,
			wantCol:  10,
			wantMsg:  "&attributes is only supported on tags, not mixin calls",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatalf("expected a diagnostic, got none; emitted:\n%s", emitted)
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
			if diag.Col != tc.wantCol {
				t.Errorf("diagnostic col = %d, want %d (%v)", diag.Col, tc.wantCol, err)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic Msg = %q, want it to contain %q", diag.Msg, tc.wantMsg)
			}
		})
	}
}
