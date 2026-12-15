package jade

import (
	"fmt"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// The lowering pass runs after parsing and before lexical binding/emission. It
// owns the syntax transformations that used to happen while parsing or while
// emitting:
//
//   - mixin call expansion, argument/default/rest resolution and block linking;
//   - bare mixin block placeholder and `if block` / `unless block` presence
//     resolution;
//   - named template-inheritance block composition (in finalize, after
//     binding, preserving emission-time diagnostic precedence);
//   - boolean attribute normalization and XML validation (in finalize, after
//     binding, matching the pre-split order).
//
// The emitter then only renders resolved syntax; it never rewrites it.

type lowerer struct {
	tree *tree
}

func (t *tree) lower() {
	if t.lowered {
		return
	}
	t.lowered = true
	l := &lowerer{tree: t}

	t.Root.Nodes = l.expandNodes(t.Root.Nodes)
	// Lower every parsed block body in parse order (including bodies later
	// overwritten by a same-named declaration) so block-contained mixin calls
	// expand regardless of whether the block is rendered.
	if t.blockOrder != nil {
		for _, blk := range *t.blockOrder {
			if blk != nil {
				blk.Nodes = l.expandNodes(blk.Nodes)
			}
		}
	}
}

// finalize runs after lexical binding and before emission. Boolean attribute
// normalization sees bound merged attributes (matching the old emission order),
// and XML validation keeps binding diagnostics as the higher-precedence error.
func (t *tree) finalize() {
	l := &lowerer{tree: t}
	t.Root.Nodes = l.resolveNamedBlocks(t.Root.Nodes, map[string]bool{})
	l.normalizeAttrs(t.Root.Nodes)
	if t.mode == OutputXML {
		t.validateXML(t.Root.Nodes)
	}
}

// expandNodes expands mixin calls and descends into all child node lists. A
// MixinCall carries the declaration captured while parsing, so expansion does
// not depend on a mutable declaration scope at lowering time.
func (l *lowerer) expandNodes(ns []ast.Node) []ast.Node {
	out := make([]ast.Node, 0, len(ns))
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.MixinCall:
			out = append(out, l.expandCall(v))
		case *ast.List:
			v.Nodes = l.expandNodes(v.Nodes)
			out = append(out, v)
		case *ast.Tag:
			v.Nodes = l.expandNodes(v.Nodes)
			out = append(out, v)
		case *ast.Cond:
			v.Nodes = l.expandNodes(v.Nodes)
			out = append(out, v)
		case *ast.Case:
			for _, br := range v.Branches {
				br.Nodes = l.expandNodes(br.Nodes)
			}
			v.Default = l.expandNodes(v.Default)
			out = append(out, v)
		case *ast.Mixin:
			v.Block = l.expandNodes(v.Block)
			v.Nodes = l.expandNodes(v.Nodes)
			out = append(out, v)
		default:
			out = append(out, n)
		}
	}
	return out
}

// expandCall turns one parsed mixin call into an expanded use node, resolving
// arity, default arguments, rest arguments, body copies and block placeholders.
func (l *lowerer) expandCall(c *ast.MixinCall) *ast.Mixin {
	def := c.Def
	if def == nil {
		l.tree.failAt(c.Origin(), c.Offset(), "mixin %q must be declared before use", c.Name)
	}
	// Caller block content was parsed at the call site, so lower nested calls
	// in it first.
	c.Block = l.expandNodes(c.Block)

	rawCodes := append([]string(nil), c.AttrCode...)
	codes, restArgs, declRest, err := resolveMixinArgs(c.Name, def, rawCodes)
	if err != nil {
		l.tree.failAt(c.Origin(), c.Offset(), "%s", err)
	}

	expanded := def.CopyMixin()
	expanded.Base = c.Base
	expanded.Name = c.Name
	expanded.AttrName = append([]string(nil), def.AttrName...)
	expanded.AttrCode = codes
	expanded.RestArgs = append([]string(nil), restArgs...)
	if declRest {
		expanded.AttrCode = append(expanded.AttrCode, "")
	}
	expanded.Block = c.Block

	// The definition body can contain earlier mixin calls; expand them before
	// linking this use's block placeholders.
	expanded.Nodes = l.expandNodes(expanded.Nodes)
	l.resolveBlocks(expanded)
	return expanded
}

