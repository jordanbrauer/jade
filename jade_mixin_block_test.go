package jade_test

// Executable contract for Pug mixin blocks.
//
// A mixin definition may contain a bare `block`, which is the point where the
// caller's indented content renders. Blocks are resolved on the server, per
// call: one definition can be expanded with different content or with none, so
// the emitted source is ordinary html/template with no JavaScript and no
// runtime helper. These tests compile Pug, assert the emitted source parses,
// execute it with stdlib html/template, and pin the semantics: caller content
// at the placeholder, nested/forwarded blocks, `block` inside each/if,
// `if block` presence folds, caller-scope binding of block content, unchanged
// behaviour for mixins without a block, and source-located diagnostics for
// malformed block usage.

import (
	"bytes"
	"errors"
	"html/template"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jordanbrauer/jade"
)

// mixinBlockTemplate compiles source in the requested dialect, then parses and
// executes the emitted source with data.
func mixinBlockTemplate(t *testing.T, name string, source []byte, dialect jade.Dialect, data any) (emitted, rendered string) {
	t.Helper()
	compiled, err := jade.ParseDialect(name, source, dialect)
	if err != nil {
		t.Fatalf("ParseDialect(%s): %v", name, err)
	}
	return compiled, executeMixinBlockTemplate(t, name, compiled, data)
}

func executeMixinBlockTemplate(t *testing.T, name, emitted string, data any) string {
	t.Helper()
	tpl, err := template.New(name).Funcs(jade.RuntimeFuncMap()).Parse(emitted)
	if err != nil {
		t.Fatalf("emitted source is not valid html/template: %v\n%s", err, emitted)
	}
	var out bytes.Buffer
	if err := tpl.Execute(&out, data); err != nil {
		t.Fatalf("execute emitted template: %v\n%s", err, emitted)
	}
	return out.String()
}

// assertNoJavaScript fails when emitted source could run client JavaScript.
// Mixin blocks are compile-time content injection; they must never generate
// script code, doT-style calls, or JavaScript expressions.
func assertNoJavaScript(t *testing.T, emitted string) {
	t.Helper()
	for _, unwanted := range []string{"<script", "javascript:", "function", "=>"} {
		if strings.Contains(emitted, unwanted) {
			t.Errorf("emitted source unexpectedly contains JavaScript marker %q\n%s", unwanted, emitted)
		}
	}
}

// TestMixinBlockRendersCallerContent covers AC #1: the caller's indented block
// content renders exactly at the definition's `block` placeholder, in order,
// and not before or after the mixin body.
func TestMixinBlockRendersCallerContent(t *testing.T) {
	const source = `mixin article(title)
  article.article
    h1= title
    block
    footer after block
+article('Hello world')
  p body one
  p body two
`
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil)
	want := `<article class="article"><h1>Hello world</h1><p>body one</p><p>body two</p><footer>after block</footer></article>`
	if !strings.Contains(rendered, want) {
		t.Fatalf("rendered HTML is missing %q\n%s", want, rendered)
	}
	// The placeholder is where the content lands: block content sits between
	// the heading and the footer in emitted order.
	if h, b, f := strings.Index(emitted, "<h1>"), strings.Index(emitted, "<p>body one</p>"), strings.Index(emitted, "<footer>"); !(h < b && b < f) {
		t.Errorf("emitted source does not place the block content between h1 and footer (h1=%d body=%d footer=%d)\n%s", h, b, f, emitted)
	}
	assertNoJavaScript(t, emitted)
}

