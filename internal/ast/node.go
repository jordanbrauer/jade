// Package ast defines the pure syntax tree shared by the parser, lowering and
// binding passes, and the template emitter. It contains syntax data and source
// positions only: no emission logic, runtime helpers, filesystem access, or
// template imports.
package ast

import (
	"unicode/utf8"

	"github.com/jordanbrauer/jade/internal/syntax"
)

// Source is the Pug source a node was parsed from, used to resolve byte
// offsets into source-located diagnostics.
type Source struct {
	Name string
	Text string
}

// LineCol maps a byte offset in s to a 1-based line and column. Offsets outside
// the source are clamped instead of panicking.
func (s *Source) LineCol(p syntax.Pos) (line, col int) {
	if s == nil {
		return 0, 0
	}
	src := s.Text
	off := int(p)
	if off < 0 {
		off = 0
	}
	if off > len(src) {
		off = len(src)
	}
	line = 1
	start := 0
	for i := 0; i < off; i++ {
		if src[i] == '\n' {
			line++
			start = i + 1
		}
	}
	return line, utf8.RuneCountInString(src[start:off]) + 1
}

//go:generate stringer -type=NodeType -output=node_string.go

// NodeType identifies the type of a syntax tree node.
type NodeType int8

const (
	NodeText NodeType = iota
	NodeList
	NodeTag
	NodeCode
	NodeCond
	NodeString
	NodeDoctype
	NodeMixin
	NodeBlock
	NodeCase
	NodeMixinBlock
	NodeFilter
	NodeMixinCall
)

// Node is one syntax tree node. Implementations carry syntax data, a source
// provenance and a byte offset; they contain no emission behavior.
type Node interface {
	Type() NodeType
	Origin() *Source
	Offset() syntax.Pos
	Copy() Node
}

// Base holds the fields common to every node.
type Base struct {
	Kind   NodeType
	Source *Source
	Pos    syntax.Pos
}

// Type returns the node's kind.
func (b Base) Type() NodeType { return b.Kind }

// Origin returns the source file the node was parsed from.
func (b Base) Origin() *Source { return b.Source }

// Offset returns the node's byte offset in its source.
func (b Base) Offset() syntax.Pos { return b.Pos }

func newBase(kind NodeType, src *Source, pos syntax.Pos) Base {
	return Base{Kind: kind, Source: src, Pos: pos}
}

// CopyNodes deep-copies a node slice.
func CopyNodes(ns []Node) []Node {
	if ns == nil {
		return nil
	}
	out := make([]Node, len(ns))
	for i, n := range ns {
		if n != nil {
			out[i] = n.Copy()
		}
	}
	return out
}

// List holds a sequence of nodes.
type List struct {
	Base
	Nodes []Node
}

// NewList allocates a list node.
func NewList(src *Source, pos syntax.Pos) *List {
	return &List{Base: newBase(NodeList, src, pos)}
}

// Append adds a node to the list.
func (l *List) Append(n Node) { l.Nodes = append(l.Nodes, n) }

// CopyList deep-copies the list.
func (l *List) CopyList() *List {
	if l == nil {
		return nil
	}
	return &List{Base: l.Base, Nodes: CopyNodes(l.Nodes)}
}

// Copy deep-copies the list.
func (l *List) Copy() Node { return l.CopyList() }

// Text is plain text, a raw markup line, or a comment.
type Text struct {
	Base
	TextType syntax.TokenType
	Text     []byte
}

// NewText allocates a text node.
func NewText(src *Source, pos syntax.Pos, text []byte, textType syntax.TokenType) *Text {
	return &Text{Base: newBase(NodeText, src, pos), Text: text, TextType: textType}
}

// Copy deep-copies the text node.
func (n *Text) Copy() Node {
	return &Text{Base: n.Base, TextType: n.TextType, Text: append([]byte(nil), n.Text...)}
}

// Code is a buffered, unescaped, comment or control keyword code node.
type Code struct {
	Base
	CodeType syntax.TokenType
	Code     []byte
}

// NewCode allocates a code node.
func NewCode(src *Source, pos syntax.Pos, text string, codeType syntax.TokenType) *Code {
	return &Code{Base: newBase(NodeCode, src, pos), CodeType: codeType, Code: []byte(text)}
}

// Copy deep-copies the code node.
func (n *Code) Copy() Node {
	return &Code{Base: n.Base, CodeType: n.CodeType, Code: append([]byte(nil), n.Code...)}
}

// Cond is a conditional or iteration node.
type Cond struct {
	Base
	Nodes    []Node
	Cond     string
	CondType syntax.TokenType
	ForExpr  string
	ForVal   string
	ForKey   string
}

