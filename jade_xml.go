package jade

import (
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/runtime"
	"github.com/jordanbrauer/jade/internal/syntax"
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

// validateXML performs the XML output-mode syntax validation that used to run
// inside template emission. It runs during lowering, after mixin expansion and
// named block resolution, so the resolved tree is checked once with the
// offending node's source provenance.
func (t *tree) validateXML(ns []ast.Node) {
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.Tag:
			t.validateXMLTag(v)
			t.validateXML(v.Nodes)
		case *ast.Text:
			if v.TextType == syntax.TokenComment {
				comment := string(v.Text)
				if strings.Contains(comment, "--") || strings.HasSuffix(comment, "-") {
					t.failAt(v.Origin(), v.Offset(), "XML comment content must not contain \"--\" or end with \"-\"")
				}
			}
		case *ast.List:
			t.validateXML(v.Nodes)
		case *ast.Cond:
			t.validateXML(v.Nodes)
		case *ast.Case:
			for _, br := range v.Branches {
				t.validateXML(br.Nodes)
			}
			t.validateXML(v.Default)
		case *ast.Mixin:
			t.validateXML(v.Nodes)
		case *ast.MixinBlock:
			t.validateXML(v.Nodes)
		case *ast.Block:
			if v.Resolved {
				t.validateXML(v.Nodes)
			}
		}
	}
}

func (t *tree) validateXMLTag(l *ast.Tag) {
	if len(l.Spreads) > 0 {
		t.failAt(l.Origin(), l.Spreads[0].Pos, "&attributes is not supported in XML output mode: attribute spread follows HTML attribute rules; write XML attributes explicitly")
	}
	if !validXMLElementName(l.TagName) {
		t.failAt(l.Origin(), l.Offset(), "element %q is not a valid XML element name for html/template; use a raw XML line for this name", l.TagName)
	}
	for _, name := range l.AttrName {
		if !runtime.ValidXMLName(name) {
			t.failAt(l.Origin(), l.Offset(), "attribute %q is not a valid XML attribute name", name)
		}
	}
	if strings.EqualFold(l.TagName, "title") || strings.EqualFold(l.TagName, "textarea") {
		if problem := firstXMLRCDATAProblem(l.Nodes); problem != nil {
			src := problem.Origin()
			if src == nil {
				src = l.Origin()
			}
			switch c := problem.(type) {
			case *ast.Tag:
				t.failAt(src, c.Offset(), "nested element <%s> inside <%s> is not supported in XML output mode: html/template treats <%s> as RCDATA and escapes nested tags", c.TagName, l.TagName, l.TagName)
			case *ast.Text:
				t.failAt(src, c.Offset(), "raw XML markup or comment inside <%s> is not supported in XML output mode: html/template treats <%s> as RCDATA and escapes it; use XML text or move markup outside <%s>", l.TagName, l.TagName, l.TagName)
			case *ast.Code:
				t.failAt(src, c.Offset(), "trusted raw output inside <%s> is not supported in XML output mode: html/template treats <%s> as RCDATA and escapes it; use =/#{} or move markup outside <%s>", l.TagName, l.TagName, l.TagName)
			}
		}
	}
}

// firstXMLRCDATAProblem returns the first node under ns that html/template
// cannot faithfully represent inside an RCDATA element (title/textarea): a
// nested element tag, a raw markup line/include, a buffered comment, or an
// explicit trusted-raw code node.
func firstXMLRCDATAProblem(ns []ast.Node) ast.Node {
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.Tag:
			return v
		case *ast.Text:
			if v.TextType == syntax.TokenHTMLTag || v.TextType == syntax.TokenComment {
				return v
			}
		case *ast.Code:
			if v.CodeType == syntax.TokenCodeUnescaped {
				return v
			}
		case *ast.List:
			if p := firstXMLRCDATAProblem(v.Nodes); p != nil {
				return p
			}
		case *ast.Cond:
			if p := firstXMLRCDATAProblem(v.Nodes); p != nil {
				return p
			}
		case *ast.Case:
			for _, br := range v.Branches {
				if p := firstXMLRCDATAProblem(br.Nodes); p != nil {
					return p
				}
			}
			if p := firstXMLRCDATAProblem(v.Default); p != nil {
				return p
			}
		case *ast.Mixin:
			if p := firstXMLRCDATAProblem(v.Nodes); p != nil {
				return p
			}
			if p := firstXMLRCDATAProblem(v.Block); p != nil {
				return p
			}
		case *ast.MixinBlock:
			if p := firstXMLRCDATAProblem(v.Nodes); p != nil {
				return p
			}
		case *ast.Block:
			if p := firstXMLRCDATAProblem(v.Nodes); p != nil {
				return p
			}
		}
	}
	return nil
}