// TestMixinBlockPresenceTest covers the Pug `if block` / `unless block`
// presence test. Presence is static per call, so it is folded at compile time:
// the selected branch is emitted and no `{{ if }}` action on an undefined
// "block" function is generated.
func TestMixinBlockPresenceTest(t *testing.T) {
	const source = `mixin card(title)
  .card
    h2= title
    if block
      block
    else
      p.empty no content
mixin shell
  .shell
    unless block
      p.empty empty shell
    else
      block
+card('A')
+card('B')
  p given
+shell
+shell
  p filled
`
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil)
	for _, want := range []string{
		`<div class="card"><h2>A</h2><p class="empty">no content</p></div>`,
		`<div class="card"><h2>B</h2><p>given</p></div>`,
		`<div class="shell"><p class="empty">empty shell</p></div>`,
		`<div class="shell"><p>filled</p></div>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	if strings.Contains(emitted, "block") {
		t.Errorf("emitted source still refers to a block name instead of folding the presence test\n%s", emitted)
	}
}

// TestMixinBlockNestedAndForwarded covers the nested half of AC #2: a mixin
// call inside caller block content, and a mixin forwarding its own block to a
// nested mixin (one and two levels deep).
func TestMixinBlockNestedAndForwarded(t *testing.T) {
	const source = `mixin card(title)
  .card
    h2= title
    block
mixin panel(title)
  .panel
    h1= title
    block
mixin page(title)
  +panel(title)
    block
mixin layout(title)
  +page(title)
    block
+card('Outer')
  +card('Inner')
    p deep body
+layout('Title')
  p forwarded twice
`
	_, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil)
	for _, want := range []string{
		// A mixin call nested in the caller's block content keeps its own block.
		`<div class="card"><h2>Inner</h2><p>deep body</p></div>`,
		// A block forwarded through two definitions still renders once.
		`<div class="panel"><h1>Title</h1><p>forwarded twice</p></div>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	if strings.Contains(rendered, "forwarded twice</p><p>forwarded twice") {
		t.Errorf("forwarded block rendered more than once\n%s", rendered)
	}
}

