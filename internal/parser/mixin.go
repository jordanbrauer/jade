package parser

import (
	"fmt"
	"strings"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// ResolveMixinArgs checks call arity and fills fixed/default/rest argument
// expressions. The parser calls it at parse time to preserve source diagnostic
// order, and lowering calls it again when expanding a parsed call.
func ResolveMixinArgs(name string, def *ast.Mixin, rawCodes []string) (codes, restArgs []string, declRest bool, err error) {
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

// IsBlockPresence reports whether cond is Pug's bare `block` presence test.
func IsBlockPresence(cond string) bool {
	return strings.TrimSpace(cond) == "block"
}

// DeclareNames returns a child scope set with names added. Copy-on-write keeps
// a loop body's declarations from leaking into its siblings; a nil set is
// created on demand.
func DeclareNames(declared map[string]bool, names ...string) map[string]bool {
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

// validateDefinition checks a mixin definition's block-presence shapes and
// rest parameter spelling before any use is expanded.
func (p *parser) validateDefinition(def *ast.Mixin) {
	declared := make(map[string]bool, len(def.AttrName))
	for _, name := range def.AttrName {
		declared[strings.TrimLeft(name, ".")] = true
	}
	p.validateBlockPresence(def.Nodes, declared)
	for i, name := range def.AttrName {
		if !strings.HasPrefix(name, "...") {
			continue
		}
		if i != len(def.AttrName)-1 {
			p.failAt(def.Origin(), def.Offset(), "rest mixin parameter %q must be the last parameter", name)
		}
		if strings.TrimLeft(name, ".") == "" {
			p.failAt(def.Origin(), def.Offset(), "rest mixin parameter needs a name after '...'")
		}
		if def.AttrCode[i] != name {
			p.failAt(def.Origin(), def.Offset(), "rest mixin parameter %q cannot have a default value", name)
		}
	}
}

// validateBlockPresence rejects an `else if block` shape inside a mixin
// definition. The presence test is folded per call site, so an else-if chain
// after it cannot be emitted; a `block` binding in scope keeps its ordinary
// meaning, so the shape is only a diagnostic when `block` is the placeholder.
func (p *parser) validateBlockPresence(ns []ast.Node, declared map[string]bool) {
	for _, n := range ns {
		switch v := n.(type) {
		case *ast.Cond:
			inner := declared
			if v.CondType == syntax.TokenFor || v.CondType == syntax.TokenEach || v.CondType == syntax.TokenForIfNotContain {
				if key, val, _, ok := v.ParseForArgs(); ok {
					inner = DeclareNames(declared, key, val)
				}
			}
			p.validateBlockPresence(v.Nodes, inner)
		case *ast.List:
			p.validateBlockPresence(v.Nodes, declared)
		case *ast.Tag:
			p.validateBlockPresence(v.Nodes, declared)
		case *ast.Case:
			for _, br := range v.Branches {
				p.validateBlockPresence(br.Nodes, declared)
			}
			p.validateBlockPresence(v.Default, declared)
		case *ast.Mixin:
			p.validateBlockPresence(v.Block, declared)
		case *ast.MixinCall:
			p.validateBlockPresence(v.Block, declared)
		case *ast.MixinBlock:
			p.validateBlockPresence(v.Nodes, declared)
		case *ast.Code:
			if v.CodeType == syntax.TokenElseIf && !declared["block"] && IsBlockPresence(string(v.Code)) {
				p.failAt(v.Origin(), v.Offset(), "`else if block` is not supported; write a separate `if block` or a plain `else`")
			}
		}
	}
}
