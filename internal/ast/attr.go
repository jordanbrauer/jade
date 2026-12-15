package ast

import (
	"strings"

	"github.com/jordanbrauer/jade/internal/syntax"
)

// AttrSpread is one Pug `&attributes(expr)` suffix on a tag.
type AttrSpread struct {
	Expr string
	Pos  syntax.Pos
}

// AttrSegment is one literal or dynamic piece of a bound interpolated attribute
// value. Trusted marks Pug !{...} inside the value.
type AttrSegment struct {
	Lit     string
	Expr    string
	Dynamic bool
	Trusted bool
}

// AttrValue is a bound attribute value containing interpolation: literal and
// translated-expression segments in source order.
type AttrValue struct {
	Parts []AttrSegment
}

// Tag is an HTML element node together with its attributes and children.
type Tag struct {
	Base
	Nodes       []Node
	AttrName    []string
	AttrCode    []string
	AttrUesc    []bool
	AttrFrags   [][]string
	AttrFragPos [][]syntax.Pos
	AttrBound   []*AttrValue
	Spreads     []AttrSpread
	TagName     string
	TagType     syntax.TokenType
}

// NewTag allocates a tag node.
func NewTag(src *Source, pos syntax.Pos, name string, tagType syntax.TokenType) *Tag {
	return &Tag{Base: newBase(NodeTag, src, pos), TagName: name, TagType: tagType}
}

// Append adds a child node.
func (l *Tag) Append(n Node) { l.Nodes = append(l.Nodes, n) }

// Attr records one attribute fragment at the tag's position.
func (l *Tag) Attr(a, b string, c bool) { l.AttrPos(a, b, c, l.Pos) }

// AttrPos records one attribute fragment and its source position. Repeated
// attributes keep their unmerged fragments so binding can translate each
// fragment separately.
func (l *Tag) AttrPos(a, b string, c bool, p syntax.Pos) {
	for k, v := range l.AttrName {
		if v == a {
			l.AttrCode[k] = b
			l.AttrFrags[k] = append(l.AttrFrags[k], b)
			l.AttrFragPos[k] = append(l.AttrFragPos[k], p)
			// Explicit trust wins when duplicate attributes merge.
			l.AttrUesc[k] = l.AttrUesc[k] || c
			return
		}
	}
	l.AttrName = append(l.AttrName, a)
	l.AttrCode = append(l.AttrCode, b)
	l.AttrUesc = append(l.AttrUesc, c)
	l.AttrFrags = append(l.AttrFrags, []string{b})
	l.AttrFragPos = append(l.AttrFragPos, []syntax.Pos{p})
	l.AttrBound = append(l.AttrBound, nil)
}

// AttrBoundAt returns the bound interpolated value for attribute index k, or
// nil when the attribute is not interpolated or k is out of range.
func (l *Tag) AttrBoundAt(k int) *AttrValue {
	if k >= 0 && k < len(l.AttrBound) {
		return l.AttrBound[k]
	}
	return nil
}

// SetAttrBound stores the bound interpolated value for attribute index k,
// growing the parallel slice when needed.
func (l *Tag) SetAttrBound(k int, val *AttrValue) {
	for len(l.AttrBound) <= k {
		l.AttrBound = append(l.AttrBound, nil)
	}
	l.AttrBound[k] = val
}

// CopyTag deep-copies the tag node and all its children and attributes.
func (l *Tag) CopyTag() *Tag {
	if l == nil {
		return nil
	}
	n := &Tag{
		Base:        l.Base,
		AttrCode:    append([]string(nil), l.AttrCode...),
		AttrName:    append([]string(nil), l.AttrName...),
		AttrUesc:    append([]bool(nil), l.AttrUesc...),
		Spreads:     append([]AttrSpread(nil), l.Spreads...),
		TagName:     l.TagName,
		TagType:     l.TagType,
		AttrFrags:   make([][]string, len(l.AttrFrags)),
		AttrFragPos: make([][]syntax.Pos, len(l.AttrFragPos)),
		Nodes:       CopyNodes(l.Nodes),
	}
	for i := range l.AttrFrags {
		n.AttrFrags[i] = append([]string(nil), l.AttrFrags[i]...)
	}
	for i := range l.AttrFragPos {
		n.AttrFragPos[i] = append([]syntax.Pos(nil), l.AttrFragPos[i]...)
	}
	if len(l.AttrBound) > 0 {
		n.AttrBound = make([]*AttrValue, len(l.AttrBound))
		for i, bound := range l.AttrBound {
			if bound == nil {
				continue
			}
			n.AttrBound[i] = &AttrValue{Parts: append([]AttrSegment(nil), bound.Parts...)}
		}
	}
	return n
}

// Copy deep-copies the tag node.
func (l *Tag) Copy() Node { return l.CopyTag() }

// AttrLiteral reports whether a is one quoted attribute value captured as a
// single token, and returns that value decoded. Client-side expressions are
// opaque: only the delimiter backslash escape and escaped interpolation sigils
// are decoded.
func AttrLiteral(a string) (string, bool) {
	if len(a) < 2 {
		return "", false
	}
	q := a[0]
	if (q != '"' && q != '\'' && q != '`') || a[len(a)-1] != q {
		return "", false
	}
	if q == '`' {
		inner := a[1 : len(a)-1]
		if strings.ContainsAny(inner, "`") || strings.Contains(inner, "${") {
			return "", false
		}
		return inner, true
	}
	var b strings.Builder
	b.Grow(len(a) - 2)
	for i := 1; i < len(a)-1; i++ {
		c := a[i]
		switch {
		case c == '\\' && i+1 < len(a)-1 && a[i+1] == q:
			b.WriteByte(q)
			i++
		case c == '\\' && i+2 < len(a)-1 && (a[i+1] == '#' || a[i+1] == '!') && a[i+2] == '{':
			// A backslash-escaped interpolation sigil is literal text: drop
			// only the escape backslash and keep `#{`/`!{` in the value.
			b.WriteByte(a[i+1])
			i++
		case c == q:
			// An unescaped inner delimiter means this is not a single literal
			// (for example `"a" " " "b"` after attributes are merged).
			return "", false
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), true
}

// IsQuoteQuoted reports whether a starts with a single or double quote, the
// two quote styles that are always attribute literals rather than expressions.
func IsQuoteQuoted(a string) bool {
	return len(a) >= 2 && (a[0] == '"' || a[0] == '\'')
}