// TestMixinBlockInsideEachAndIf covers the control-flow half of AC #2: a
// placeholder inside `each` renders the caller content once per iteration, a
// placeholder inside `if` renders it only when the branch is taken, and caller
// block content may itself contain `each`/`if`.
func TestMixinBlockInsideEachAndIf(t *testing.T) {
	const source = `mixin list
  ul
    each item in .Items
      li
        span.count= item
        block
mixin conditional(show)
  if show
    section
      block
+list
  em shown
+conditional(.Active)
  p active body
+conditional(.Inactive)
  p never
+conditional(.Active)
  each note in .Notes
    p= note
`
	data := map[string]any{
		"Items":    []string{"one", "two"},
		"Active":   true,
		"Inactive": false,
		"Notes":    []string{"first", "second"},
	}
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, data)
	for _, want := range []string{
		`<li><span class="count">one</span><em>shown</em></li>`,
		`<li><span class="count">two</span><em>shown</em></li>`,
		`<section><p>active body</p></section>`,
		`<section><p>first</p><p>second</p></section>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	if strings.Contains(rendered, "never") {
		t.Errorf("block content rendered for an untaken branch\n%s", rendered)
	}
	if strings.Contains(emitted, "block") {
		t.Errorf("emitted source still contains a block placeholder\n%s", emitted)
	}
}

// TestMixinBlockRepeatPlaceholder covers Pug's behaviour for a definition that
// references `block` more than once: the caller content renders at every
// placeholder.
func TestMixinBlockRepeatPlaceholder(t *testing.T) {
	const source = `mixin twice
  block
  hr
  block
+twice
  p repeated
`
	_, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil)
	want := "<p>repeated</p><hr/><p>repeated</p>"
	if !strings.Contains(rendered, want) {
		t.Fatalf("rendered HTML = %q, want it to contain %q", rendered, want)
	}
}

// TestMixinBlockInsideCase proves a placeholder inside a `case` branch renders
// the caller content only for the branch html/template selects.
func TestMixinBlockInsideCase(t *testing.T) {
	const source = `mixin status(kind)
  case kind
    when 'live'
      p.live live
      block
    default
      p.other other
+status(.Status)
  span published
`
	data := map[string]any{"Status": "live"}
	_, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, data)
	if want := `<p class="live">live</p><span>published</span>`; !strings.Contains(rendered, want) {
		t.Fatalf("rendered HTML = %q, want it to contain %q", rendered, want)
	}
}

// TestMixinBlockForwardedPresenceTest pins the interaction between forwarding
// and `if block`: an `if block` written under a nested call in a mixin body
// tests the enclosing mixin's block, not the nested call's, and is folded
// before the nested call's placeholders capture the content.
func TestMixinBlockForwardedPresenceTest(t *testing.T) {
	const source = `mixin inner
  .inner
    block
mixin outer
  +inner
    if block
      p yes
    else
      p no
+outer
  p hello
`
	// A second page proves the absent case without reusing the first use.
	const absent = `mixin inner
  .inner
    block
mixin outer
  +inner
    if block
      p yes
    else
      p no
+outer
`
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil)
	if want := `<div class="inner"><p>yes</p></div>`; !strings.Contains(rendered, want) {
		t.Errorf("rendered HTML = %q, want it to contain %q\n%s", rendered, want, emitted)
	}

	emittedAbsent, renderedAbsent := mixinBlockTemplate(t, "views/page.pug", []byte(absent), jade.DialectA, nil)
	if want := `<div class="inner"><p>no</p></div>`; !strings.Contains(renderedAbsent, want) {
		t.Errorf("rendered HTML = %q, want it to contain %q\n%s", renderedAbsent, want, emittedAbsent)
	}
	for _, src := range []string{emitted, emittedAbsent} {
		if strings.Contains(src, "block") {
			t.Errorf("emitted source still contains a block reference\n%s", src)
		}
	}
}

// TestMixinBlockPresenceElseIfPresent proves the fold also covers a taken
// branch followed by an `else if`: only the present branch is emitted, and an
// `else if` after a *present* block is not the diagnosed shape.
func TestMixinBlockPresenceElseIfPresent(t *testing.T) {
	const source = `mixin card
  if block
    p present
  else if .Condition
    p other
+card
  p caller
`
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, map[string]any{"Condition": true})
	if want := `<p>present</p>`; !strings.Contains(rendered, want) {
		t.Errorf("rendered HTML = %q, want it to contain %q\n%s", rendered, want, emitted)
	}
	if strings.Contains(rendered, "other") {
		t.Errorf("an else-if branch rendered although the block is present\n%s", rendered)
	}
	for _, unwanted := range []string{"block", "Condition"} {
		if strings.Contains(emitted, unwanted) {
			t.Errorf("emitted source still contains %q after folding the presence test\n%s", unwanted, emitted)
		}
	}
}

// TestMixinBlockDialectBBlockIsData pins the dialect B boundary documented in
// docs/dialect-b.md: a bare `block` operand is a data field there, while
// `if block` would still fold as a presence test inside a mixin definition.
func TestMixinBlockDialectBBlockIsData(t *testing.T) {
	const source = `mixin card
  p= block
+card
  p caller
`
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectB, map[string]any{"block": "data value"})
	if want := "<p>data value</p>"; !strings.Contains(rendered, want) {
		t.Fatalf("rendered HTML = %q, want it to contain %q\n%s", rendered, want, emitted)
	}
}

// TestMixinBlockNameIsNotReservedWhenBound proves the `block` operand diagnostic
// does not reject an ordinary binding with that name: a loop variable or mixin
// parameter called block keeps its usual meaning and resolves through the
// binding pass.
func TestMixinBlockNameIsNotReservedWhenBound(t *testing.T) {
	const source = `mixin list
  each block in .Items
    p= block
mixin label(block)
  span= block
+list
+label('value')
`
	data := map[string]any{"Items": []string{"one", "two"}}
	_, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, data)
	for _, want := range []string{"<p>one</p>", "<p>two</p>", "<span>value</span>"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
}

// TestMixinBlockContentDoesNotShadowParameters is the regression test for a
// block-local declaration shadowing an enclosing mixin parameter: a nested mixin
// parameter with the same name must get a distinct template variable, because
// the inlined block is emitted before the rest of the enclosing body.
func TestMixinBlockContentDoesNotShadowParameters(t *testing.T) {
	const source = `mixin inner(x)
  b= x
mixin outer(x)
  h1= x
  block
  p= x
+outer('outer')
  +inner('inner')
`
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, nil)
	for _, want := range []string{
		`<h1>outer</h1>`,
		`<b>inner</b>`,
		// The enclosing parameter still holds the outer value after the block.
		`<p>outer</p>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s\n%s", want, rendered, emitted)
		}
	}
	if !strings.Contains(emitted, `{{ $x1 := "inner" }}`) {
		t.Errorf("block-local parameter did not avoid the enclosing parameter variable\n%s", emitted)
	}
}

// TestMixinBlockPresenceHonoursBinding proves a `block` binding wins over the
// presence test: `each block in .Items` declares an ordinary variable, so
// `if block` is a runtime conditional, not a compile-time fold.
func TestMixinBlockPresenceHonoursBinding(t *testing.T) {
	const source = `mixin list
  each block in .Items
    if block
      p= block
+list
`
	data := map[string]any{"Items": []string{"one", "two"}}
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, data)
	for _, want := range []string{"<p>one</p>", "<p>two</p>"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s\n%s", want, rendered, emitted)
		}
	}
	if !strings.Contains(emitted, `{{ if $block }}`) {
		t.Errorf("bound `block` was folded as a presence test instead of emitted as a condition\n%s", emitted)
	}
}

