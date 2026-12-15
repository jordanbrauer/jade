package jade_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"html/template"
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// attrInterpTemplate compiles inline Pug and parses/executes the emitted
// html/template with the runtime helpers and optional app funcs.
func attrInterpTemplate(t *testing.T, name, source string, funcs template.FuncMap, data any) (emitted, rendered string) {
	t.Helper()
	emitted, err := jade.Parse(name, []byte(source))
	if err != nil {
		t.Fatalf("Parse(%s): %v", name, err)
	}
	if emitted == "" {
		t.Fatalf("Parse(%s) returned no emitted source", name)
	}
	tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(funcs).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute emitted template: %v\n%s", err, emitted)
	}
	return emitted, out.String()
}

// TestAttributeInterpolationEscapingBoundaries covers contextual escaping for
// URL, class and data attributes: escaped #{} segments are context-escaped by
// html/template, trusted !{} segments stay restricted in attribute context,
// literal text keeps its normal attribute escaping, and unsafe URLs are
// defanged.
func TestAttributeInterpolationEscapingBoundaries(t *testing.T) {
	cases := []struct {
		name      string
		source    string
		data      any
		wantEmit  []string
		wantAttr  map[string]map[string]string
		notRender []string
	}{
		{
			name:     "url path and query",
			source:   `a#link(href="/items/#{ID}?q=#{Query}") link` + "\n",
			data:     map[string]any{"ID": "42", "Query": "x=1&y=2"},
			wantEmit: []string{`href="/items/{{ .ID }}?q={{ .Query }}"`},
			wantAttr: map[string]map[string]string{"link": {"href": "/items/42?q=x%3d1%26y%3d2"}},
		},
		{
			name:      "unsafe url escaped is defanged",
			source:    `a#link(href="#{URL}") link` + "\n",
			data:      map[string]any{"URL": "javascript:alert(1)"},
			wantEmit:  []string{`href="{{ .URL }}"`},
			wantAttr:  map[string]map[string]string{"link": {"href": "#ZgotmplZ"}},
			notRender: []string{"javascript:", "alert(1)"},
		},
		{
			name:      "unsafe url trusted is still attribute restricted",
			source:    `a#link(href="!{URL}") link` + "\n",
			data:      map[string]any{"URL": "javascript:alert(1)"},
			wantEmit:  []string{`href="{{ safeHTML (.URL) }}"`},
			wantAttr:  map[string]map[string]string{"link": {"href": "#ZgotmplZ"}},
			notRender: []string{"javascript:", "alert(1)"},
		},
		{
			name:      "data attribute escaped markup and quotes",
			source:    `div#x(data-v="pre #{Value}")` + "\n",
			data:      map[string]any{"Value": `<b>&"q"`},
			wantEmit:  []string{`data-v="pre {{ .Value }}"`},
			wantAttr:  map[string]map[string]string{"x": {"data-v": `pre <b>&"q"`}},
			notRender: []string{"<b>"},
		},
		{
			name:      "trusted data attribute strips tags",
			source:    `div#x(data-v="pre !{Value} post")` + "\n",
			data:      map[string]any{"Value": "<b>hi</b>"},
			wantEmit:  []string{`data-v="pre {{ safeHTML (.Value) }} post"`},
			wantAttr:  map[string]map[string]string{"x": {"data-v": "pre hi post"}},
			notRender: []string{"<b>"},
		},
		{
			name:     "class merges shorthand and interpolation",
			source:   `div#x.foo(class="#{Class} bar")` + "\n",
			data:     map[string]any{"Class": "baz"},
			wantEmit: []string{`class="foo {{ .Class }} bar"`},
			wantAttr: map[string]map[string]string{"x": {"class": "foo baz bar"}},
		},
		{
			name:      "literal delimiter quotes are decoded and escaped",
			source:    `div#x(title="He said \"#{Value}\"")` + "\n",
			data:      map[string]any{"Value": `<hi>`},
			wantEmit:  []string{`title="He said &#34;{{ .Value }}&#34;"`},
			wantAttr:  map[string]map[string]string{"x": {"title": `He said "<hi>"`}},
			notRender: []string{"<hi>"},
		},
		{
			name:      "trusted attribute cannot inject live markup",
			source:    `div#x(title="js !{Value}")` + "\n",
			data:      map[string]any{"Value": `<img src=x onerror=alert(1)>`},
			wantEmit:  []string{`title="js {{ safeHTML (.Value) }}"`},
			wantAttr:  map[string]map[string]string{"x": {"title": "js "}},
			notRender: []string{"<img", "onerror="},
		},
		{
			name:     "escaped literal then interpolation",
			source:   `a#link(title="\#{Literal} #{URL}") link` + "\n",
			data:     map[string]any{"URL": "/u"},
			wantEmit: []string{`title="#{Literal} {{ .URL }}"`},
			wantAttr: map[string]map[string]string{"link": {"title": "#{Literal} /u"}},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, rendered := attrInterpTemplate(t, "attr.pug", tc.source, nil, tc.data)
			for _, want := range tc.wantEmit {
				if !strings.Contains(emitted, want) {
					t.Errorf("emitted source is missing %q\n%s", want, emitted)
				}
			}
			attrs := elementAttributes(t, rendered)
			for id, wantAttrs := range tc.wantAttr {
				got, ok := attrs[id]
				if !ok {
					t.Fatalf("element #%s is missing from rendered HTML: %s", id, rendered)
				}
				for name, want := range wantAttrs {
					if got[name] != want {
						t.Errorf("#%s %s = %q, want %q", id, name, got[name], want)
					}
				}
			}
			for _, unwanted := range tc.notRender {
				if strings.Contains(rendered, unwanted) {
					t.Errorf("rendered HTML unexpectedly contains %q: %s", unwanted, rendered)
				}
			}
		})
	}
}

