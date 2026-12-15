package jade_test

import (
	"strings"
	"testing"

	"github.com/jordanbrauer/jade"
)

// TestEscapedInterpolationLeavesOnlyRealInterpolationsDynamic proves the
// fixture's escaped forms are static literal template text, not hidden
// template actions. Only the three unescaped interpolations emit actions, so a
// regression that evaluates an escaped expression or emits it as an action
// changes the action count or the exact static text.
func TestEscapedInterpolationLeavesOnlyRealInterpolationsDynamic(t *testing.T) {
	fsys := fixtureFS(t)
	emitted, rendered := compileAndExecute(t, jade.New(fsys), fsys, "matrix/escaped-interpolation.pug", matrixData())
	if got := strings.Count(emitted, "{{"); got != 3 {
		t.Fatalf("emitted source has %d template actions, want 3 (only the unescaped interpolations)\n%s", got, emitted)
	}
	for _, want := range []string{
		`<p id="escaped-hash">Literal hash: #{Markup}</p>`,
		`<p id="escaped-js">Literal script: #{window.pwned = 1}</p>`,
		`<p id="escaped-quotes">Literal quotes: #{"}"} and !{'}'}</p>`,
		`<div id="escaped-attrs" data-hash="#{Markup}" data-bang="!{Markup}" data-mixed="before #{Markup} after" data-quote="say &#34;#{Markup}&#34;" data-special="#{A &amp; B &lt; C}"></div>`,
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing static escaped interpolation %q\n%s", want, emitted)
		}
	}
	if strings.Contains(rendered, "<script") || strings.Contains(rendered, "javascript:") {
		t.Errorf("escaped interpolation produced executable markup: %s", rendered)
	}
}

// TestEscapedInterpolationXML proves escaped interpolation stays literal in
// XML output mode while literal text and attribute characters go through XML
// escaping like other static content.
func TestEscapedInterpolationXML(t *testing.T) {
	source := "doctype xml\nroot\n  item(label=\"\\#{A & B < C}\") Literal: \\#{XML <tag> &}\n"
	emitted, err := jade.New(nil, jade.WithOutputMode(jade.OutputXML)).Compile("escaped-xml.pug", []byte(source))
	if err != nil {
		t.Fatalf("compile escaped interpolation in XML mode: %v", err)
	}
	if want := `<item label="#{A &amp; B &lt; C}">Literal: #{XML &lt;tag&gt; &amp;}</item>`; !strings.Contains(emitted, want) {
		t.Errorf("emitted XML source is missing %q\n%s", want, emitted)
	}
	rendered := executeTemplate(t, "escaped-xml.pug", emitted, nil)
	if want := `<root><item label="#{A &amp; B &lt; C}">Literal: #{XML &lt;tag&gt; &amp;}</item></root>`; !strings.Contains(rendered, want) {
		t.Errorf("rendered XML is missing %q\n%s", want, rendered)
	}
}

// TestEscapedInterpolationAttributeBoundary covers quoted-attribute edge cases:
// attribute delimiter escapes inside escaped interpolation are literal text,
// escaped interpolation stays literal alongside attribute-value interpolation,
// and compact Go expressions that merely contain the characters "#{...}" remain
// expressions. Merged literal attributes preserve a literal backslash through
// the merge round trip.
func TestEscapedInterpolationAttributeBoundary(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantAttr string
	}{
		{
			name:     "double-quoted delimiter escapes",
			source:   `a#v(title="\#{say \"hi\"}") link`,
			wantAttr: `#{say "hi"}`,
		},
		{
			name:     "single-quoted delimiter escapes",
			source:   `a#v(title='\#{it\'s}') link`,
			wantAttr: `#{it's}`,
		},
		{
			name:     "escaped bang with special characters",
			source:   `a#v(title="\!{A & B < C}") link`,
			wantAttr: `!{A & B < C}`,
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
			if got := attrs["title"]; got != tc.wantAttr {
				t.Errorf("title = %q, want %q", got, tc.wantAttr)
			}
		})
	}

	t.Run("compact expression is not attribute interpolation", func(t *testing.T) {
		source := `a#v(title="a"+"#{X}") link` + "\n"
		emitted, err := jade.Parse("attr.pug", []byte(source))
		if err != nil {
			t.Fatalf("compact expression attribute must not be parsed as attribute interpolation: %v\n%s", err, emitted)
		}
		rendered := executeTemplate(t, "attr.pug", emitted, map[string]any{"X": "ignored"})
		attrs := elementAttributes(t, rendered)["v"]
		if attrs == nil {
			t.Fatalf("element #v is missing from %q", rendered)
		}
		if got, want := attrs["title"], "a#{X}"; got != want {
			t.Errorf("title = %q, want %q", got, want)
		}
	})

	t.Run("merged literal preserves literal backslash", func(t *testing.T) {
		source := `a#v(title="\\#{X}" title="Y") link` + "\n"
		emitted, err := jade.Parse("attr.pug", []byte(source))
		if err != nil {
			t.Fatalf("jade.Parse merged literal: %v\n%s", err, emitted)
		}
		rendered := executeTemplate(t, "attr.pug", emitted, nil)
		attrs := elementAttributes(t, rendered)["v"]
		if attrs == nil {
			t.Fatalf("element #v is missing from %q", rendered)
		}
		if got, want := attrs["title"], `\#{X} Y`; got != want {
			t.Errorf("title = %q, want %q", got, want)
		}
	})
}

// TestEscapedInterpolationTextContexts covers the other text-producing paths:
// long text, piped text, tag interpolation and script text all keep escaped
// interpolation literal and emit no template actions for it.
func TestEscapedInterpolationTextContexts(t *testing.T) {
	source := strings.Join([]string{
		"p#long.",
		"  Long text \\#{Value}",
		"| Piped \\!{Value}",
		"p#tag #[strong \\#{Value}]",
		"script.",
		"  var literal = \"\\#{window.pwned = 1}\";",
		"",
	}, "\n")
	emitted, err := jade.Parse("text.pug", []byte(source))
	if err != nil {
		t.Fatalf("jade.Parse text contexts: %v\n%s", err, emitted)
	}
	if got := strings.Count(emitted, "{{"); got != 0 {
		t.Fatalf("escaped interpolation emitted %d template actions, want 0\n%s", got, emitted)
	}
	rendered := executeTemplate(t, "text.pug", emitted, map[string]any{"Value": "Ada"})
	for _, want := range []string{
		"Long text #{Value}",
		"Piped !{Value}",
		"<strong>#{Value}</strong>",
		"#{window.pwned = 1}",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered text is missing literal escaped interpolation %q\n%s", want, rendered)
		}
	}
}