// TestMixinWithoutBlockUnchanged covers AC #3: a mixin that uses no `block`
// renders exactly as before, whether or not the caller indents content under
// the call. Pug ignores caller content a mixin never uses; the old compiler
// emitted it before the body, which was neither Pug nor a defined behaviour of
// this subset.
func TestMixinWithoutBlockUnchanged(t *testing.T) {
	const bare = `mixin dialog(title)
  .dialog
    h1= title
    p stuff
+dialog('Whoop')
`
	wantBare := "<div class=\"dialog\"><h1>Whoop</h1><p>stuff</p></div>"
	emittedBare, renderedBare := mixinBlockTemplate(t, "views/page.pug", []byte(bare), jade.DialectA, nil)
	if !strings.Contains(renderedBare, wantBare) {
		t.Fatalf("rendered HTML = %q, want it to contain %q", renderedBare, wantBare)
	}

	const withUnusedBlock = `mixin dialog(title)
  .dialog
    h1= title
    p stuff
+dialog('Whoop')
  p ignored content
`
	emittedUnused, renderedUnused := mixinBlockTemplate(t, "views/page.pug", []byte(withUnusedBlock), jade.DialectA, nil)
	if strings.Contains(renderedUnused, "ignored content") {
		t.Errorf("caller content rendered although the mixin has no block\n%s", renderedUnused)
	}
	if strings.Contains(emittedUnused, "ignored content") {
		t.Errorf("caller content emitted although the mixin has no block\n%s", emittedUnused)
	}
	if renderedBare != renderedUnused {
		t.Errorf("a mixin without a block changed output when the caller indented unused content:\n bare: %q\nunused: %q", renderedBare, renderedUnused)
	}
	if emittedBare != emittedUnused {
		t.Errorf("a mixin without a block changed emitted source when the caller indented unused content:\n bare: %q\nunused: %q", emittedBare, emittedUnused)
	}
}

// TestMixinBlockBindsCallerScope covers the scope contract: caller block
// content is bound in the caller's scope, not the mixin's parameter scope. A
// mixin parameter with the same name as a caller variable must not capture the
// caller's reference, and the parameter must not leak into later caller
// content.
func TestMixinBlockBindsCallerScope(t *testing.T) {
	const source = `mixin badge(title)
  .badge
    h2= title
    block
each title in .Items
  +badge(title)
    p= title
`
	data := map[string]any{"Items": []string{"first", "second"}}
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectA, data)
	for _, want := range []string{
		`<div class="badge"><h2>first</h2><p>first</p></div>`,
		`<div class="badge"><h2>second</h2><p>second</p></div>`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered HTML is missing %q\n%s", want, rendered)
		}
	}
	// The mixin parameter must be a distinct template variable from the caller's
	// loop variable; sharing one would silently render the wrong value.
	for _, want := range []string{
		`{{ range $title := .Items }}`,
		`{{ $title1 := $title }}`,
		`<h2>{{ $title1 }}</h2><p>{{ $title }}</p>`,
	} {
		if !strings.Contains(emitted, want) {
			t.Errorf("emitted source is missing %q\n%s", want, emitted)
		}
	}
}

// TestMixinBlockDialectB proves block content follows the selected dialect: a
// B expression in the caller block is translated and executed like any other B
// expression.
func TestMixinBlockDialectB(t *testing.T) {
	const source = `mixin box(label)
  .box
    h2= label
    block
+box('Count')
  p= Count + 1
`
	data := map[string]any{"Count": 3}
	emitted, rendered := mixinBlockTemplate(t, "views/page.pug", []byte(source), jade.DialectB, data)
	if want := "<div class=\"box\"><h2>Count</h2><p>4</p></div>"; !strings.Contains(rendered, want) {
		t.Fatalf("rendered HTML = %q, want it to contain %q\n%s", rendered, want, emitted)
	}
	if !strings.Contains(emitted, `{{ (add .Count 1) }}`) {
		t.Errorf("dialect B block expression was not translated\n%s", emitted)
	}
}

// TestMixinBlockIncludedDefinition proves a mixin declared in an included file
// keeps its block placeholder when it is used from the including template: the
// include inherits the mixin definition, and the block content comes from the
// page.
func TestMixinBlockIncludedDefinition(t *testing.T) {
	fsys := fstest.MapFS{
		"views/shell.pug": {Data: []byte("mixin shell\n  .shell\n    block\n")},
		"views/page.pug":  {Data: []byte("include shell.pug\n+shell\n  p from page\n")},
	}
	c := jade.New(fsys)
	emitted, err := c.Compile("views/page.pug", []byte("include shell.pug\n+shell\n  p from page\n"))
	if err != nil {
		t.Fatalf("Compile(views/page.pug): %v", err)
	}
	rendered := executeMixinBlockTemplate(t, "views/page.pug", emitted, nil)
	if want := `<div class="shell"><p>from page</p></div>`; !strings.Contains(rendered, want) {
		t.Fatalf("rendered HTML = %q, want it to contain %q\n%s", rendered, want, emitted)
	}
}