// resolveMixinArgs checks call arity and fills fixed/default/rest argument
// expressions. It runs during parsing to preserve parse-time diagnostic order
// and again (without surprising errors) while expanding the call in lowering.
func resolveMixinArgs(name string, def *ast.Mixin, rawCodes []string) (codes, restArgs []string, declRest bool, err error) {
	use := len(rawCodes)
	fixedCount := len(def.AttrName)
	declRest = fixedCount > 0 && strings.HasPrefix(def.AttrName[fixedCount-1], "...")
	if declRest {
		fixedCount--
	}

	minArgs := 0
	for i := 0; i < fixedCount; i++ {
		if def.AttrName[i] == def.AttrCode[i] {
			minArgs = i + 1
		}
	}
	if use < minArgs {
		return nil, nil, false, fmt.Errorf("mixin %q needs at least %d argument(s), got %d", name, minArgs, use)
	}
	if !declRest && use > fixedCount {
		return nil, nil, false, fmt.Errorf("mixin %q accepts at most %d argument(s), got %d", name, fixedCount, use)
	}

	codes = make([]string, fixedCount)
	for i := 0; i < fixedCount; i++ {
		if i < use {
			codes[i] = rawCodes[i]
			continue
		}
		if def.AttrName[i] != def.AttrCode[i] {
			codes[i] = def.AttrCode[i]
		} else {
			codes[i] = `""`
		}
	}
	if declRest && use > fixedCount {
		restArgs = append(restArgs, rawCodes[fixedCount:]...)
	}
	return codes, restArgs, declRest, nil
}

// resolveNamedBlocks replaces every named block node with the final prepend,
// base and append content from the parser/loader block table. Nested block
// references are resolved recursively.
func (l *lowerer) resolveNamedBlocks(ns []ast.Node, stack map[string]bool) []ast.Node {
	out := make([]ast.Node, 0, len(ns))
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.Block:
			if stack[v.Name] {
				l.tree.failAt(v.Origin(), v.Offset(), "block %q has a cyclic definition", v.Name)
			}
			stack[v.Name] = true
			var resolved []ast.Node
			if pre, ok := l.tree.block[v.Name+"_prepend"]; ok && pre != nil {
				resolved = append(resolved, l.resolveNamedBlocks(pre.Nodes, stack)...)
			}
			blk := l.tree.block[v.Name]
			if blk == nil {
				l.tree.failAt(v.Origin(), v.Offset(), "block %q has no definition", v.Name)
			}
			resolved = append(resolved, l.resolveNamedBlocks(blk.Nodes, stack)...)
			if app, ok := l.tree.block[v.Name+"_append"]; ok && app != nil {
				resolved = append(resolved, l.resolveNamedBlocks(app.Nodes, stack)...)
			}
			delete(stack, v.Name)
			v.Nodes = resolved
			v.Resolved = true
			out = append(out, v)
		case *ast.List:
			v.Nodes = l.resolveNamedBlocks(v.Nodes, stack)
			out = append(out, v)
		case *ast.Tag:
			v.Nodes = l.resolveNamedBlocks(v.Nodes, stack)
			out = append(out, v)
		case *ast.Cond:
			v.Nodes = l.resolveNamedBlocks(v.Nodes, stack)
			out = append(out, v)
		case *ast.Case:
			for _, br := range v.Branches {
				br.Nodes = l.resolveNamedBlocks(br.Nodes, stack)
			}
			v.Default = l.resolveNamedBlocks(v.Default, stack)
			out = append(out, v)
		case *ast.Mixin:
			v.Block = l.resolveNamedBlocks(v.Block, stack)
			v.Nodes = l.resolveNamedBlocks(v.Nodes, stack)
			out = append(out, v)
		case *ast.MixinBlock:
			v.Nodes = l.resolveNamedBlocks(v.Nodes, stack)
			out = append(out, v)
		default:
			out = append(out, n)
		}
	}
	return out
}