// TestAttributeInterpolationExpressionsAndScope proves interpolated segments use
// the single Go expression language and resolve loop and mixin bindings. It also
// covers delimiter-quote styles and escaped delimiter quotes inside an
// expression.
func TestAttributeInterpolationExpressionsAndScope(t *testing.T) {
	appFuncs := template.FuncMap{
		"Upper": strings.ToUpper,
		"Add":   func(a, b int) int { return a + b },
	}
	cases := []struct {
		name         string
		source       string
		data         any
		wantRendered []string
	}{
		{
			name: "mixin parameter and ternary",
			source: strings.Join([]string{
				"mixin link(target)",
				`  a#m(href="/items/#{target}" title=Count > 2 ? "many" : "few")= target`,
				"+link(Item.ID)",
				"",
			}, "\n"),
			data:         map[string]any{"Item": map[string]any{"ID": "42"}, "Count": 3},
			wantRendered: []string{`<a id="m" href="/items/42" title="many">42</a>`},
		},
		{
			name:         "single quoted attribute with double quoted Go string",
			source:       `a#v(title='#{Upper("hi")}') link` + "\n",
			data:         nil,
			wantRendered: []string{`<a id="v" title="HI">link</a>`},
		},
		{
			name:         "double quoted attribute with escaped delimiter quotes",
			source:       `a#v(title="#{Upper(\"hi\")}") link` + "\n",
			data:         nil,
			wantRendered: []string{`<a id="v" title="HI">link</a>`},
		},
		{
			name:         "single quoted Pug string inside double quoted attribute",
			source:       `a#v(title="#{Upper('hi')}") link` + "\n",
			data:         nil,
			wantRendered: []string{`<a id="v" title="HI">link</a>`},
		},
		{
			name:         "escaped Go string with closing brace",
			source:       `a#v(title="#{Upper(\"a}b\")}") link` + "\n",
			data:         nil,
			wantRendered: []string{`<a id="v" title="A}B">link</a>`},
		},
		{
			name:         "escaped Go string with opening brace",
			source:       `a#v(title="#{Upper(\"a{b\")}") link` + "\n",
			data:         nil,
			wantRendered: []string{`<a id="v" title="A{B">link</a>`},
		},
		{
			name:         "double quoted Go string with braces in single quoted attribute",
			source:       `a#v(title='#{Upper("a}b")}') link` + "\n",
			data:         nil,
			wantRendered: []string{`<a id="v" title="A}B">link</a>`},
		},
		{
			name:         "index and arithmetic expressions",
			source:       `div#v(data-item=Items[0] data-sum="#{Add(2, 3)}")` + "\n",
			data:         map[string]any{"Items": []string{"one", "two"}},
			wantRendered: []string{`id="v"`},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, rendered := attrInterpTemplate(t, "attr.pug", tc.source, appFuncs, tc.data)
			for _, want := range tc.wantRendered {
				if !strings.Contains(rendered, want) {
					t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
				}
			}
			if tc.name == "index and arithmetic expressions" {
				attrs := elementAttributes(t, rendered)["v"]
				if attrs == nil {
					t.Fatalf("#v missing from %s", rendered)
				}
				if got, want := attrs["data-item"], "one"; got != want {
					t.Errorf("data-item = %q, want %q", got, want)
				}
				if got, want := attrs["data-sum"], "5"; got != want {
					t.Errorf("data-sum = %q, want %q", got, want)
				}
			}
		})
	}
}

