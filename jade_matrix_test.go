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

// mixedAttrsFixture is shared by the mixed-attribute regression test and the
// orphan-fixture check, so the fixture cannot be silently dropped from both.
const mixedAttrsFixture = "matrix/mixed-attrs.pug"

// Matrix feature names. Each constant is the exact first cell of a row in the
// docs/compatibility.md v1 support matrix. The support matrix is parsed from
// docs/compatibility.md by TestSupportMatrixCoverage, and every deferred/
// rejected feature is tied to the deferred task named in that row's notes
// (m-6, or m-7 for L2/L3).
const (
	featureDoctype              = "`doctype html` and XHTML/legacy variants"
	featureTags                 = "tags, nested indentation"
	featureVoid                 = "void tags"
	featureShorthand            = "`.class` / `#id` shorthand"
	featureLiteralAttrs         = "literal attributes"
	featureAttrExprs            = "attribute expressions"
	featureBoolAttrs            = "conditional boolean attributes"
	featureAttrSpread           = "attribute spread `&attributes(...)`"
	featureText                 = "plain text and piped text"
	featureInterpolation        = "interpolation `#{expr}`"
	featureTagInterpolation     = "tag interpolation `#[tag]`"
	featureEscapedInterpolation = "escaped interpolation `\\#{expr}`"
	featureAttrInterpolation    = "attribute-value interpolation"
	featureUnescapedInterp      = "unescaped interpolation `!{expr}`"
	featureBuffered             = "buffered code `= expr`"
	featureUnescapedBuffered    = "unescaped buffered `!= expr`"
	featureUnbuffered           = "unbuffered code `- ...`"
	featureIf                   = "`if` / `else if` / `else`"
	featureUnless               = "`unless`"
	featureEach                 = "`each val in expr`"
	featureEachKey              = "`each val, key in expr`"
	featureEachElse             = "`each ... else`"
	featureFor                  = "`for val in expr`"
	featureWhile                = "`while expr`"
	featureCase                 = "`case expr` / `when` / `default`"
	featureMixins               = "mixins with args"
	featureMixinRest            = "rest mixin parameters `...args`"
	featureMixinBlocks          = "mixin blocks"
	featureIncludes             = "includes"
	featureExtends              = "`extends` / `block` / `append` / `prepend`"
	featureComments             = "comments `//` / `//-`"
	featureRawHTML              = "raw HTML lines"
	featureScriptStyle          = "`script.` / `style.` blocks"
	featureDoctypeXML           = "`doctype xml` / XML output"
	featureFilters              = "filters (`:markdown`, etc.)"
	featureGoFilter             = "`:go` filter"
)

// matrixData is the fixture data for the matrix evidence templates.
func matrixData() map[string]any {
	return map[string]any{
		"Checked":   true,
		"Unchecked": false,
		"Value":     "Ada",
		"Markup":    "<b>hi</b>",
		"Typed":     template.HTML("<b>typed</b>"),
		"Items":     []string{"one", "two"},
		"Empty":     []string{},
		"Keyed":     []string{"one", "two"},
		"Count":     3,
		"Status":    "live",
		"Level":     2,
		"Active":    true,
		"Script":    template.JS(`[{"name":"Ada"}]`),
		"URL":       "/u?a=1&b=2",
		"Title":     "Prepend",
		"Item":      map[string]any{"ID": "42", "Name": "widget"},
		"Query":     "x=1&y=2",
		"AttrClass": "chip-active",
		"AttrData":  "data value",
		"UnsafeURL": "javascript:alert(1)",
		"Injection": `"><script>window.pwned = 1</script>`,
		"AttrItems": []map[string]any{
			{"ID": "one", "Name": "first"},
			{"ID": "two", "Name": "second"},
		},
		"Attrs": map[string]any{
			"data-role": "card",
			"title":     `Tom & "Jerry" <b>`,
			"hidden":    true,
			"disabled":  false,
			"data-none": nil,
		},
		"BaseClass":          "from-base",
		"SpreadClasses":      map[string]any{"class": []string{"from-spread", "tail"}, "data-spread": "yes"},
		"SpreadIDAttrs":      map[string]any{"id": "spread-id"},
		"SpreadOtherIDAttrs": map[string]any{"id": "other-id"},
		"RemoveIDAttrs":      map[string]any{"id": false},
		"EmptyAttrs":         map[string]string{},
		"SpreadItems": []map[string]any{
			{"data-item": "one"},
			{"data-item": "two"},
		},
		"BaseID":           "base-id",
		"XMLText":          `A & B < C > D "q" 'a'`,
		"XMLAttr":          `Tom & "Jerry" <tag>`,
		"XMLURL":           "https://example.com/rss?a=1&b=2",
		"XMLScriptPayload": `<script>alert(1)</script>`,
		"XMLWhitespace":    "line1\tline2\nline3",
	}
}

