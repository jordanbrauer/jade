package bind

import (
	"strings"
	"testing"

	"github.com/jordanbrauer/jade/internal/ast"
	"github.com/jordanbrauer/jade/internal/syntax"
)

// TestBindAfterReparse is adapted from the root white-box binder test: binding
// must have no sticky package state, so binding a second parsed tree binds its
// each/range nodes instead of leaving them unbound.
func TestBindAfterReparse(t *testing.T) {
	first := ast.NewList(&ast.Source{Name: "reparse.pug"}, 0)
	firstLoop := ast.NewCond(first.Origin(), 0, "val in Items", syntax.TokenEach)
	firstLoop.Append(ast.NewCode(first.Origin(), 0, "val", syntax.TokenCodeBuffered))
	first.Append(firstLoop)
	if err := Bind(first, nil); err != nil {
		t.Fatalf("first Bind: %v", err)
	}
	if firstLoop.ForExpr != ".Items" || firstLoop.ForVal != "$val" {
		t.Fatalf("first loop = {%q, %q}, want {.Items, $val}", firstLoop.ForExpr, firstLoop.ForVal)
	}

	second := ast.NewList(&ast.Source{Name: "reparse.pug"}, 0)
	secondLoop := ast.NewCond(second.Origin(), 0, "item in Items", syntax.TokenEach)
	secondLoop.Append(ast.NewCode(second.Origin(), 0, "item", syntax.TokenCodeBuffered))
	second.Append(secondLoop)
	if err := Bind(second, nil); err != nil {
		t.Fatalf("second Bind: %v", err)
	}
	if secondLoop.ForExpr != ".Items" || secondLoop.ForVal != "$item" {
		t.Fatalf("second loop = {%q, %q}, want {.Items, $item}", secondLoop.ForExpr, secondLoop.ForVal)
	}
	if got := string(secondLoop.Nodes[0].(*ast.Code).Code); got != "$item" {
		t.Fatalf("second loop body = %q, want $item", got)
	}
}

// TestScopeChainAllocation covers innermost-first lookup and collision-free
// template variable allocation across nested and sibling scopes.
func TestScopeChainAllocation(t *testing.T) {
	b := &binder{}
	root := newScope(nil)
	if _, ok := root.Resolve("val"); ok {
		t.Fatal("empty root resolved val")
	}
	if got := b.bindName(root, "val"); got != "$val" {
		t.Fatalf("root bindName(val) = %q, want $val", got)
	}

	inner := newScope(root)
	if got := b.bindName(inner, "val"); got != "$val1" {
		t.Fatalf("inner bindName(val) = %q, want $val1", got)
	}
	if got, ok := inner.Resolve("val"); !ok || got != "$val1" {
		t.Fatalf("inner Resolve(val) = %q, %v; want $val1, true", got, ok)
	}
	if got, ok := root.Resolve("val"); !ok || got != "$val" {
		t.Fatalf("root Resolve(val) = %q, %v; want $val, true", got, ok)
	}
	if got, ok := inner.Resolve("missing"); ok || got != "" {
		t.Fatalf("inner Resolve(missing) = %q, %v; want empty, false", got, ok)
	}

	// Siblings inherit root allocation but do not share each other's scope, so a
	// sibling may reuse the same allocated template variable.
	sibling := newScope(root)
	if got := b.bindName(sibling, "val"); got != "$val1" {
		t.Fatalf("sibling bindName(val) = %q, want $val1", got)
	}
}