// TestAttributeInterpolationDiagnostics proves unclosed, empty and malformed
// interpolation fail with a source-located *jade.Error (file, line, column) and
// no emitted source.
func TestAttributeInterpolationDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantLine int
		wantCol  int
		wantMsg  string
	}{
		{
			name:     "unterminated escaped form",
			source:   "a(href=\"/items/#{URL\") link\n",
			wantLine: 1,
			wantCol:  16,
			wantMsg:  "unterminated attribute-value interpolation (#{...}): expected '}'",
		},
		{
			name:     "unterminated trusted form",
			source:   "a(title=\"!{Count\") link\n",
			wantLine: 1,
			wantCol:  10,
			wantMsg:  "unterminated attribute-value interpolation (!{...}): expected '}'",
		},
		{
			name:     "empty escaped form",
			source:   "a(title=\"#{}\") link\n",
			wantLine: 1,
			wantCol:  10,
			wantMsg:  "attribute-value interpolation (#{...}) is missing an expression",
		},
		{
			name:     "empty trusted form",
			source:   "a(title=\"!{}\") link\n",
			wantLine: 1,
			wantCol:  10,
			wantMsg:  "attribute-value interpolation (!{...}) is missing an expression",
		},
		{
			name:     "unsupported expression",
			source:   "a(title=\"#{Count + }\") link\n",
			wantLine: 1,
			wantCol:  12,
			wantMsg:  "not a supported Go expression",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatalf("expected a diagnostic, got emitted:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compilation returned emitted source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("error is not a *jade.Error: %T %v", err, err)
			}
			if diag.Name != "views/page.pug" || diag.Line != tc.wantLine || diag.Col != tc.wantCol {
				t.Errorf("diagnostic location = %s:%d:%d, want views/page.pug:%d:%d", diag.Name, diag.Line, diag.Col, tc.wantLine, tc.wantCol)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic message %q does not contain %q", diag.Msg, tc.wantMsg)
			}
		})
	}
}

// TestAttributeInterpolationXML proves interpolated attributes are XML-escaped
// as whole attribute values in XML output mode and the result is well-formed
// XML. Trusted !{} still XML-escapes its dynamic value (xmlAttr always escapes).
func TestAttributeInterpolationXML(t *testing.T) {
	source := strings.Join([]string{
		"doctype xml",
		"root",
		`  item(id="item-#{ID}" label="v: #{Value}" trusted="t: !{Value}" data-count="#{A}#{B}")`,
		"",
	}, "\n")
	emitted, err := jade.New(nil, jade.WithOutputMode(jade.OutputXML)).Compile("feed.pug", []byte(source))
	if err != nil {
		t.Fatalf("Compile XML interpolation: %v", err)
	}
	if !strings.Contains(emitted, `{{ xmlAttr "id" ((printf "%v%v" "item-" .ID)) }}`) {
		t.Errorf("emitted XML source does not route the interpolation through xmlAttr:\n%s", emitted)
	}
	rendered := executeTemplate(t, "feed.pug", emitted, map[string]any{
		"ID":    "a b",
		"Value": `x & <y>`,
		"A":     1,
		"B":     2,
	})
	var doc struct {
		XMLName xml.Name `xml:"root"`
		Item    struct {
			ID        string `xml:"id,attr"`
			Label     string `xml:"label,attr"`
			Trusted   string `xml:"trusted,attr"`
			DataCount string `xml:"data-count,attr"`
		} `xml:"item"`
	}
	if err := xml.Unmarshal([]byte(rendered), &doc); err != nil {
		t.Fatalf("rendered XML is not well-formed: %v\n%s", err, rendered)
	}
	if doc.Item.ID != "item-a b" || doc.Item.Label != `v: x & <y>` || doc.Item.Trusted != `t: x & <y>` || doc.Item.DataCount != "12" {
		t.Errorf("XML interpolated attributes did not round-trip: %+v\n%s", doc, rendered)
	}
	if strings.Contains(rendered, "<y>") || !strings.Contains(rendered, "&lt;y&gt;") {
		t.Errorf("XML attribute value was not escaped:\n%s", rendered)
	}
}