// normalizeAttrs performs the boolean attribute normalization that used to be
// done inside tag emission: a literal true value becomes the attribute name as
// a static value and a literal false value removes the attribute.
func (l *lowerer) normalizeAttrs(ns []ast.Node) {
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.Tag:
			normalizeTagAttrs(v)
			l.normalizeAttrs(v.Nodes)
		case *ast.List:
			l.normalizeAttrs(v.Nodes)
		case *ast.Cond:
			l.normalizeAttrs(v.Nodes)
		case *ast.Case:
			for _, br := range v.Branches {
				l.normalizeAttrs(br.Nodes)
			}
			l.normalizeAttrs(v.Default)
		case *ast.Mixin:
			l.normalizeAttrs(v.Block)
			l.normalizeAttrs(v.Nodes)
		case *ast.MixinBlock:
			l.normalizeAttrs(v.Nodes)
		case *ast.Block:
			if v.Resolved {
				l.normalizeAttrs(v.Nodes)
			}
		}
	}
}

func normalizeTagAttrs(l *ast.Tag) {
	for k, v := range l.AttrCode {
		if v == "true" {
			l.AttrCode[k] = `"` + l.AttrName[k] + `"`
		} else if v == "false" {
			l.AttrName = append(l.AttrName[:k], l.AttrName[k+1:]...)
			l.AttrCode = append(l.AttrCode[:k], l.AttrCode[k+1:]...)
			l.AttrUesc = append(l.AttrUesc[:k], l.AttrUesc[k+1:]...)
			l.AttrFrags = append(l.AttrFrags[:k], l.AttrFrags[k+1:]...)
			l.AttrFragPos = append(l.AttrFragPos[:k], l.AttrFragPos[k+1:]...)
			l.AttrBound = append(l.AttrBound[:k], l.AttrBound[k+1:]...)
		}
	}
}

// validateDefinition checks a mixin definition's block-presence shapes and
// rest parameter spelling before any use is expanded.
func (l *lowerer) validateDefinition(def *ast.Mixin) {
	declared := make(map[string]bool, len(def.AttrName))
	for _, name := range def.AttrName {
		declared[strings.TrimLeft(name, ".")] = true
	}
	l.validateBlockPresence(def.Nodes, declared)
	for i, name := range def.AttrName {
		if !strings.HasPrefix(name, "...") {
			continue
		}
		if i != len(def.AttrName)-1 {
			l.tree.failAt(def.Origin(), def.Offset(), "rest mixin parameter %q must be the last parameter", name)
		}
		if strings.TrimLeft(name, ".") == "" {
			l.tree.failAt(def.Origin(), def.Offset(), "rest mixin parameter needs a name after '...'")
		}
		if def.AttrCode[i] != name {
			l.tree.failAt(def.Origin(), def.Offset(), "rest mixin parameter %q cannot have a default value", name)
		}
	}
}

// validateBlockPresence rejects an `else if block` shape inside a mixin
// definition. The presence test is folded per call site, so an else-if chain
// after it cannot be emitted; a `block` binding in scope keeps its ordinary
// meaning, so the shape is only a diagnostic when `block` is the placeholder.
func (l *lowerer) validateBlockPresence(ns []ast.Node, declared map[string]bool) {
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.Cond:
			inner := declared
			if v.CondType == syntax.TokenFor || v.CondType == syntax.TokenEach || v.CondType == syntax.TokenForIfNotContain {
				if key, val, _, ok := v.ParseForArgs(); ok {
					inner = declareNames(declared, key, val)
				}
			}
			l.validateBlockPresence(v.Nodes, inner)
		case *ast.List:
			l.validateBlockPresence(v.Nodes, declared)
		case *ast.Tag:
			l.validateBlockPresence(v.Nodes, declared)
		case *ast.Case:
			for _, br := range v.Branches {
				l.validateBlockPresence(br.Nodes, declared)
			}
			l.validateBlockPresence(v.Default, declared)
		case *ast.Mixin:
			l.validateBlockPresence(v.Block, declared)
		case *ast.MixinCall:
			l.validateBlockPresence(v.Block, declared)
		case *ast.MixinBlock:
			l.validateBlockPresence(v.Nodes, declared)
		case *ast.Code:
			if v.CodeType == syntax.TokenElseIf && !declared["block"] && isBlockPresence(string(v.Code)) {
				l.tree.failAt(v.Origin(), v.Offset(), "`else if block` is not supported; write a separate `if block` or a plain `else`")
			}
		}
	}
}

// resolveBlocks links the bare `block` placeholders of one mixin use to the
// caller's indented content and folds its `if block` / `unless block` tests.
func (l *lowerer) resolveBlocks(m *ast.Mixin) {
	m.Nodes = l.resolveBlockNodes(m.Nodes, m, paramNames(m.AttrName))
}