// TestBindEachForAndConditions covers each/for loop binding, nested loop
// shadowing, each-else control nodes and ordinary conditional translation.
func TestBindEachForAndConditions(t *testing.T) {
	src := &ast.Source{Name: "each.pug"}
	list := ast.NewList(src, 0)

	outer := ast.NewCond(src, 0, "val, key in Items", syntax.TokenEach)
	inner := ast.NewCond(src, 0, "val in val", syntax.TokenFor)
	inner.Append(ast.NewCode(src, 0, "key + val", syntax.TokenCodeBuffered))
	outer.Append(inner)
	list.Append(outer)

	cond := ast.NewCond(src, 0, "Enabled && !Hidden", syntax.TokenIf)
	cond.Append(ast.NewCode(src, 0, "Title", syntax.TokenCodeBuffered))
	list.Append(cond)

	// Control keyword code nodes are not expressions and keep their token text.
	elseNode := ast.NewCode(src, 0, "else", syntax.TokenForElse)
	list.Append(elseNode)

	if err := Bind(list, nil); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if outer.ForExpr != ".Items" || outer.ForVal != "$val" || outer.ForKey != "$key" {
		t.Fatalf("outer loop = {%q, %q, %q}, want {.Items, $val, $key}", outer.ForExpr, outer.ForVal, outer.ForKey)
	}
	if inner.ForExpr != "$val" || inner.ForVal != "$val1" || inner.ForKey != "" {
		t.Fatalf("inner loop = {%q, %q, %q}, want {$val, $val1, empty}", inner.ForExpr, inner.ForVal, inner.ForKey)
	}
	if got := string(inner.Nodes[0].(*ast.Code).Code); got != "(add $key $val1)" {
		t.Fatalf("inner code = %q, want (add $key $val1)", got)
	}
	if cond.Cond != "(and .Enabled (not .Hidden))" {
		t.Fatalf("if condition = %q, want (and .Enabled (not .Hidden))", cond.Cond)
	}
	if got := string(cond.Nodes[0].(*ast.Code).Code); got != ".Title" {
		t.Fatalf("if code = %q, want .Title", got)
	}
	if got := string(elseNode.Code); got != "else" {
		t.Fatalf("else code = %q, want else", got)
	}
}

// TestBindCaseVarsAndBranches covers case capture allocation and expression
// binding of the case value, when values and branch bodies, including nesting
// and collision avoidance with visible loop variables.
func TestBindCaseVarsAndBranches(t *testing.T) {
	src := &ast.Source{Name: "case.pug"}
	list := ast.NewList(src, 0)

	c := ast.NewCase(src, 0, "Status")
	nested := ast.NewCase(src, 0, "Kind")
	nested.AppendWhen(&ast.CaseBranch{
		Pos:   0,
		Cond:  "'inner'",
		Nodes: []ast.Node{ast.NewCode(src, 0, "Kind", syntax.TokenCodeBuffered)},
	})
	nested.AppendDefault([]ast.Node{ast.NewCode(src, 0, "Status", syntax.TokenCodeBuffered)})
	c.AppendWhen(&ast.CaseBranch{
		Pos:   0,
		Cond:  "'draft'",
		Nodes: []ast.Node{nested},
	})
	c.AppendDefault([]ast.Node{ast.NewCode(src, 0, "Status", syntax.TokenCodeBuffered)})
	list.Append(c)

	// A loop binding called __case1 must not be reused as the nested case var.
	loop := ast.NewCond(src, 0, "__case1 in Items", syntax.TokenEach)
	loopCase := ast.NewCase(src, 0, "Kind")
	loopCase.AppendWhen(&ast.CaseBranch{
		Pos:   0,
		Cond:  "'x'",
		Nodes: []ast.Node{ast.NewCode(src, 0, "__case1", syntax.TokenCodeBuffered)},
	})
	loop.Append(loopCase)
	list.Append(loop)

	if err := Bind(list, nil); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if c.VarName != "__case1" || c.Cond != ".Status" {
		t.Fatalf("case = {%q, %q}, want {__case1, .Status}", c.VarName, c.Cond)
	}
	if got := c.Branches[0].Cond; got != `"draft"` {
		t.Fatalf("when cond = %q, want %q", got, `"draft"`)
	}
	if got := string(c.Default[0].(*ast.Code).Code); got != ".Status" {
		t.Fatalf("case default code = %q, want .Status", got)
	}
	if nested.VarName != "__case2" || nested.Cond != ".Kind" {
		t.Fatalf("nested case = {%q, %q}, want {__case2, .Kind}", nested.VarName, nested.Cond)
	}
	if got := string(nested.Default[0].(*ast.Code).Code); got != ".Status" {
		t.Fatalf("nested case default = %q, want .Status", got)
	}
	if loopCase.VarName != "__case3" || loopCase.Cond != ".Kind" {
		t.Fatalf("loop case = {%q, %q}, want {__case3, .Kind}", loopCase.VarName, loopCase.Cond)
	}
	if got := string(loopCase.Branches[0].Nodes[0].(*ast.Code).Code); got != "$__case1" {
		t.Fatalf("loop case when body = %q, want $__case1", got)
	}
}