// matrixEvidence is one executable proof for a supported or restricted matrix
// row. want fragments are asserted against the rendered HTML; the emitted
// checks pin diagnostics/comment handling that html/template removes at
// execution.
type matrixEvidence struct {
	feature     string
	fixture     string // path relative to testdata/
	xmlMode     bool   // compile with jade.WithOutputMode(jade.OutputXML)
	data        any
	want        []string
	wantEmitted []string
	notEmitted  []string
}

// supportMatrixEvidence covers every yes/restricted row. A fixture appears more
// than once when one file proves several rows.
var supportMatrixEvidence = []matrixEvidence{
	{
		feature: featureDoctype,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{"<!DOCTYPE html>"},
	},
	{
		feature: featureDoctype,
		fixture: "matrix/doctype.pug",
		want:    []string{`<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN"`},
	},
	{
		// XML output mode emits doctype xml as a real processing instruction,
		// XML-escapes static/dynamic text and attribute values (including
		// special characters), and keeps control flow and mixin-free Pug
		// structure on the same Go expression language. The XML declaration is
		// not HTML-escaped and no JavaScript is executed.
		feature: featureDoctypeXML,
		fixture: "matrix/xml.pug",
		xmlMode: true,
		data:    matrixData(),
		want: []string{
			`<?xml version="1.0" encoding="utf-8"?>`,
			`<title>A &amp; B &lt; C &gt; D &#34;q&#34; &#39;a&#39;</title>`,
			`<description>Static &amp; &lt;text&gt; &#34;quoted&#34; &#39;apos&#39;</description>`,
			`<category>Interpolated: A &amp; B &lt; C &gt; D &#34;q&#34; &#39;a&#39;</category>`,
			`<link href="https://example.com/rss?a=1&amp;b=2" title="Tom &amp; &#34;Jerry&#34; &lt;tag&gt;" data-static="Tom &amp; &#34;Jerry&#34; &lt;tag&gt;"/>`,
			`<item id="Tom &amp; &#34;Jerry&#34; &lt;tag&gt;" data-ws="line1&#x9;line2&#xA;line3"><title>A &amp; B &lt; C &gt; D &#34;q&#34; &#39;a&#39;</title><guid>&lt;script&gt;alert(1)&lt;/script&gt;</guid><marker>line1&#x9;line2&#xA;line3</marker><note>Tom &amp; &#34;Jerry&#34; &lt;tag&gt;</note></item>`,
			`<item label="one"><title>one</title></item><item label="two"><title>two</title></item>`,
			`<item label="active"><title>Ada</title></item>`,
		},
		notEmitted: []string{"&lt;?xml", "<script", "javascript:", "function", "=>"},
	},
	{
		feature: featureTags,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<div class="nested"><p>nested</p></div>`},
	},
	{
		feature: featureVoid,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<img src="/pixel.gif" alt=""/>`},
	},
	{
		feature: featureShorthand,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<h1 id="page-title" class="heading" data-kind="matrix">`},
	},
	{
		feature: featureLiteralAttrs,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<html lang="en">`, `data-kind="matrix"`},
	},
	{
		feature: featureAttrExprs,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<input id="value" type="text" value="Ada"/>`},
	},
	{
		feature: featureBoolAttrs,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want: []string{
			// Literal true/false toggles the attribute's presence.
			`<input id="literal-on" type="checkbox" checked="checked"/>`,
			`<input id="literal-off"/>`,
			// A dynamic expression is a string value, not conditional presence.
			`<input id="on" type="checkbox" checked="true"/>`,
		},
	},
	{
		// A map spread emits each entry as an attribute, merges class values with
		// spaces, overrides a shorthand/expression id with a spread id (last
		// spread wins, false removes it), escapes attribute values, toggles
		// boolean attributes (true present, false/nil omitted), and works in
		// each loops and mixin bodies. No JavaScript is generated or executed.
		feature: featureAttrSpread,
		fixture: "matrix/attr-spread.pug",
		data:    matrixData(),
		want: []string{
			`<div id="spread-basic" data-bar="foo" data-role="card" hidden="hidden" title="Tom &amp; &#34;Jerry&#34; &lt;b&gt;"></div>`,
			`<div class="base from-base from-spread tail" id="spread-class" data-spread="yes"></div>`,
			`<div id="spread-id"></div>`,
			`<div id="other-id"></div><div></div><div class="foo" id="spread-empty"></div>`,
			`<ul id="spread-loop"><li data-item="one"></li><li data-item="two"></li></ul>`,
			`<section class="tile" data-role="card" hidden="hidden" title="Tom &amp; &#34;Jerry&#34; &lt;b&gt;"></section>`,
		},
		notEmitted: []string{"<script", "javascript:", "function", "=>"},
	},
	{
		feature: featureText,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{"Plain text with a", "Plain piped text with a leading pipe line."},
	},
	{
		feature: featureInterpolation,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<p id="interpolated">Interpolated: &lt;b&gt;hi&lt;/b&gt;</p>`},
	},
	{
		// Backslash-escaped interpolation is literal text in both text and
		// quoted attribute contexts, while unescaped interpolation in the same
		// fixture still evaluates through the expression language. Attribute
		// values escape their literal characters normally. No JavaScript is
		// emitted or executed for a JavaScript-looking literal expression.
		feature: featureEscapedInterpolation,
		fixture: "matrix/escaped-interpolation.pug",
		data:    matrixData(),
		want: []string{
			`<p id="escaped-hash">Literal hash: #{Markup}</p>`,
			`<p id="unescaped-hash">Dynamic hash: &lt;b&gt;hi&lt;/b&gt;</p>`,
			`<p id="escaped-bang">Literal bang: !{Markup}</p>`,
			`<p id="unescaped-bang">Trusted bang: <b>hi</b></p>`,
			`<p id="escaped-js">Literal script: #{window.pwned = 1}</p>`,
			`<p id="escaped-quotes">Literal quotes: #{"}"} and !{'}'}</p>`,
			`<div id="escaped-attrs" data-hash="#{Markup}" data-bang="!{Markup}" data-mixed="before #{Markup} after" data-quote="say &#34;#{Markup}&#34;" data-special="#{A &amp; B &lt; C}"></div>`,
			`<p id="escaped-normal">Still normal: Ada</p>`,
		},
		wantEmitted: []string{
			`Literal hash: #{Markup}`,
			`Literal script: #{window.pwned = 1}`,
			`data-hash="#{Markup}"`,
			`data-special="#{A &amp; B &lt; C}"`,
		},
		notEmitted: []string{"<script", "javascript:", "function", "=>"},
	},
	{
		// Server-side attribute-value interpolation in quoted values: URL,
		// class and data attributes compile to html/template actions in
		// attribute context, escaped #{...} stays context-escaped, trusted
		// !{...} goes through safeHTML but stays attribute-restricted, escaped
		// interpolation stays literal, loop variables resolve, and unsafe URLs
		// are defanged. No JavaScript is emitted or executed.
		feature: featureAttrInterpolation,
		fixture: "matrix/attr-interpolation.pug",
		data:    matrixData(),
		want: []string{
			`<a id="attr-url" href="/items/42?q=x%3d1%26y%3d2">link</a>`,
			`<div id="attr-class" class="chip chip-active">class merge</div>`,
			`<div id="attr-data" data-id="item-42" data-label="value data value">data</div>`,
			`<p id="attr-escaped" title="Title: &lt;b&gt;hi&lt;/b&gt;">escaped</p>`,
			`<p id="attr-trusted" title="Title: hi">trusted</p>`,
			`<p id="attr-escaped-markup" data-markup="value: &lt;b&gt;hi&lt;/b&gt;">escaped data</p>`,
			`<p id="attr-trusted-markup" data-markup="value: hi">trusted data</p>`,
			`<p id="attr-literal" data-literal="#{Markup}">literal</p>`,
			`<p id="attr-escaped-mixed" data-mixed="#{Literal} 42">literal mixed</p>`,
			`<a id="attr-unsafe" href="#ZgotmplZ">unsafe</a>`,
			`<a id="attr-trusted-unsafe" href="#ZgotmplZ">trusted unsafe</a>`,
			`<div id="attr-injection" data-injection="prefix &#34;&gt;&lt;script&gt;window.pwned = 1&lt;/script&gt;">injection</div>`,
			`<div id="attr-spread" data-id="id-42"></div>`,
			`<li><a href="/items/one" data-name="first">first</a></li><li><a href="/items/two" data-name="second">second</a></li>`,
		},
		wantEmitted: []string{
			`href="/items/{{ .Item.ID }}?q={{ .Query }}"`,
			`class="chip {{ .AttrClass }}"`,
			`data-id="item-{{ .Item.ID }}"`,
			`title="Title: {{ .Markup }}"`,
			`title="Title: {{ safeHTML (.Markup) }}"`,
			`data-literal="#{Markup}"`,
			`data-mixed="#{Literal} {{ .Item.ID }}"`,
			`href="{{ .UnsafeURL }}"`,
			`href="{{ safeHTML (.UnsafeURL) }}"`,
		},
		notEmitted: []string{"<script", "javascript:", "function", "=>"},
	},
	{
		feature: featureTagInterpolation,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<strong>tag interpolated</strong>`},
	},
	{
		feature: featureBuffered,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<p id="escaped">&lt;b&gt;hi&lt;/b&gt;</p>`},
	},
	{
		feature: featureBuffered,
		fixture: "matrix/trusted.pug",
		data:    matrixData(),
		want:    []string{`Trusted interpolation: <b>hi</b>`, `Typed HTML:<b>typed</b>`},
	},
	{
		feature: featureUnescapedInterp,
		fixture: "matrix/trusted.pug",
		data:    matrixData(),
		want: []string{
			`Trusted interpolation: <b>hi</b>`,
			// html/template still JS-escapes the value in a script context, even
			// though safeHTML marks it as template.HTML.
			`var trusted = [{"name":"Ada"}];`,
			`\u003cb\u003ehi\u003c/b\u003e`,
			// safeHTML collapses template.JS to template.HTML, so the typed
			// value is a JS string here; typed script data must use #{}.
			`var typed = "[{\"name\":\"Ada\"}]";`,
			// CSS context rejects the unsafe value instead of injecting it.
			`body { color: ZgotmplZ; }`,
		},
	},
	{
		feature: featureUnescapedBuffered,
		fixture: "matrix/trusted.pug",
		data:    matrixData(),
		want: []string{
			`Trusted code:<b>hi</b>`,
			`Typed unescaped:<b>typed</b>`,
			// Unescaped attribute values stay attribute-context escaped: the
			// plain value is entity-escaped, the safeHTML value is normalised
			// (angle brackets are dropped) but never becomes live markup.
			`title="&lt;b&gt;hi&lt;/b&gt;"`,
			`data-unescaped="hi"`,
			// A quoted attribute literal with != is static author text and is
			// emitted as written.
			`title="<b>literal</b>"`,
		},
	},
	{
		feature: featureIf,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<p id="if">if-branch</p>`, `<p id="else-if">else-if-branch</p>`, `<p id="else">else-branch</p>`},
	},
	{
		feature: featureUnless,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<p id="unless">unless-branch</p>`},
	},
	{
		// String, int and bool when values, several when branches, a default
		// branch, a nested case, and a case without a default. html/template
		// picks the branch on the server; no JavaScript is emitted.
		feature: featureCase,
		fixture: "matrix/case.pug",
		data:    matrixData(),
		want: []string{
			`<div id="case-string"><p id="case-live">live branch</p></div>`,
			`<div id="case-int"><p id="case-two">two</p></div>`,
			`<div id="case-bool"><p id="case-on">active</p></div>`,
			`<div id="case-nested"><p id="case-nested-hit">live with level two</p></div>`,
			// No when matches and there is no default branch: nothing renders.
			`<div id="case-no-default"></div>`,
			// No when matches and a default branch exists: the default renders.
			`<div id="case-default"><p id="case-default-hit">default branch</p></div>`,
		},
	},
	{
		feature: featureEach,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<ul id="each"><li>one</li><li>two</li></ul>`},
	},
	{
		feature: featureEachKey,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<ul id="each-key"><li data-key="0">one</li><li data-key="1">two</li></ul>`},
	},
	{
		feature: featureEachElse,
		fixture: "matrix/each-empty.pug",
		data:    matrixData(),
		want:    []string{`<ul id="empty"><li>none</li></ul>`},
	},
	{
		feature: featureFor,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<ul id="for"><li>one</li><li>two</li></ul>`},
	},
	{
		feature: featureMixins,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<span class="badge-new">new</span>`},
	},
	{
		// A trailing rest parameter receives zero, one or many trailing
		// arguments as template data, including alongside fixed parameters.
		// The fixture is executed on the server; no JavaScript is emitted.
		feature: featureMixinRest,
		fixture: "matrix/mixin-rest.pug",
		data:    matrixData(),
		want: []string{
			`<ul id="zero"></ul>`,
			`<ul id="one"><li>Ada</li></ul>`,
			`<ul id="many"><li>a</li><li>b</li><li>c</li></ul>`,
			`<ul id="mixed"><li>Ada</li><li>3</li><li>one</li></ul>`,
			`<ul id="ternary"><li>many</li></ul>`,
			`<p class="chip-label">Tags</p><p class="chip-count">3</p><p class="chip-first">Ada</p>`,
			`<span class="chip">Ada</span><span class="chip">two</span><span class="chip">three</span>`,
			`<p class="only-count">0</p>`,
			`<p class="only-count">2</p>`,
		},
		notEmitted: []string{"<script", "javascript:", "function", "=>"},
	},
	{
		// Caller indented content renders at the definition's `block`
		// placeholder, `if block` presence tests are folded on the server, and
		// nested, forwarded and repeated blocks resolve per use. The fixture
		// contains no script: the emitted source must not contain a literal
		// block element, the old comment placeholder, or JavaScript.
		feature: featureMixinBlocks,
		fixture: "matrix/mixin-block.pug",
		data:    matrixData(),
		want: []string{
			`<div class="card"><h2>With block</h2><p>card body</p></div>`,
			// No caller block: `if block` folds to the else branch.
			`<div class="card"><h2>Without block</h2><p class="card-empty">no content</p></div>`,
			// Arguments and block content together.
			`<div class="panel"><h1>Panel title</h1><p>panel body</p></div>`,
			// A mixin forwards its block to a nested mixin.
			`<div class="panel"><h1>Page title</h1><p>forwarded body</p></div>`,
			// A mixin call inside caller block content.
			`<h2>Outer</h2>`,
			`<div class="card"><h2>Inner</h2><p>deep body</p></div>`,
			// `block` inside `each`: the caller content renders per iteration.
			`<ul><li><span>item content</span></li><li><span>item content</span></li></ul>`,
			// Caller block content containing `if`.
			`<div class="card"><h2>Conditional</h2><p>active body</p></div>`,
		},
		notEmitted: []string{"<block>", "{{/* block */}}", "<script", "function"},
	},
	{
		feature: featureIncludes,
		fixture: "includes/page.pug",
		want:    []string{`<p>pug widget</p>`, `<p>jade only</p>`},
	},
	{
		feature: featureIncludes,
		fixture: "includes/raw/page.pug",
		want:    []string{`<em>raw template fragment</em>`, "# Notes"},
	},
	{
		feature: featureIncludes,
		fixture: "v2/includes/index-a.pug",
		want:    []string{"console.log('You are awesome');", "color: red;"},
	},
	{
		feature: featureExtends,
		fixture: "compiler/inheritance/page.pug",
		data:    matrixData(),
		want:    []string{`<script src="/prepended.js"></script><script src="/default.js"></script>`},
	},
	{
		feature: featureExtends,
		fixture: "v2/inheritance/page-b.pug",
		want:    []string{`<script src="/vendor/jquery.js"></script>`, `<script src="/vendor/three.js"></script>`},
	},
	{
		feature: featureExtends,
		fixture: "v2/inheritance/page-c.pug",
		want:    []string{`<script src="/vendor/caustic.js"></script>`, `<script src="/game.js"></script>`},
	},
	{
		feature:     featureComments,
		fixture:     "matrix/supported.pug",
		data:        matrixData(),
		want:        []string{`<p id="comments">comments</p>`},
		wantEmitted: []string{"A buffered comment for HTML readers."},
		notEmitted:  []string{"An omitted comment for template writers."},
	},
	{
		// :markdown runs the built-in server-side goldmark filter at compile
		// time. Its output is trusted HTML rendered as markup; raw HTML in the
		// Markdown source is omitted (safe mode), so no script executes, and
		// template actions in the Markdown body stay literal data.
		feature: featureFilters,
		fixture: "matrix/filter-markdown.pug",
		data:    matrixData(),
		want: []string{
			`<div id="markdown"><h1>Page title</h1>`,
			`<p>A <strong>bold</strong> and <em>em</em> paragraph with <code>code</code>.</p>`,
			`<li>one</li>`,
			`<li>two</li>`,
			`<p>Literal template text: <code>{{ Value }}</code> stays literal.</p>`,
		},
		wantEmitted: []string{"raw HTML omitted"},
		notEmitted:  []string{"<script", "window.pwned", "javascript:", "function", "=>"},
	},
	{
		feature: featureRawHTML,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{`<section data-raw="html">raw HTML line</section>`},
	},
	{
		feature: featureScriptStyle,
		fixture: "matrix/supported.pug",
		data:    matrixData(),
		want:    []string{"var matrix = 1;", ".matrix { color: red }"},
	},
}

