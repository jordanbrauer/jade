package jade_test

import (
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
	"golang.org/x/net/html"
)

// frontendFixture is the decision-15 fixture: HTMX, Alpine and Tailwind
// attributes in the forms real themes use. It is executed with this data so the
// dialect A expression attribute on #expression still renders next to the
// opaque client-side values.
const frontendFixture = "frontend/interop.pug"

var frontendData = map[string]any{"URL": "/items/1", "Class": "link"}

// frontendAttributes is the expected DOM attribute set of every element that
// carries an id in the fixture. It is written from the fixture source, not from
// compiler output: each name and value is what a browser must see after HTML
// entity decoding. If the compiler splits a value on punctuation, rewrites a
// quote, injects a backslash or drops an attribute, the comparison fails.
var frontendAttributes = map[string]map[string]string{
	"htmx": {
		"id":                   "htmx",
		"hx-get":               "/contacts",
		"hx-post":              "/contacts",
		"hx-put":               "/contacts/1",
		"hx-patch":             "/contacts/1",
		"hx-delete":            "/contacts/1",
		"hx-target":            "#contacts",
		"hx-swap":              "outerHTML settle:50ms",
		"hx-trigger":           "every 2s [document.visibilityState === 'visible']",
		"hx-vals":              `{"page": 1, "tags": ["a", "b"]}`,
		"hx-headers":           `{"X-Requested-With": "jade"}`,
		"hx-boost":             "true",
		"hx-push-url":          "true",
		"hx-indicator":         "#spinner",
		"hx-include":           "#contact-email",
		"hx-select":            "#contacts",
		"hx-ext":               "json-enc",
		"hx-confirm":           "Delete this contact? It isn't reversible.",
		"hx-on::after-request": "if (event.detail.successful) { console.log('saved') }",
		"hx-on:click":          "return true",
	},
	"contact-email": {
		"id":   "contact-email",
		"type": "email",
		"name": "email",
	},
	"spinner": {
		"id":    "spinner",
		"class": "spinner",
	},
	"alpine": {
		"id":                     "alpine",
		"x-data":                 "{ open: false, count: 0, label: 'Ada' }",
		"x-init":                 "count = 1",
		"x-effect":               "label = open ? 'open' : 'closed'",
		"x-show":                 "open",
		"x-cloak":                "x-cloak",
		"x-ignore":               "x-ignore",
		"x-ref":                  "root",
		"x-teleport":             "#portal",
		"x-transition:enter":     "transition ease-out duration-200",
		"@keydown.escape.window": "open = false",
		"@click.stop.prevent":    "count += 1",
		":class":                 "open ? 'is-open' : 'is-closed'",
		"x-on:click.outside":     "open = false",
		"x-bind:aria-expanded":   "open",
		"x-on:custom-event":      "count = $event.detail.count",
	},
	"alpine-if": {
		"id":   "alpine-if",
		"x-if": "open",
	},
	"alpine-text": {
		"id":     "alpine-text",
		"x-text": "label",
	},
	"alpine-for": {
		"id":    "alpine-for",
		"x-for": "item in [1, 2, 3]",
	},
	"alpine-model": {
		"id":          "alpine-model",
		"x-model":     "label",
		"x-modelable": "label",
		"x-html":      "label",
		"x-ref":       "item",
	},
	"tailwind": {
		"id":    "tailwind",
		"class": "hover:bg-red-500 sm:p-4 group-data-[state=open]:block data-[state=open]:bg-white bg-[url('/img/hero.png')] w-[calc(100%-2rem)] text-[color:var(--brand)] !p-0 bg-black/50",
	},
	"tailwind-arbitrary": {
		"id":    "tailwind-arbitrary",
		"class": `grid-cols-[repeat(2,minmax(0,1fr))] h-[calc(100vh-4rem)] after:content-['*'] bg-[url("/img/x.png")]`,
	},
	"punctuation": {
		"id":                 "punctuation",
		"data-double-quotes": `He said "hello"`,
		"data-single-quotes": "It's fine",
		"data-braces":        "{ not: a template }",
		"data-brackets":      "items[0][1]",
		"data-parens":        "calc(100% - (2 * 1rem))",
		"data-colons":        "hover:bg-black data-[state=open]:block",
		"data-json":          `{"name": "Ada", "pets": ["cat", "dog"]}`,
		"data-spaced-quote":  `a "quoted" word`,
	},
	"expression": {
		"id":    "expression",
		"href":  "/items/1",
		"class": "link",
	},
}