// TestBindMixinParamsRestAndCallerBlock covers mixin parameter allocation,
// rest list construction, default fixed arguments and caller-scope block
// binding with reservation of the mixin's own parameter variables.
func TestBindMixinParamsRestAndCallerBlock(t *testing.T) {
	src := &ast.Source{Name: "mixin.pug"}
	list := ast.NewList(src, 0)

	loop := ast.NewCond(src, 0, "title in Items", syntax.TokenEach)
	m := ast.NewMixin(src, 0)
	m.AttrName = []string{"title", "...args"}
	m.AttrCode = []string{"Title", ""}
	m.RestArgs = []string{"Count + 1", "title"}
	m.Append(ast.NewCode(src, 0, "title + len(args)", syntax.TokenCodeBuffered))

	// Caller block content is written in the caller scope and contains a nested
	// mixin that declares the same parameter name; that declaration must avoid
	// the enclosing mixin's allocated $title1 variable.
	innerCaller := ast.NewMixin(src, 0)
	innerCaller.AttrName = []string{"title"}
	innerCaller.AttrCode = []string{"title"}
	innerCaller.Append(ast.NewCode(src, 0, "title", syntax.TokenCodeBuffered))
	m.AppendToBlock(ast.NewCode(src, 0, "title", syntax.TokenCodeBuffered))
	m.AppendToBlock(innerCaller)
	loop.Append(m)
	list.Append(loop)

	if err := Bind(list, nil); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if loop.ForVal != "$title" {
		t.Fatalf("loop ForVal = %q, want $title", loop.ForVal)
	}
	if got := m.AttrName[0]; got != "title1" {
		t.Fatalf("mixin param name = %q, want title1 (caller loop already binds $title)", got)
	}
	if got := m.AttrCode[0]; got != ".Title" {
		t.Fatalf("mixin fixed arg = %q, want .Title", got)
	}
	if got := m.AttrName[1]; got != "args" {
		t.Fatalf("mixin rest name = %q, want args", got)
	}
	if got, want := m.AttrCode[1], "(list (add .Count 1) $title)"; got != want {
		t.Fatalf("mixin rest arg = %q, want %q", got, want)
	}
	if got, want := string(m.Nodes[0].(*ast.Code).Code), "(add $title1 (len $args))"; got != want {
		t.Fatalf("mixin body = %q, want %q", got, want)
	}
	if got := string(m.Block[0].(*ast.Code).Code); got != "$title" {
		t.Fatalf("caller block code = %q, want $title", got)
	}
	if got := innerCaller.AttrCode[0]; got != "$title" {
		t.Fatalf("nested mixin arg = %q, want $title", got)
	}
	if got := innerCaller.AttrName[0]; got != "title2" {
		t.Fatalf("nested mixin param name = %q, want title2 (avoid $title1)", got)
	}
	if got, want := string(innerCaller.Nodes[0].(*ast.Code).Code), "$title2"; got != want {
		t.Fatalf("nested mixin body = %q, want %q", got, want)
	}
}