// TestSupportMatrixExecution executes the fixture evidence for every
// supported/restricted row and asserts the rendered fragments.
func TestSupportMatrixExecution(t *testing.T) {
	fsys := fixtureFS(t)
	c := jade.New(fsys)
	for _, tc := range supportMatrixEvidence {
		tc := tc
		t.Run(normaliseFeature(tc.feature)+"/"+strings.ReplaceAll(tc.fixture, "/", "_"), func(t *testing.T) {
			compiler := c
			if tc.xmlMode {
				compiler = jade.New(fsys, jade.WithOutputMode(jade.OutputXML))
			}
			emitted, rendered := compileAndExecute(t, compiler, fsys, tc.fixture, tc.data)
			for _, want := range tc.want {
				if !strings.Contains(rendered, want) {
					t.Errorf("rendered %s is missing %q\n--- rendered ---\n%s\n--- emitted ---\n%s", tc.fixture, want, rendered, emitted)
				}
			}
			for _, want := range tc.wantEmitted {
				if !strings.Contains(emitted, want) {
					t.Errorf("emitted %s is missing %q\n%s", tc.fixture, want, emitted)
				}
			}
			for _, unwanted := range tc.notEmitted {
				if strings.Contains(emitted, unwanted) {
					t.Errorf("emitted %s unexpectedly contains %q\n%s", tc.fixture, unwanted, emitted)
				}
			}
		})
	}
}