// TestAttributeInterpolationWithSpreadAndEqualsTrust covers composition with
// existing attribute features: interpolated base attributes with &attributes
// keep spread escaping, and an explicit != attribute marks an interpolated
// value trusted under attribute-context escaping.
func TestAttributeInterpolationWithSpreadAndEqualsTrust(t *testing.T) {
	source := "div#spread.foo(class=\"bar #{Class}\" data-x=\"x #{Value}\")&attributes(Attrs)\n"
	emitted, rendered := attrInterpTemplate(t, "spread.pug", source, nil, map[string]any{
		"Class": "baz",
		"Value": "<y>",
		"Attrs": map[string]any{"data-y": "z"},
	})
	if !strings.Contains(emitted, "spreadAttrs") {
		t.Errorf("interpolated spread did not route through spreadAttrs:\n%s", emitted)
	}
	attrs := elementAttributes(t, rendered)["spread"]
	if got, want := attrs["class"], "foo bar baz"; got != want {
		t.Errorf("class = %q, want %q\n%s", got, want, rendered)
	}
	if got, want := attrs["data-x"], "x <y>"; got != want {
		t.Errorf("data-x = %q, want %q\n%s", got, want, rendered)
	}
	if got, want := attrs["data-y"], "z"; got != want {
		t.Errorf("data-y = %q, want %q\n%s", got, want, rendered)
	}

	trustedSource := "div#trusted(title!=\"before #{Markup} after\")\n"
	emitted, rendered = attrInterpTemplate(t, "trust.pug", trustedSource, nil, map[string]any{
		"Markup": "<b>hi</b>",
	})
	if !strings.Contains(emitted, `title="{{ safeHTML ((printf "%v%v%v" "before " .Markup " after")) }}"`) {
		t.Errorf("explicit != did not mark the interpolated value trusted:\n%s", emitted)
	}
	if got, want := elementAttributes(t, rendered)["trusted"]["title"], "before hi after"; got != want {
		t.Errorf("trusted title = %q, want %q\n%s", got, want, rendered)
	}

	spreadTrusted := "a#spread-trusted(href=\"!{URL}\")&attributes(Empty)\n"
	emitted, rendered = attrInterpTemplate(t, "spread-trust.pug", spreadTrusted, nil, map[string]any{
		"URL":   "javascript:alert(1)",
		"Empty": map[string]any{},
	})
	if strings.Contains(rendered, "javascript:") {
		t.Errorf("trusted interpolated URL with a spread was not defanged:\n%s\n%s", rendered, emitted)
	}
	if got, want := elementAttributes(t, rendered)["spread-trusted"]["href"], "#ZgotmplZ"; got != want {
		t.Errorf("spread trusted href = %q, want %q\n%s", got, want, rendered)
	}

	// Adjacent non-string segments concatenate without fmt.Sprint inserting a
	// space in the single-expression paths (spread, XML, explicit !=).
	adjacent := "div#direct(data-v=\"#{A}#{B}\")&attributes(Empty)\n"
	emitted, rendered = attrInterpTemplate(t, "adjacent.pug", adjacent, nil, map[string]any{
		"A":     1,
		"B":     2,
		"Empty": map[string]any{},
	})
	if got, want := elementAttributes(t, rendered)["direct"]["data-v"], "12"; got != want {
		t.Errorf("adjacent spread data-v = %q, want %q\n%s\n%s", got, want, rendered, emitted)
	}
	directOnly := "div#direct(data-v=\"#{A}#{B}\")\n"
	_, rendered = attrInterpTemplate(t, "adjacent-direct.pug", directOnly, nil, map[string]any{"A": 1, "B": 2})
	if got, want := elementAttributes(t, rendered)["direct"]["data-v"], "12"; got != want {
		t.Errorf("adjacent direct data-v = %q, want %q\n%s", got, want, rendered)
	}

	// A trusted !{} segment must not relax escaping for sibling literal or
	// escaped segments when the tag also carries a spread.
	const mixedSource = `div#mixed(data-v="lit <x> #{A} trust !{A}")`
	_, directRendered := attrInterpTemplate(t, "mixed.pug", mixedSource+"\n", nil, map[string]any{
		"A": "<b>hi</b>",
	})
	_, spreadRendered := attrInterpTemplate(t, "mixed-spread.pug", mixedSource+"&attributes(Empty)\n", nil, map[string]any{
		"A":     "<b>hi</b>",
		"Empty": map[string]any{},
	})
	const wantMixed = `lit &lt;x&gt; &lt;b&gt;hi&lt;/b&gt; trust hi`
	if got := rawAttr(t, directRendered, "data-v"); got != wantMixed {
		t.Errorf("direct mixed data-v = %q, want %q\n%s", got, wantMixed, directRendered)
	}
	if got := rawAttr(t, spreadRendered, "data-v"); got != wantMixed {
		t.Errorf("spread mixed data-v = %q, want %q\n%s", got, wantMixed, spreadRendered)
	}
}