// TestMixinBlockDiagnostics pins malformed block usage: bare `block` outside a
// mixin definition, a presence test outside a mixin, `block` used as an
// expression, and an `else if` chain after an absent block. Every case is a
// source-located *jade.Error with no emitted source.
func TestMixinBlockDiagnostics(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantLine int
		wantMsg  string
	}{
		{
			name:     "block-outside-mixin",
			source:   "p before\nblock\n",
			wantLine: 2,
			wantMsg:  "block can only be used inside a mixin definition",
		},
		{
			name:     "if-block-outside-mixin",
			source:   "if block\n  p yes\nelse\n  p no\n",
			wantLine: 1,
			wantMsg:  `the "block" presence test is only valid inside a mixin definition`,
		},
		{
			name:     "unless-block-outside-mixin",
			source:   "unless block\n  p no\n",
			wantLine: 1,
			wantMsg:  `the "block" presence test is only valid inside a mixin definition`,
		},
		{
			name:     "block-as-expression",
			source:   "mixin card\n  p= block\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "block-as-unescaped-expression",
			source:   "mixin card\n  p!= block\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "block-as-interpolation",
			source:   "mixin card\n  p #{block}\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "block-as-attribute-expression",
			source:   "mixin card\n  div(title=block)\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "block-as-each-source",
			source:   "mixin card\n  each item in block\n    p= item\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "block-as-case-expression",
			source:   "mixin card\n  case block\n    when 'a'\n      p a\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "block-as-mixin-argument",
			source:   "mixin inner\n  p inner\nmixin card\n  +inner(block)\n+card\n  p caller\n",
			wantLine: 4,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			// A malformed definition is diagnosed when it is parsed, even if it
			// is never used and never emitted.
			name:     "block-as-expression-unused-definition",
			source:   "mixin card\n  p= block\n",
			wantLine: 2,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "named-block-inside-mixin",
			source:   "mixin card\n  block section\n+card\n  p caller\n",
			wantLine: 2,
			wantMsg:  "a named template-inheritance block cannot be declared inside a mixin definition",
		},
		{
			name:     "else-if-block",
			source:   "mixin card\n  if .Condition\n    p c\n  else if block\n    p b\n+card\n  p caller\n",
			wantLine: 4,
			wantMsg:  "`else if block` is not supported",
		},
		{
			name:     "when-block",
			source:   "mixin card\n  case .Kind\n    when block\n      p a\n+card\n  p caller\n",
			wantLine: 3,
			wantMsg:  "block is a statement placeholder, not an expression",
		},
		{
			name:     "else-if-after-absent-block",
			source:   "mixin card\n  if block\n    p has\n  else if .Condition\n    p other\n+card\n",
			wantLine: 2,
			wantMsg:  "`else if` after a block presence test is not supported",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			emitted, err := jade.Parse("views/page.pug", []byte(tc.source))
			if err == nil {
				t.Fatalf("expected a diagnostic, got emitted source:\n%s", emitted)
			}
			if emitted != "" {
				t.Fatalf("failed compilation returned emitted source:\n%s", emitted)
			}
			var diag *jade.Error
			if !errors.As(err, &diag) {
				t.Fatalf("error is not a *jade.Error: %T %v", err, err)
			}
			if diag.Name != "views/page.pug" {
				t.Errorf("diagnostic file = %q, want views/page.pug", diag.Name)
			}
			if diag.Line != tc.wantLine {
				t.Errorf("diagnostic line = %d, want %d (%v)", diag.Line, tc.wantLine, err)
			}
			if diag.Col < 1 {
				t.Errorf("diagnostic has no column: %v", err)
			}
			if !strings.Contains(diag.Msg, tc.wantMsg) {
				t.Errorf("diagnostic %q does not contain %q", diag.Msg, tc.wantMsg)
			}
			if want := "views/page.pug:"; !strings.Contains(err.Error(), want) {
				t.Errorf("diagnostic %q does not report %q", err, want)
			}
		})
	}
}