// TestMixedUnescapedAttributeFlags is the regression test for the mixed
// =/!= attribute flag bug: flushing a pending attribute must use that
// attribute's own flag, in either ordering. The emitted markers are asserted
// because html/template's attribute escaper normalises both forms to similar
// output, so rendered HTML alone would not catch a swapped flag.
func TestMixedUnescapedAttributeFlags(t *testing.T) {
	fsys := fixtureFS(t)
	emitted, rendered := compileAndExecute(t, jade.New(fsys), fsys, mixedAttrsFixture, matrixData())

	wantEmitted := []string{
		`<div id="mixed-a" href="{{ print .URL }}" title="{{ safeHTML (.Markup) }}"></div>`,
		`<div id="mixed-b" title="{{ safeHTML (.Markup) }}" href="{{ print .URL }}"></div>`,
		`<div id="mixed-c" title="{{ print .Markup }}" href="{{ safeHTML (.URL) }}"></div>`,
		`<div id="mixed-d" href="{{ safeHTML (.URL) }}" title="{{ print .Markup }}"></div>`,
		// Duplicate attributes merge and the explicit != marker wins; a merged
		// value is several fragments joined by the print built-in.
		`<div id="merged-a" a="{{ safeHTML ((print .Markup " " .URL)) }}"></div>`,
		`<div id="merged-b" a="{{ safeHTML ((print .URL " " .Markup)) }}"></div>`,
		`<div id="merged-class" class="{{ safeHTML ((print .Markup " " .URL)) }}"></div>`,
	}
	for _, want := range wantEmitted {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing %q\n%s", want, emitted)
		}
	}

	wantRendered := []string{
		`<div id="mixed-a" href="/u?a=1&amp;b=2" title="hi"></div>`,
		`<div id="mixed-b" title="hi" href="/u?a=1&amp;b=2"></div>`,
		`<div id="mixed-c" title="&lt;b&gt;hi&lt;/b&gt;" href="/u?a=1&amp;b=2"></div>`,
		`<div id="mixed-d" href="/u?a=1&amp;b=2" title="&lt;b&gt;hi&lt;/b&gt;"></div>`,
		`<div id="merged-a" a="hi /u?a=1&b=2"></div>`,
		`<div id="merged-b" a="/u?a=1&b=2 hi"></div>`,
		`<div id="merged-class" class="hi /u?a=1&b=2"></div>`,
	}
	for _, want := range wantRendered {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
}