// TestAttributeInterpolationNoJavaScript compiles the matrix fixture and proves
// a script-shaped interpolated value stays escaped attribute data: no script
// element or executable JavaScript reaches the rendered HTML or emitted source.
func TestAttributeInterpolationNoJavaScript(t *testing.T) {
	fsys := fixtureFS(t)
	emitted, rendered := compileAndExecute(t, jade.New(fsys), fsys, "matrix/attr-interpolation.pug", matrixData())
	assertNoJavaScript(t, emitted)
	if strings.Contains(rendered, "<script") {
		t.Errorf("rendered HTML contains a script element:\n%s", rendered)
	}
	if strings.Contains(rendered, "javascript:") {
		t.Errorf("rendered HTML contains a javascript: URL:\n%s", rendered)
	}
	// The script-shaped payload is text inside the data attribute, preserved
	// exactly by the browser's entity decoding, never parsed as markup.
	attrs := elementAttributes(t, rendered)["attr-injection"]
	if attrs == nil {
		t.Fatalf("#attr-injection is missing from rendered HTML:\n%s", rendered)
	}
	if got, want := attrs["data-injection"], `prefix "><script>window.pwned = 1</script>`; got != want {
		t.Errorf("data-injection = %q, want %q", got, want)
	}
}

// TestAttributeInterpolationSpreadParity proves a bound interpolated attribute
// rendered through spreadAttrs matches the non-spread attribute-context path:
// URL query escaping/normalization, on* JS handlers, and typed template.URL,
// template.JS and template.HTML values.
func TestAttributeInterpolationSpreadParity(t *testing.T) {
	cases := []struct {
		name   string
		source string // no trailing newline
		data   map[string]any
		attr   string
		want   string
	}{
		{
			name:   "url query context",
			source: `a#v(href="/items/#{ID}?q=#{Q}") link`,
			data:   map[string]any{"ID": "42", "Q": "x=1&y=2"},
			attr:   "href",
			want:   `/items/42?q=x%3d1%26y%3d2`,
		},
		{
			name:   "onclick js context",
			source: `button#v(onclick="alert(#{X})") go`,
			data:   map[string]any{"X": "hi"},
			attr:   "onclick",
			want:   `alert(&#34;hi&#34;)`,
		},
		{
			name:   "typed template URL",
			source: `a#v(href="#{U}") link`,
			data:   map[string]any{"U": template.URL("javascript:alert(1)")},
			attr:   "href",
			want:   `javascript:alert%281%29`,
		},
		{
			name:   "typed template JS",
			source: `button#v(onclick="#{J}") go`,
			data:   map[string]any{"J": template.JS("go()")},
			attr:   "onclick",
			want:   `go()`,
		},
		{
			name:   "typed template HTML in plain attribute",
			source: `div#v(data-x="#{H}")`,
			data:   map[string]any{"H": template.HTML("<b>hi</b>")},
			attr:   "data-x",
			want:   `hi`,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			data := map[string]any{"Empty": map[string]any{}}
			for k, v := range tc.data {
				data[k] = v
			}
			_, direct := attrInterpTemplate(t, "direct.pug", tc.source+"\n", nil, data)
			_, spread := attrInterpTemplate(t, "spread.pug", tc.source+"&attributes(Empty)\n", nil, data)
			directVal := rawAttr(t, direct, tc.attr)
			spreadVal := rawAttr(t, spread, tc.attr)
			if spreadVal != directVal {
				t.Errorf("spread %s = %q, want parity with direct %q\n--- direct ---\n%s\n--- spread ---\n%s", tc.attr, spreadVal, directVal, direct, spread)
			}
			if directVal != tc.want {
				t.Errorf("direct %s = %q, want %q", tc.attr, directVal, tc.want)
			}
		})
	}
}
