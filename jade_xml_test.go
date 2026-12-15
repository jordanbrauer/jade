package jade_test

import (
	"encoding/xml"
	"errors"
	"html/template"
	"io"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade"
)

type xmlMatrixDoc struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel struct {
		Title       string `xml:"title"`
		Description string `xml:"description"`
		Category    string `xml:"category"`
		Link        struct {
			Href       string `xml:"href,attr"`
			Title      string `xml:"title,attr"`
			DataStatic string `xml:"data-static,attr"`
		} `xml:"link"`
		Items []struct {
			ID     string `xml:"id,attr"`
			Label  string `xml:"label,attr"`
			DataWS string `xml:"data-ws,attr"`
			Title  string `xml:"title"`
			GUID   string `xml:"guid"`
			Marker string `xml:"marker"`
			Note   string `xml:"note"`
		} `xml:"item"`
	} `xml:"channel"`
}

// TestXMLOutputDeclarationAndEscaping compiles the matrix XML fixture in XML
// output mode, parses the rendered document with stdlib encoding/xml, and
// checks that the declaration is a real processing instruction and that static
// and dynamic text/attribute values round-trip with XML escaping. It also
// proves no JavaScript is emitted or executed: the script-shaped payload is
// rendered as escaped XML text.
func TestXMLOutputDeclarationAndEscaping(t *testing.T) {
	fsys := fixtureFS(t)
	emitted, rendered := compileAndExecute(t, jade.New(fsys, jade.WithOutputMode(jade.OutputXML)), fsys, "matrix/xml.pug", matrixData())

	if !strings.HasPrefix(rendered, `<?xml version="1.0" encoding="utf-8"?>`) {
		t.Fatalf("rendered XML does not start with the XML declaration:\n%s", rendered)
	}
	if strings.Contains(rendered, "&lt;?xml") || strings.Contains(emitted, "&lt;?xml") {
		t.Fatalf("XML declaration was HTML-escaped\n--- rendered ---\n%s\n--- emitted ---\n%s", rendered, emitted)
	}
	if !strings.Contains(emitted, "xmlText") || !strings.Contains(emitted, "xmlAttr") {
		t.Fatalf("XML output did not use the XML escaping helpers:\n%s", emitted)
	}

	var doc xmlMatrixDoc
	if err := xml.Unmarshal([]byte(rendered), &doc); err != nil {
		t.Fatalf("rendered XML is not well-formed: %v\n%s", err, rendered)
	}
	text := `A & B < C > D "q" 'a'`
	attr := `Tom & "Jerry" <tag>`
	if doc.XMLName.Local != "rss" || doc.Version != "2.0" {
		t.Fatalf("XML root/version = %q/%q, want rss/2.0", doc.XMLName.Local, doc.Version)
	}
	if doc.Channel.Title != text {
		t.Errorf("channel/title = %q, want %q", doc.Channel.Title, text)
	}
	if doc.Channel.Description != `Static & <text> "quoted" 'apos'` {
		t.Errorf("channel/description = %q", doc.Channel.Description)
	}
	if doc.Channel.Category != "Interpolated: "+text {
		t.Errorf("channel/category = %q", doc.Channel.Category)
	}
	if doc.Channel.Link.Href != "https://example.com/rss?a=1&b=2" ||
		doc.Channel.Link.Title != attr || doc.Channel.Link.DataStatic != attr {
		t.Errorf("link attributes did not round-trip: %+v", doc.Channel.Link)
	}
	if len(doc.Channel.Items) != 4 {
		t.Fatalf("rendered %d items, want 4\n%s", len(doc.Channel.Items), rendered)
	}
	first := doc.Channel.Items[0]
	ws := "line1\tline2\nline3"
	if first.ID != attr || first.Title != text || first.GUID != `<script>alert(1)</script>` || first.Note != attr ||
		first.DataWS != ws || first.Marker != ws {
		t.Errorf("first item did not round-trip: %+v", first)
	}
	if doc.Channel.Items[1].Label != "one" || doc.Channel.Items[1].Title != "one" ||
		doc.Channel.Items[2].Label != "two" || doc.Channel.Items[2].Title != "two" {
		t.Errorf("each items did not render as expected: %+v", doc.Channel.Items[1:3])
	}
	if doc.Channel.Items[3].Label != "active" || doc.Channel.Items[3].Title != "Ada" {
		t.Errorf("if item did not render as expected: %+v", doc.Channel.Items[3])
	}
	if !strings.Contains(rendered, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("script-shaped text payload was not XML-escaped:\n%s", rendered)
	}
	if !strings.Contains(rendered, `data-ws="line1&#x9;line2&#xA;line3"`) ||
		!strings.Contains(rendered, `<marker>line1&#x9;line2&#xA;line3</marker>`) {
		t.Errorf("tab/newline XML escaping did not use numeric character references:\n%s", rendered)
	}
	for _, unwanted := range []string{"<script", "javascript:", "function", "=>"} {
		if strings.Contains(rendered, unwanted) {
			t.Errorf("rendered XML unexpectedly contains %q:\n%s", unwanted, rendered)
		}
		if strings.Contains(emitted, unwanted) {
			t.Errorf("emitted XML template unexpectedly contains %q:\n%s", unwanted, emitted)
		}
	}
}