// TestFrontendAttributeInterop is the decision-15 acceptance test: the HTMX,
// Alpine and Tailwind fixture compiles through the FS-aware compiler, parses
// and executes as html/template, renders to its golden, and every attribute
// name and value survives into the parsed DOM exactly.
func TestFrontendAttributeInterop(t *testing.T) {
	fsys := fixtureFS(t)
	emitted, rendered := compileAndExecute(t, jade.New(fsys), fsys, frontendFixture, frontendData)

	if want := readGolden(t, fsys, frontendFixture); rendered != want {
		t.Fatalf("rendered HTML mismatch\n--- got ---\n%s\n--- want ---\n%s\n--- emitted ---\n%s", rendered, want, emitted)
	}

	got := elementAttributes(t, rendered)
	for id, want := range frontendAttributes {
		attrs, ok := got[id]
		if !ok {
			t.Errorf("element #%s is missing from the rendered HTML", id)
			continue
		}
		for name, wantVal := range want {
			val, ok := attrs[name]
			if !ok {
				t.Errorf("#%s is missing attribute %q", id, name)
				continue
			}
			if val != wantVal {
				t.Errorf("#%s %s = %q, want %q", id, name, val, wantVal)
			}
		}
		for name, val := range attrs {
			if _, ok := want[name]; !ok {
				t.Errorf("#%s has an unexpected attribute %s=%q", id, name, val)
			}
		}
	}
	for id := range got {
		if _, ok := frontendAttributes[id]; !ok {
			t.Errorf("rendered HTML has an unexpected element #%s", id)
		}
	}

	// Client-side JavaScript stays static text: the only template actions in
	// the emitted source are the two dialect A expression attributes on
	// #expression. Any evaluation or translation of an HTMX/Alpine/Tailwind
	// value would add an action here.
	if n := strings.Count(emitted, "{{"); n != 2 {
		t.Errorf("emitted source has %d template actions, want 2 (the #expression attributes)\n%s", n, emitted)
	}
	for _, want := range []string{`href="{{ print .URL }}"`, `class="{{ print .Class }}"`} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing the expression attribute %q\n%s", want, emitted)
		}
	}
	if strings.Contains(emitted, "ternary(") {
		t.Errorf("emitted source translated a client-side expression\n%s", emitted)
	}
	// The compiler must not inject backslash escapes into HTML attributes:
	// HTML has none, so they would reach client-side JavaScript as data.
	if strings.Contains(emitted, `\`) {
		t.Errorf("emitted source contains a backslash escape\n%s", emitted)
	}
	for _, want := range []string{
		`hx-on::after-request="if (event.detail.successful) { console.log(&#39;saved&#39;) }"`,
		`hx-trigger="every 2s [document.visibilityState === &#39;visible&#39;]"`,
		`@click.stop.prevent="count += 1"`,
		`x-on:custom-event="count = $event.detail.count"`,
		`hx-vals="{&#34;page&#34;: 1, &#34;tags&#34;: [&#34;a&#34;, &#34;b&#34;]}"`,
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source does not carry the client value %q verbatim\n%s", want, emitted)
		}
	}
}

// TestQuotedAttributeValuesStayOneValue proves a quoted value containing
// quotes, braces, brackets, parentheses and colons parses as one attribute
// value, keeps the characters a client-side expression needs, and gains no
// backslash escapes.
func TestQuotedAttributeValuesStayOneValue(t *testing.T) {
	cases := []struct {
		name   string
		source string
		attr   string
		want   string
	}{
		{
			name:   "single-quoted JSON",
			source: `div#v(x-data='{"open": false}')`,
			attr:   "x-data",
			want:   `{"open": false}`,
		},
		{
			name:   "single-quoted JSON with arrays",
			source: `div#v(hx-vals='{"a": 1, "b": [2, 3]}')`,
			attr:   "hx-vals",
			want:   `{"a": 1, "b": [2, 3]}`,
		},
		{
			name:   "escaped double quote",
			source: `div#v(@click="alert(\"hi\")")`,
			attr:   "@click",
			want:   `alert("hi")`,
		},
		{
			name:   "escaped double quote before a space",
			source: `div#v(data-x="a\" b")`,
			attr:   "data-x",
			want:   `a" b`,
		},
		{
			name:   "escaped single quote",
			source: `div#v(data-x='It\'s fine')`,
			attr:   "data-x",
			want:   "It's fine",
		},
		{
			name:   "braces and colons",
			source: `div#v(:class="{ 'is-open': open }")`,
			attr:   ":class",
			want:   "{ 'is-open': open }",
		},
		{
			name:   "brackets and parentheses",
			source: `div#v(data-args="grid-cols-[repeat(2,minmax(0,1fr))]")`,
			attr:   "data-args",
			want:   "grid-cols-[repeat(2,minmax(0,1fr))]",
		},
		{
			name:   "tailwind arbitrary value with colons",
			source: `div#v(data-cls="hover:bg-black data-[state=open]:block")`,
			attr:   "data-cls",
			want:   "hover:bg-black data-[state=open]:block",
		},
		{
			name:   "double colon event name",
			source: `div#v(hx-on::after-request="if (x) { y('z') }")`,
			attr:   "hx-on::after-request",
			want:   `if (x) { y('z') }`,
		},
		{
			name:   "double quotes inside a single-quoted value",
			source: `div#v(class='bg-[url("/img/a.png")]')`,
			attr:   "class",
			want:   `bg-[url("/img/a.png")]`,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("attr.pug", []byte(tc.source))
			if err != nil {
				t.Fatalf("jade.Parse(%s): %v", tc.source, err)
			}
			if strings.Contains(emitted, `\`) {
				t.Errorf("emitted source contains a backslash escape\n%s", emitted)
			}
			rendered := executeTemplate(t, "attr.pug", emitted, nil)
			attrs := elementAttributes(t, rendered)["v"]
			if attrs == nil {
				t.Fatalf("element #v is missing from %q", rendered)
			}
			if got := attrs[tc.attr]; got != tc.want {
				t.Errorf("%s = %q, want %q", tc.attr, got, tc.want)
			}
			if len(attrs) != 2 { // id + the value under test
				t.Errorf("value split into %d attributes: %v", len(attrs), attrs)
			}
		})
	}
}

// elementAttributes parses rendered HTML and returns the attributes of every
// element that carries an id, keyed by that id. Attribute values are the
// browser-visible values, with HTML entities decoded.
func elementAttributes(t *testing.T, rendered string) map[string]map[string]string {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(rendered))
	if err != nil {
		t.Fatalf("parse rendered HTML: %v", err)
	}
	out := map[string]map[string]string{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrs := make(map[string]string, len(n.Attr))
			for _, a := range n.Attr {
				attrs[a.Key] = a.Val
			}
			if id := attrs["id"]; id != "" {
				if _, dup := out[id]; dup {
					t.Errorf("rendered HTML repeats the element id %q", id)
				}
				out[id] = attrs
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return out
}