// TestMixinArgumentInterpolationStaysLiteral pins the scope of attribute-value
// interpolation: it covers quoted attribute values, not mixin arguments. A
// mixin argument keeps its previous literal handling instead of being parsed as
// attribute-value interpolation.
func TestMixinArgumentInterpolationStaysLiteral(t *testing.T) {
	source := "mixin badge(label)\n  span= label\n+badge(\"a #{X} b\")\n"
	emitted, err := jade.Parse("views/page.pug", []byte(source))
	if err != nil {
		t.Fatalf("mixin argument interpolation must not raise the attribute diagnostic: %v", err)
	}
	if want := `{{ $label := "a #{X} b" }}`; !strings.Contains(emitted, want) {
		t.Fatalf("emitted source is missing the literal mixin argument %q\n%s", want, emitted)
	}
	tpl, err := template.New("page").Funcs(jade.RuntimeFuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, map[string]any{"X": "ignored"}); err != nil {
		t.Fatalf("execute emitted template: %v\n%s", err, emitted)
	}
	if want := "<span>a #{X} b</span>"; !strings.Contains(out.String(), want) {
		t.Fatalf("rendered HTML = %q, want it to contain %q", out.String(), want)
	}
}

// supportRow is one parsed docs/compatibility.md matrix row.
type supportRow struct {
	feature string
	status  string
	notes   string
}