// NewCond allocates a conditional node.
func NewCond(src *Source, pos syntax.Pos, cond string, condType syntax.TokenType) *Cond {
	return &Cond{Base: newBase(NodeCond, src, pos), Cond: cond, CondType: condType}
}

// Append adds a child node.
func (l *Cond) Append(n Node) { l.Nodes = append(l.Nodes, n) }

// CopyCond deep-copies the conditional node.
func (l *Cond) CopyCond() *Cond {
	if l == nil {
		return nil
	}
	return &Cond{
		Base:     l.Base,
		Nodes:    CopyNodes(l.Nodes),
		Cond:     l.Cond,
		CondType: l.CondType,
		ForExpr:  l.ForExpr,
		ForVal:   l.ForVal,
		ForKey:   l.ForKey,
	}
}

// Copy deep-copies the conditional node.
func (l *Cond) Copy() Node { return l.CopyCond() }

// Case is a Pug case block: a case expression, when branches and an optional
// default branch.
type Case struct {
	Base
	Cond       string
	Branches   []*CaseBranch
	Default    []Node
	HasDefault bool
	VarName    string
}

// CaseBranch is one when branch.
type CaseBranch struct {
	Pos   syntax.Pos
	Cond  string
	Nodes []Node
}

// NewCase allocates a case node.
func NewCase(src *Source, pos syntax.Pos, cond string) *Case {
	return &Case{Base: newBase(NodeCase, src, pos), Cond: cond}
}

// AppendWhen appends a when branch.
func (l *Case) AppendWhen(br *CaseBranch) { l.Branches = append(l.Branches, br) }

// AppendDefault appends default body nodes.
func (l *Case) AppendDefault(ns []Node) {
	l.HasDefault = true
	l.Default = append(l.Default, ns...)
}

// CopyCase deep-copies the case node.
func (l *Case) CopyCase() *Case {
	if l == nil {
		return nil
	}
	n := &Case{
		Base:       l.Base,
		Cond:       l.Cond,
		HasDefault: l.HasDefault,
		VarName:    l.VarName,
		Default:    CopyNodes(l.Default),
	}
	for _, br := range l.Branches {
		n.AppendWhen(&CaseBranch{Pos: br.Pos, Cond: br.Cond, Nodes: CopyNodes(br.Nodes)})
	}
	return n
}

// Copy deep-copies the case node.
func (l *Case) Copy() Node { return l.CopyCase() }

// Block is a named template-inheritance block statement. Its body lives in the
// parser/loader block table until lowering resolves it.
type Block struct {
	Base
	BlockType syntax.TokenType
	Name      string
	Nodes     []Node
	Resolved  bool
}

// NewBlock allocates a block node.
func NewBlock(src *Source, pos syntax.Pos, name string, blockType syntax.TokenType) *Block {
	return &Block{Base: newBase(NodeBlock, src, pos), Name: name, BlockType: blockType}
}

// Copy deep-copies the block node.
func (n *Block) Copy() Node {
	return &Block{Base: n.Base, BlockType: n.BlockType, Name: n.Name, Nodes: CopyNodes(n.Nodes), Resolved: n.Resolved}
}

// Doctype is a doctype declaration. Text is the raw doctype argument; output
// mode decides how it is emitted.
type Doctype struct {
	Base
	Text string
}

// NewDoctype allocates a doctype node.
func NewDoctype(src *Source, pos syntax.Pos, text string) *Doctype {
	return &Doctype{Base: newBase(NodeDoctype, src, pos), Text: text}
}

// Copy deep-copies the doctype node.
func (n *Doctype) Copy() Node { return &Doctype{Base: n.Base, Text: n.Text} }

// Filter is one compile-time filter result. HTML is the trusted rendered text.
type Filter struct {
	Base
	Name string
	HTML string
}

// NewFilter allocates a filter node.
func NewFilter(src *Source, pos syntax.Pos, name, html string) *Filter {
	return &Filter{Base: newBase(NodeFilter, src, pos), Name: name, HTML: html}
}

// Copy deep-copies the filter node.
func (n *Filter) Copy() Node { return &Filter{Base: n.Base, Name: n.Name, HTML: n.HTML} }

// MixinBlock is Pug's bare `block` inside a mixin definition. Lowering links it
// to the caller block content for each use.
type MixinBlock struct {
	Base
	Nodes    []Node
	Resolved bool
}

// NewMixinBlock allocates a mixin block placeholder node.
func NewMixinBlock(src *Source, pos syntax.Pos) *MixinBlock {
	return &MixinBlock{Base: newBase(NodeMixinBlock, src, pos)}
}

// Copy deep-copies an unresolved placeholder; each use relinks its own block
// content so one use cannot leak content into another.
func (n *MixinBlock) Copy() Node {
	return &MixinBlock{Base: n.Base}
}