// TestBindAttributesInterpolationMergeAndSpread covers quoted literal opacity,
// dynamic attribute translation, attribute interpolation, merged attributes,
// merged interpolation and &attributes spread translation in loop scope.
func TestBindAttributesInterpolationMergeAndSpread(t *testing.T) {
	src := &ast.Source{Name: "attrs.pug"}
	list := ast.NewList(src, 0)
	loop := ast.NewCond(src, 0, "item in Items", syntax.TokenEach)

	tag := ast.NewTag(src, 0, "a", syntax.TokenTag)
	tag.AttrPos("href", `"/items/#{item.id}"`, false, 0)
	tag.AttrPos("title", "Name", false, 0)
	tag.AttrPos("class", `"foo"`, false, 0)
	tag.AttrPos("class", `"bar"`, false, 0)
	tag.AttrPos("data-x", `"#{item.id}"`, false, 0)
	tag.AttrPos("data-y", `"x"`, false, 0)
	tag.AttrPos("data-y", `"#{Base}"`, false, 0)
	tag.AttrPos("@click", `"open ? 'a' : 'b'"`, false, 0)
	tag.Spreads = []ast.AttrSpread{{Expr: "Attrs", Pos: 0}}
	loop.Append(tag)
	list.Append(loop)

	if err := Bind(list, nil); err != nil {
		t.Fatalf("Bind: %v", err)
	}

	href := tag.AttrBoundAt(0)
	if href == nil || len(href.Parts) != 2 {
		t.Fatalf("href bound = %#v, want two segments", href)
	}
	if href.Parts[0].Lit != "/items/" || href.Parts[0].Dynamic {
		t.Fatalf("href literal segment = %#v, want literal /items/", href.Parts[0])
	}
	if href.Parts[1].Expr != "$item.id" || !href.Parts[1].Dynamic || href.Parts[1].Trusted {
		t.Fatalf("href dynamic segment = %#v, want escaped $item.id", href.Parts[1])
	}

	if got := tag.AttrCode[1]; got != ".Name" {
		t.Fatalf("dynamic title attr = %q, want .Name", got)
	}
	if got := tag.AttrCode[2]; got != `"foo bar"` {
		t.Fatalf("merged class attr = %q, want %q", got, `"foo bar"`)
	}

	dataX := tag.AttrBoundAt(3)
	if dataX == nil || len(dataX.Parts) != 1 || dataX.Parts[0].Expr != "$item.id" {
		t.Fatalf("data-x bound = %#v, want one dynamic $item.id segment", dataX)
	}

	dataY := tag.AttrBoundAt(4)
	if dataY == nil || len(dataY.Parts) != 3 {
		t.Fatalf("data-y merged bound = %#v, want three segments", dataY)
	}
	if dataY.Parts[0].Lit != "x" || dataY.Parts[1].Lit != " " {
		t.Fatalf("data-y literal segments = %#v, want x then space", dataY.Parts[:2])
	}
	if dataY.Parts[2].Expr != ".Base" || !dataY.Parts[2].Dynamic {
		t.Fatalf("data-y dynamic segment = %#v, want .Base", dataY.Parts[2])
	}

	if got := tag.AttrCode[5]; got != `"open ? 'a' : 'b'"` {
		t.Fatalf("opaque @click attr = %q, want unchanged literal", got)
	}
	if got := tag.Spreads[0].Expr; got != ".Attrs" {
		t.Fatalf("spread expr = %q, want .Attrs", got)
	}
}

// TestBindBlocksSortedDeterministic covers binding named block bodies that live
// outside the root in a deterministic order.
func TestBindBlocksSortedDeterministic(t *testing.T) {
	src := &ast.Source{Name: "blocks.pug"}
	makeBlock := func() (*ast.List, *ast.Case) {
		list := ast.NewList(src, 0)
		c := ast.NewCase(src, 0, "Status")
		c.AppendWhen(&ast.CaseBranch{Pos: 0, Cond: "'x'", Nodes: []ast.Node{ast.NewCode(src, 0, "Status", syntax.TokenCodeBuffered)}})
		list.Append(c)
		return list, c
	}
	blockA, caseA := makeBlock()
	blockZ, caseZ := makeBlock()
	if err := Bind(nil, map[string]*ast.List{"z": blockZ, "a": blockA}); err != nil {
		t.Fatalf("Bind blocks: %v", err)
	}
	if caseA.VarName != "__case1" || caseZ.VarName != "__case2" {
		t.Fatalf("block case vars = {%q, %q}, want {__case1, __case2}", caseA.VarName, caseZ.VarName)
	}
}