// parseSupportMatrix reads the documented v1 support matrix so tests fail when
// the documentation and the compiler drift apart.
func parseSupportMatrix(t *testing.T) []supportRow {
	t.Helper()
	path := filepath.Join(repoRoot(t), "docs", "compatibility.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	lines := strings.Split(string(data), "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "## v1 support matrix" {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("%s has no ## v1 support matrix heading", path)
	}

	var rows []supportRow
	for _, line := range lines[start+1:] {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "### ") || strings.HasPrefix(trimmed, "## ") {
			break
		}
		if !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(trimmed, "|"), "|")
		if len(cells) != 3 {
			t.Fatalf("support matrix row %q has %d cells, want 3", trimmed, len(cells))
		}
		feature := strings.TrimSpace(cells[0])
		if feature == "Pug feature" || strings.HasPrefix(feature, "---") {
			continue
		}
		rows = append(rows, supportRow{
			feature: feature,
			status:  strings.TrimSpace(cells[1]),
			notes:   strings.TrimSpace(cells[2]),
		})
	}
	if len(rows) == 0 {
		t.Fatalf("%s has no matrix rows", path)
	}
	return rows
}

// TestCompatibilityMatrixLinks proves the public compatibility document is
// discoverable from both the README and PLAN.
func TestCompatibilityMatrixLinks(t *testing.T) {
	for _, name := range []string{"README.md", "PLAN.md"} {
		data, err := os.ReadFile(filepath.Join(repoRoot(t), name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if !strings.Contains(string(data), "docs/compatibility.md") {
			t.Errorf("%s does not link docs/compatibility.md", name)
		}
	}
}

// taskRef matches the deferred task link required in a deferred/rejected row.
// Most deferred Pug work lives in m-6; Lua L2/L3 work lives in m-7.
var taskRef = regexp.MustCompile(`m-(6|7) (TASK-\d+)`)

// TestSupportMatrixCoverage proves the matrix, the fixtures and the deferred
// tasks cannot drift: every supported/restricted row has execution evidence,
// every deferred/rejected row has a source-located diagnostic fixture linked to
// an existing m-6 or m-7 task, and no evidence or diagnostic exists outside the
// matrix.
func TestSupportMatrixCoverage(t *testing.T) {
	rows := parseSupportMatrix(t)
	byFeature := map[string]supportRow{}
	statuses := map[string]bool{"yes": true, "restricted": true, "deferred": true, "rejected": true}
	for _, row := range rows {
		if !statuses[row.status] {
			t.Errorf("matrix row %q has unknown status %q (want yes/restricted/deferred/rejected)", row.feature, row.status)
		}
		if _, dup := byFeature[row.feature]; dup {
			t.Errorf("matrix has duplicate row %q", row.feature)
		}
		byFeature[row.feature] = row
	}

	// Supported/restricted rows: each needs at least one execution fixture.
	executed := map[string]int{}
	for _, tc := range supportMatrixEvidence {
		executed[tc.feature]++
	}
	for feature := range executed {
		row, ok := byFeature[feature]
		if !ok {
			t.Errorf("execution evidence names feature %q, which is not a matrix row", feature)
			continue
		}
		if row.status != "yes" && row.status != "restricted" {
			t.Errorf("execution evidence names %q, but its matrix status is %q", feature, row.status)
		}
	}

	// Deferred/rejected rows: each needs a diagnostic fixture and a deferred task.
	diagnostics := map[string]unsupportedFixture{}
	for _, fixture := range unsupportedFixtures {
		if fixture.feature == "" {
			continue
		}
		if _, dup := diagnostics[fixture.feature]; dup {
			t.Errorf("two diagnostic fixtures claim feature %q", fixture.feature)
		}
		diagnostics[fixture.feature] = fixture
	}
	for feature := range diagnostics {
		row, ok := byFeature[feature]
		if !ok {
			t.Errorf("diagnostic fixture names feature %q, which is not a matrix row", feature)
			continue
		}
		if row.status != "deferred" && row.status != "rejected" {
			t.Errorf("diagnostic fixture names %q, but its matrix status is %q", feature, row.status)
		}
	}

	// Every matrix fixture must be referenced; an orphaned fixture would let a
	// row's evidence rot unnoticed.
	referenced := map[string]bool{mixedAttrsFixture: true}
	for _, tc := range supportMatrixEvidence {
		referenced[tc.fixture] = true
	}
	paths, err := filepath.Glob(filepath.Join(fixtureRoot(t), "matrix", "*.pug"))
	if err != nil {
		t.Fatalf("glob matrix fixtures: %v", err)
	}
	for _, p := range paths {
		rel := "matrix/" + filepath.Base(p)
		if !referenced[rel] {
			t.Errorf("matrix fixture %s is not referenced by matrix evidence or the mixed-attribute test", rel)
		}
	}

	// Task files must exist and belong to the linked milestone.
	tasks := backlogTasks(t)
	for _, row := range rows {
		switch row.status {
		case "yes", "restricted":
			if executed[row.feature] == 0 {
				t.Errorf("supported/restricted row %q has no execution evidence in supportMatrixEvidence", row.feature)
			}
			if task := taskRef.FindStringSubmatch(row.notes); task != nil {
				t.Errorf("non-deferred row %q links a task: %q", row.feature, row.notes)
			}
		case "deferred", "rejected":
			match := taskRef.FindStringSubmatch(row.notes)
			if match == nil {
				t.Errorf("%s row %q does not link its deferred task in the notes", row.status, row.feature)
				continue
			}
			milestone := "m-" + match[1]
			task := match[2]
			got, ok := tasks[task]
			if !ok {
				t.Errorf("row %q links %s, which is not a deferred task file under .backlog/tasks", row.feature, task)
			} else if got != milestone {
				t.Errorf("row %q links %s as %s, but the task belongs to %s", row.feature, task, milestone, got)
			}
			fixture, ok := diagnostics[row.feature]
			if !ok {
				t.Errorf("%s row %q has no source-located diagnostic fixture", row.status, row.feature)
				continue
			}
			if fixture.task != task {
				t.Errorf("row %q links %s but its diagnostic fixture is owned by %q", row.feature, task, fixture.task)
			}
		}
	}
}

// backlogTasks returns the deferred task IDs that live in .backlog/tasks and
// their milestone, so a matrix row cannot link a task that does not exist.
func backlogTasks(t *testing.T) map[string]string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(repoRoot(t), ".backlog", "tasks", "task-*.md"))
	if err != nil {
		t.Fatalf("glob backlog tasks: %v", err)
	}
	idPattern := regexp.MustCompile(`(?i)^task-(\d+)`)
	tasks := map[string]string{}
	for _, p := range paths {
		match := idPattern.FindStringSubmatch(filepath.Base(p))
		if match == nil {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		milestone := ""
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "milestone: ") {
				milestone = strings.TrimSpace(strings.TrimPrefix(line, "milestone: "))
				break
			}
		}
		if milestone != "m-6" && milestone != "m-7" {
			continue
		}
		tasks["TASK-"+match[1]] = milestone
	}
	return tasks
}

// repoRoot returns the directory holding this test file (the module root).
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source file")
	}
	return filepath.Dir(file)
}

// normaliseFeature turns a matrix feature into a stable subtest name.
func normaliseFeature(feature string) string {
	replacer := strings.NewReplacer("`", "", "/", "-", " ", "-", "(", "", ")", "", ".", "", ",", "")
	return replacer.Replace(feature)
}