// paramNames returns the Pug names a mixin's parameter list declares. They are
// ordinary bindings inside the body, so a `block` parameter is not the
// placeholder.
func paramNames(names []string) map[string]bool {
	if len(names) == 0 {
		return nil
	}
	out := make(map[string]bool, len(names))
	for _, name := range names {
		if base := strings.TrimLeft(name, "."); base != "" {
			out[base] = true
		}
	}
	return out
}

func (l *lowerer) resolveBlockNodes(ns []ast.Node, owner *ast.Mixin, declared map[string]bool) []ast.Node {
	out := make([]ast.Node, 0, len(ns))
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.MixinBlock:
			v.Nodes = owner.Block
			v.Resolved = true
			out = append(out, v)
		case *ast.Cond:
			inner := declared
			if v.CondType == syntax.TokenFor || v.CondType == syntax.TokenEach || v.CondType == syntax.TokenForIfNotContain {
				if key, val, _, ok := v.ParseForArgs(); ok {
					inner = declareNames(declared, key, val)
				}
			} else if isBlockPresence(v.Cond) && (v.CondType == syntax.TokenIf || v.CondType == syntax.TokenUnless) && !declared["block"] {
				out = append(out, l.resolveBlockPresence(v, owner, declared)...)
				continue
			}
			v.Nodes = l.resolveBlockNodes(v.Nodes, owner, inner)
			out = append(out, v)
		case *ast.List:
			v.Nodes = l.resolveBlockNodes(v.Nodes, owner, declared)
			out = append(out, v)
		case *ast.Tag:
			v.Nodes = l.resolveBlockNodes(v.Nodes, owner, declared)
			out = append(out, v)
		case *ast.Case:
			for _, br := range v.Branches {
				br.Nodes = l.resolveBlockNodes(br.Nodes, owner, declared)
			}
			v.Default = l.resolveBlockNodes(v.Default, owner, declared)
			out = append(out, v)
		case *ast.Mixin:
			v.Block = l.resolveBlockNodes(v.Block, owner, declared)
			body := declared
			for _, name := range v.AttrName {
				body = declareNames(body, strings.TrimLeft(name, "."))
			}
			v.Nodes = l.resolveBlockNodes(v.Nodes, v, body)
			out = append(out, v)
		default:
			out = append(out, n)
		}
	}
	return out
}

// declareNames returns a child scope set with names added. Copy-on-write keeps a
// loop body's declarations from leaking into its siblings; a nil set is created
// on demand.
func declareNames(declared map[string]bool, names ...string) map[string]bool {
	out := declared
	copied := false
	for _, name := range names {
		if name == "" || name == "_" || out[name] {
			continue
		}
		if !copied {
			next := make(map[string]bool, len(declared)+1)
			for k, v := range declared {
				next[k] = v
			}
			out = next
			copied = true
		}
		out[name] = true
	}
	return out
}

// resolveBlockPresence folds `if block` / `unless block`: presence is known per
// call site, so only the selected branch is emitted.
func (l *lowerer) resolveBlockPresence(c *ast.Cond, owner *ast.Mixin, declared map[string]bool) []ast.Node {
	present := len(owner.Block) > 0
	if c.CondType == syntax.TokenUnless {
		present = !present
	}
	body, other, otherIsElseIf := splitBlockPresence(c.Nodes)
	if present {
		return l.resolveBlockNodes(body, owner, declared)
	}
	if otherIsElseIf {
		l.tree.failAt(c.Origin(), c.Offset(), "`else if` after a block presence test is not supported; nest the condition instead")
	}
	return l.resolveBlockNodes(other, owner, declared)
}

// splitBlockPresence splits a folded `if block` body at its first `else` or
// `else if` marker.
func splitBlockPresence(ns []ast.Node) (body, other []ast.Node, otherIsElseIf bool) {
	for i, n := range ns {
		c, ok := n.(*ast.Code)
		if !ok {
			continue
		}
		switch c.CodeType {
		case syntax.TokenElse:
			return ns[:i], ns[i+1:], false
		case syntax.TokenElseIf:
			return ns[:i], ns[i:], true
		}
	}
	return ns, nil, false
}

// isBlockPresence reports whether cond is Pug's bare `block` presence test.
func isBlockPresence(cond string) bool {
	return strings.TrimSpace(cond) == "block"
}
