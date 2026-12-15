package runtime

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"strings"
	"unicode"
)

// EscapeXMLString escapes s as XML character data or a quoted attribute value
// using the same rules as encoding/xml: it escapes &, <, >, quotes, tabs and
// newlines and replaces characters that are invalid in XML 1.0. The result is
// valid in both XML text and double-quoted attribute values.
func EscapeXMLString(s string) string {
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
	return template.HTML(EscapeXMLString(fmt.Sprint(v)))
}

// xmlAttrValue renders one quoted XML attribute. The emitted template places
// the call in tag context and the helper returns template.HTMLAttr, so
// html/template does not apply HTML URL/CSS/JS filtering or attribute
// normalisation. Values are always XML-escaped, including template.HTML, so a
// dynamic value cannot break out of the attribute.
func xmlAttrValue(name string, v any) (template.HTMLAttr, error) {
	if !ValidXMLName(name) {
		return "", fmt.Errorf("xmlAttr: invalid XML attribute name %q", name)
	}
	s := ""
	if v != nil {
		s = fmt.Sprint(v)
	}
	return template.HTMLAttr(" " + name + `="` + EscapeXMLString(s) + `"`), nil
}

// ValidXMLName approximates the XML Name production for compiler-emitted
// attribute names. Namespaced forms such as xml:lang and xlink:href are valid;
// HTML-only spellings such as @click or :class are rejected so XML mode cannot
// silently emit an invalid name.
func ValidXMLName(name string) bool {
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