// TestBindDiagnostics covers source-located binding errors: unsupported
// expressions keep the owning source position and diagnostic text, malformed
// interpolation is located at the interpolation sigil, and invalid spreads are
// rejected before translation.
func TestBindDiagnostics(t *testing.T) {
	t.Run("expression", func(t *testing.T) {
		src := &ast.Source{Name: "expr.pug", Text: "ok\nNope+\n"}
		list := ast.NewList(src, 0)
		list.Append(ast.NewCode(src, 3, "Nope+", syntax.TokenCodeBuffered))
		err := Bind(list, nil)
		if err == nil {
			t.Fatal("Bind succeeded, want unsupported expression diagnostic")
		}
		be, ok := err.(*Error)
		if !ok {
			t.Fatalf("error type = %T, want *bind.Error", err)
		}
		if be.Source != src || be.Pos != 3 {
			t.Fatalf("diagnostic provenance = {%v, %d}, want {expr.pug, 3}", be.Source.Name, be.Pos)
		}
		want := `expr.pug:2:1: unsupported expression "Nope+":`
		if !strings.HasPrefix(err.Error(), want) {
			t.Fatalf("error = %q, want prefix %q", err.Error(), want)
		}
	})

	t.Run("attribute interpolation", func(t *testing.T) {
		src := &ast.Source{Name: "attrs.pug", Text: `a(href="a #{Name")`}
		tag := ast.NewTag(src, 0, "a", syntax.TokenTag)
		tag.Attr("href", `"a #{Name"`, false)
		list := ast.NewList(src, 0)
		list.Append(tag)
		err := Bind(list, nil)
		if err == nil {
			t.Fatal("Bind succeeded, want unterminated interpolation diagnostic")
		}
		be, ok := err.(*Error)
		if !ok {
			t.Fatalf("error type = %T, want *bind.Error", err)
		}
		if be.Source != src || be.Pos != 3 {
			t.Fatalf("diagnostic provenance = {%v, %d}, want {attrs.pug, 3}", be.Source.Name, be.Pos)
		}
		if !strings.Contains(be.Msg, "unterminated attribute-value interpolation (#{...})") {
			t.Fatalf("diagnostic = %q, want unterminated interpolation", be.Msg)
		}
	})

	t.Run("spread missing expression", func(t *testing.T) {
		src := &ast.Source{Name: "spread.pug"}
		tag := ast.NewTag(src, 0, "div", syntax.TokenTag)
		tag.Spreads = []ast.AttrSpread{{Expr: "  ", Pos: 2}}
		list := ast.NewList(src, 0)
		list.Append(tag)
		err := Bind(list, nil)
		if err == nil || !strings.Contains(err.Error(), "&attributes is missing an expression") {
			t.Fatalf("Bind error = %v, want missing expression diagnostic", err)
		}
	})

	t.Run("spread non map", func(t *testing.T) {
		src := &ast.Source{Name: "spread.pug"}
		tag := ast.NewTag(src, 0, "div", syntax.TokenTag)
		tag.Spreads = []ast.AttrSpread{{Expr: "'hello'", Pos: 2}}
		list := ast.NewList(src, 0)
		list.Append(tag)
		err := Bind(list, nil)
		if err == nil || !strings.Contains(err.Error(), "&attributes expects a map value, got string literal") {
			t.Fatalf("Bind error = %v, want non-map diagnostic", err)
		}
	})
}