// TestXMLModeIncludesAndExtends proves XML output mode propagates through
// include/extends composition, so included and extended nodes are XML-escaped
// too while the expression language and fixture data stay unchanged.
func TestXMLModeIncludesAndExtends(t *testing.T) {
	fsys := fstest.MapFS{
		"layout.pug": {Data: []byte("doctype xml\nfeed\n  include header\n  block content\n")},
		"header.pug": {Data: []byte("title= Title\n")},
		"page.pug":   {Data: []byte("extends layout\nblock content\n  entry(id=Key)\n    title= Value\n")},
	}
	source := fsys["page.pug"].Data
	emitted, err := jade.New(fsys, jade.WithOutputMode(jade.OutputXML)).Compile("page.pug", source)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	rendered := executeTemplate(t, "page.pug", emitted, map[string]any{
		"Title": `Feed & <Title>`,
		"Key":   `k "1"`,
		"Value": `V & < >`,
	})
	var doc struct {
		XMLName xml.Name `xml:"feed"`
		Title   string   `xml:"title"`
		Entry   struct {
			ID    string `xml:"id,attr"`
			Title string `xml:"title"`
		} `xml:"entry"`
	}
	if err := xml.Unmarshal([]byte(rendered), &doc); err != nil {
		t.Fatalf("composed XML is not well-formed: %v\n%s", err, rendered)
	}
	if doc.XMLName.Local != "feed" || doc.Title != `Feed & <Title>` ||
		doc.Entry.ID != `k "1"` || doc.Entry.Title != `V & < >` {
		t.Fatalf("composed XML values did not round-trip: %+v\n%s", doc, rendered)
	}
	if !strings.HasPrefix(rendered, `<?xml version="1.0" encoding="utf-8"?>`) {
		t.Fatalf("composed XML missing declaration:\n%s", rendered)
	}
}

// TestXMLModeTrustedRawAndComments covers the explicit escape hatch and raw XML
// passthrough in XML output mode: `!=` (safeHTML) and raw lines stay raw, and
// buffered comments are preserved as real XML comments. The result still parses
// as XML.
func TestXMLModeTrustedRawAndComments(t *testing.T) {
	source := "doctype xml\nroot\n  // note\n  item!= Trusted\n  <![CDATA[a & b < c]]>\n"
	emitted, err := jade.New(nil, jade.WithOutputMode(jade.OutputXML)).Compile("raw.pug", []byte(source))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	rendered := executeTemplate(t, "raw.pug", emitted, map[string]any{"Trusted": template.HTML("<b>trusted</b>")})
	for _, want := range []string{"<!--", "-->", "<b>trusted</b>", "<![CDATA[a & b < c]]>"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered XML is missing %q:\n%s", want, rendered)
		}
	}
	dec := xml.NewDecoder(strings.NewReader(rendered))
	for {
		_, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("trusted raw XML is not well-formed: %v\n%s", err, rendered)
		}
	}

	// A nested element supplied through extends/block inside <title> is
	// diagnosed against the file/line where the block body was written, and
	// raw markup inside <title> is rejected instead of being RCDATA-escaped.
	blockFS := fstest.MapFS{
		"layout.pug": {Data: []byte("doctype xml\nrss\n  title\n    block title\n")},
		"page.pug":   {Data: []byte("extends layout\nblock title\n  b bold\n")},
	}
	_, err = jade.New(blockFS, jade.WithOutputMode(jade.OutputXML)).Compile("page.pug", blockFS["page.pug"].Data)
	var diag *jade.Error
	if !errors.As(err, &diag) {
		t.Fatalf("nested block element inside title was not diagnosed: %v", err)
	}
	if diag.Name != "page.pug" || diag.Line != 3 || !strings.Contains(diag.Msg, "nested element <b> inside <title>") {
		t.Errorf("block diagnostic = %s:%d: %s, want page.pug:3 nested element", diag.Name, diag.Line, diag.Msg)
	}
}

// TestXMLModeDiagnostics pins the XML output mode diagnostics on the compiler
// path and checks that failed compiles return no source.
func TestXMLModeDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		xmlMode  bool
		wantLine int
		wantMsg  string
	}{
		{
			name:     "doctype xml without mode",
			source:   "doctype xml\nrss\n",
			wantLine: 1,
			wantMsg:  "doctype xml requires XML output mode",
		},
		{
			name:     "invalid XML comment",
			source:   "doctype xml\nroot\n  // bad -- comment\n",
			xmlMode:  true,
			wantLine: 3,
			wantMsg:  "XML comment content must not contain",
		},
		{
			name:     "underscore element name",
			source:   "doctype xml\n_ok\n  p hi\n",
			xmlMode:  true,
			wantLine: 2,
			wantMsg:  "not a valid XML element name",
		},
		{
			name:     "digit element name",
			source:   "doctype xml\n1a\n",
			xmlMode:  true,
			wantLine: 2,
			wantMsg:  "not a valid XML element name",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			compiler := jade.New(nil)
			if tc.xmlMode {
				compiler = jade.New(nil, jade.WithOutputMode(jade.OutputXML))
			}
			emitted, err := compiler.Compile("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatalf("expected a diagnostic, got emitted:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compile returned emitted source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("diagnostic is not a *jade.Error: %T %v", err, err)
			}
			if diag.Name != "views/page.pug" || diag.Line != tc.wantLine || diag.Col < 1 {
				t.Errorf("diagnostic location = %s:%d:%d, want views/page.pug:%d:<col>", diag.Name, diag.Line, diag.Col, tc.wantLine)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic %q does not contain %q", diag.Msg, tc.wantMsg)
			}
		})
	}
}
