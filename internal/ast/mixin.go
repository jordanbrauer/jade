package ast

import (
	"regexp"
	"strings"

	"github.com/jordanbrauer/jade/internal/syntax"
)

// Mixin is an expanded mixin use (or the stored definition before expansion).
// Lowering copies a definition into a use, records the caller block content and
// links bare block placeholders.
type Mixin struct {
	Base
	Nodes    []Node
	AttrName []string
	AttrCode []string
	RestArgs []string
	Name     string
	Block    []Node
	TagType  syntax.TokenType
}

// NewMixin allocates a mixin node.
func NewMixin(src *Source, pos syntax.Pos) *Mixin {
	return &Mixin{Base: newBase(NodeMixin, src, pos)}
}

// Append adds a body node.
func (l *Mixin) Append(n Node) { l.Nodes = append(l.Nodes, n) }

// AppendToBlock adds caller block content.
func (l *Mixin) AppendToBlock(n Node) { l.Block = append(l.Block, n) }

// Attr records one mixin parameter or argument.
func (l *Mixin) Attr(a, b string, c bool) {
	l.AttrName = append(l.AttrName, a)
	l.AttrCode = append(l.AttrCode, b)
}

// AttrPos records one mixin parameter or argument, ignoring position because
// mixin arguments are not tag attribute-value interpolation.
func (l *Mixin) AttrPos(a, b string, c bool, _ syntax.Pos) { l.Attr(a, b, c) }

// CopyMixin deep-copies the mixin node. Placeholder copies start unresolved so
// each use relinks its own caller block.
func (l *Mixin) CopyMixin() *Mixin {
	if l == nil {
		return nil
	}
	return &Mixin{
		Base:     l.Base,
		Nodes:    CopyNodes(l.Nodes),
		AttrName: append([]string(nil), l.AttrName...),
		AttrCode: append([]string(nil), l.AttrCode...),
		RestArgs: append([]string(nil), l.RestArgs...),
		Name:     l.Name,
		Block:    CopyNodes(l.Block),
		TagType:  l.TagType,
	}
}

// Copy deep-copies the mixin node.
func (l *Mixin) Copy() Node { return l.CopyMixin() }

// MixinCall is an unexpanded mixin call produced by the parser. Def is the
// declaration captured at the call site so lowering can expand the call with
// declaration-before-use semantics preserved.
type MixinCall struct {
	Base
	Def      *Mixin
	Name     string
	AttrName []string
	AttrCode []string
	Block    []Node
}

// NewMixinCall allocates a mixin call node.
func NewMixinCall(src *Source, pos syntax.Pos, name string, def *Mixin) *MixinCall {
	return &MixinCall{Base: newBase(NodeMixinCall, src, pos), Name: name, Def: def}
}

// Attr records one call argument.
func (l *MixinCall) Attr(a, b string, c bool) {
	l.AttrName = append(l.AttrName, a)
	l.AttrCode = append(l.AttrCode, b)
}

// AttrPos records one call argument.
func (l *MixinCall) AttrPos(a, b string, c bool, _ syntax.Pos) { l.Attr(a, b, c) }

// AppendToBlock adds caller block content.
func (l *MixinCall) AppendToBlock(n Node) { l.Block = append(l.Block, n) }

// Copy deep-copies the call node.
func (l *MixinCall) Copy() Node {
	return &MixinCall{
		Base:     l.Base,
		Def:      l.Def,
		Name:     l.Name,
		AttrName: append([]string(nil), l.AttrName...),
		AttrCode: append([]string(nil), l.AttrCode...),
		Block:    CopyNodes(l.Block),
	}
}

var (
	forKVRe = regexp.MustCompile(`^(\w+)\s*,\s*(\w+)$`)
	forVRe  = regexp.MustCompile(`^\w+$`)
)

// ParseForArgs splits an each/for condition of the form `val in expr` or
// `key, val in expr`.
func (l *Cond) ParseForArgs() (k, v, name string, ok bool) {
	sp := strings.SplitN(l.Cond, " in ", 2)
	if len(sp) != 2 {
		return
	}
	name = strings.Trim(sp[1], " ")
	kv := forKVRe.FindAllStringSubmatch(strings.Trim(sp[0], " "), -1)
	if len(kv) == 1 && len(kv[0]) == 3 {
		k = kv[0][2]
		v = kv[0][1]
		ok = true
		return
	}
	kv2 := forVRe.FindAllString(strings.Trim(sp[0], " "), -1)
	if len(kv2) == 1 {
		k = "_"
		v = kv2[0]
		ok = true
		return
	}
	return
}
