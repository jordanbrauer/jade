package jade

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"strings"
	"unicode"
)

// OutputMode selects how the compiler emits values and doctypes. It is
// orthogonal to the single Go expression language: parsing, scope binding and
// expression translation are identical in both modes.
type OutputMode int

const (
	// OutputHTML is the default html/template escaping mode.
	OutputHTML OutputMode = iota
	// OutputXML emits XML-escaped text and attributes for XML documents. The
	// emitted source is still html/template, with XML values marked trusted so
	// html/template's HTML contextual escaper does not re-escape or HTML-filter
	// them.
	OutputXML
)

// WithOutputMode configures the compiler output mode. OutputHTML is the
// default. OutputXML makes `doctype xml` emit the XML declaration and escapes
// text and attribute values with XML rules (see docs/compiler-api.md). The
// expression language does not change.
func WithOutputMode(mode OutputMode) Option {
	return func(c *Compiler) {
		c.mode = mode
	}
}

// isXML reports whether this tree is compiled in XML output mode.
func (t *tree) isXML() bool {
	return t != nil && t.mode == OutputXML
}

// xmlEscapeString escapes s as XML character data or a quoted attribute value
// using the same rules as encoding/xml: it escapes &, <, >, quotes, tabs and
// newlines and replaces characters that are invalid in XML 1.0. The result is
// valid in both XML text and double-quoted attribute values.
func xmlEscapeString(s string) string {
	var b strings.Builder
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		// strings.Builder writes never fail; keep the fallback defensive.
		return ""
	}
	return b.String()
}

// xmlTextValue renders v as XML text for XML output mode. A template.HTML value
// is the explicit trusted-output marker (safeHTML, !{expr}, != expr), so it is
// passed through as trusted raw XML like html/template does in HTML mode. Every
// other value is formatted and XML-escaped.
func xmlTextValue(v any) template.HTML {
	if h, ok := v.(template.HTML); ok {
		return h
	}
	if v == nil {
		return ""
	}
	return template.HTML(xmlEscapeString(fmt.Sprint(v)))
}

// xmlAttrValue renders one quoted XML attribute. The emitted template places
// the call in tag context and the helper returns template.HTMLAttr, so
// html/template does not apply HTML URL/CSS/JS filtering or attribute
// normalisation. Values are always XML-escaped, including template.HTML, so a
// dynamic value cannot break out of the attribute.
func xmlAttrValue(name string, v any) (template.HTMLAttr, error) {
	if !validXMLName(name) {
		return "", fmt.Errorf("xmlAttr: invalid XML attribute name %q", name)
	}
	s := ""
	if v != nil {
		s = fmt.Sprint(v)
	}
	return template.HTMLAttr(" " + name + `="` + xmlEscapeString(s) + `"`), nil
}

// validXMLName approximates the XML Name production for compiler-emitted
// attribute names. Namespaced forms such as xml:lang and xlink:href are valid;
// HTML-only spellings such as @click or :class are rejected so XML mode cannot
// silently emit an invalid name.
func validXMLName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
			continue
		}
		if r == '_' || r == ':' || r == '-' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}

// validXMLElementName restricts element names to what html/template's tag
// tokenizer treats as a real tag: an ASCII letter followed by ASCII name
// characters. html/template escapes other spellings (_ok, 1a, non-ASCII) into
// text, so XML mode diagnoses them instead of emitting silently wrong XML;
// authors can write a raw XML line for those names.
func validXMLElementName(name string) bool {
	if name == "" {
		return false
	}
	if c := name[0]; !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '_', c == '-', c == ':', c == '.':
		default:
			return false
		}
	}
	return true
}

// firstXMLRCDATAProblem returns the first node under ns that html/template
// cannot faithfully represent inside an RCDATA element (title/textarea): a
// nested element tag, a raw markup line/include, a buffered comment, or an
// explicit trusted-raw code node. blockNode bodies are inspected through their
// tree's shared block map so extends/append/prepend content is covered too.
func firstXMLRCDATAProblem(ns []node) node {
	return firstXMLRCDATAProblemSeen(ns, map[string]bool{})
}

func firstXMLRCDATAProblemSeen(ns []node, seen map[string]bool) node {
	for _, n := range ns {
		switch v := n.(type) {
		case *tagNode:
			return v
		case *textNode:
			if v.textType == itemHTMLTag || v.textType == itemComment {
				return v
			}
		case *codeNode:
			if v.codeType == itemCodeUnescaped {
				return v
			}
		case *listNode:
			if p := firstXMLRCDATAProblemSeen(v.Nodes, seen); p != nil {
				return p
			}
		case *condNode:
			if p := firstXMLRCDATAProblemSeen(v.Nodes, seen); p != nil {
				return p
			}
		case *caseNode:
			for _, br := range v.Branches {
				if p := firstXMLRCDATAProblemSeen(br.Nodes, seen); p != nil {
					return p
				}
			}
			if p := firstXMLRCDATAProblemSeen(v.Default, seen); p != nil {
				return p
			}
		case *mixinNode:
			if p := firstXMLRCDATAProblemSeen(v.Nodes, seen); p != nil {
				return p
			}
			if p := firstXMLRCDATAProblemSeen(v.block, seen); p != nil {
				return p
			}
		case *mixinBlockNode:
			if p := firstXMLRCDATAProblemSeen(v.Nodes, seen); p != nil {
				return p
			}
		case *blockNode:
			if v.tr == nil {
				continue
			}
			for _, key := range []string{v.Name + "_prepend", v.Name, v.Name + "_append"} {
				id := v.tr.Name + "\x00" + key
				if seen[id] {
					continue
				}
				blk := v.tr.block[key]
				if blk == nil {
					continue
				}
				seen[id] = true
				if p := firstXMLRCDATAProblemSeen(blk.Nodes, seen); p != nil {
					return p
				}
			}
		}
	}
	return nil
}

// nodeSource returns the tree and position that own a diagnostic-bearing node,
// so a problem found through an extends block is reported against the file and
// line where the offending node was written.
func nodeSource(n node) (*tree, pos) {
	switch v := n.(type) {
	case *tagNode:
		return v.tr, v.pos
	case *textNode:
		return v.tr, v.pos
	case *codeNode:
		return v.tr, v.pos
	}
	return nil, 0
}
