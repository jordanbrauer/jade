# PLAN — Pug-shaped templates for Go

**Status:** Phase 0 complete — fork hygiene landed. This remains the design
reference; the fork backlog is the plan of record for compiler work.
**Date:** 2026-12-08
**Revised:** 2026-12-08 — reconciled with hex `doc-10`/TASK-114/TASK-61; added
the repository split, backlog boundary and page-vs-include rule. Phase 0 is
now marked complete and stale references are cleaned up.
**Scope:** the `jordanbrauer/jade` fork, plus the hand-off to `hex/view` and
`hex/site`. This document records the design discussion that started from
hex TASK-114/TASK-61; it is not an ADR. Fork decisions live in the fork
backlog; hex decisions live in `hex/backlog/decisions/` or `docs/adr/`.

---

## 1. What this repo is for

This repository is a fork of [`github.com/Joker/jade`](https://github.com/Joker/jade)
at commit `2a11849` (2023). The goal is not to maintain a Pug/JavaScript
implementation. The goal is:

> A Pug-shaped HTML template compiler for server-side Go, producing
> `html/template` source, with no JavaScript execution and no Go code
> generation.

It exists to give hex a nicer presentation-layer syntax for layouts, themes,
and pages, and to be a reference implementation for `hex/view/jade` and
`hex/site/render`.

**Canonical extension:** `.pug` with Pug syntax. `.jade` remains a compatibility
alias (fork decision-12); upstream `.jade` fixtures stay useful coverage.

Amber (`github.com/eknkc/amber`) is the primary reference implementation for
the compiler — not a dependency, and not a base to fork. Amber proves that a
Jade-like syntax can compile to `html/template` and that a Go expression
subset can be translated into template funcs without JavaScript. We borrow
its architecture and, where useful, its MIT-licensed ideas; we do not adopt
its syntax, its old parser, or its global `FuncMap`.

Upstream already has two modes:

1. `jade.Parse` — Jade/Pug → Go `html/template` text at runtime.
2. `cmd/jade` — Jade/Pug → Go source code.

This fork keeps and fixes (1). It retires (2): no `.go` files are generated,
no Go toolchain is required to render a theme, and no client-side Pug compiler
is shipped.

---

## 1.1 Repository split and backlog

This repository owns the **compiler**. Consumers own the **view engine and
integration**. The boundary is deliberate and is documented in
[`docs/compiler-api.md`](docs/compiler-api.md):

| Concern | This repo | Consumer (e.g. `hex/view`) |
|---|---|---|
| Pug lexer/parser/AST | yes | |
| scope/binding and expression translation | yes | |
| includes/extends/block composition | yes | |
| emit `html/template` source | yes | |
| source-located compiler diagnostics | yes | |
| template discovery, naming, caching | | yes |
| funcs, data files, Lua/Teal/Fennel | | yes |
| HTTP, assets, themes, site pages | | yes |
| consumer adoption, generator option, theme conversion | | yes |

The compiler must not import a consumer framework. Compiler tests use stdlib
`html/template`; consumer adoption lives in the consumer repository.

The fork backlog lives under `.backlog/` (`backlog task list --plain`). It holds
compiler work only. Consumer-side adoption tasks (including hex TASK-114/61/85)
are cross-references, not fork tasks. Hex adoption is tracked in the hex
repository.

---

## 2. Locked decisions

| ID | Decision | Status |
|---|---|---|
| D1 | **Approach A first:** Jade/Pug syntax compiles to Go `html/template` text, then `html/template` executes it to HTML. | Accepted |
| D2 | **Pug syntax, not Pug semantics.** Templates use one Go expression language: bare identifiers, operators, selectors, calls, a simple ternary and index/slice translate to `html/template` actions and helpers. No JavaScript is executed. | Accepted (fork decision-18) |
| D3 | **No JavaScript execution.** JS in `script.`/`style.` blocks is client code and passes through verbatim. Arbitrary `-` JS statements are not executed. | Accepted |
| D4 | **Capabilities live in Go/Lua functions.** Templates call registered `template.FuncMap` entries; later, Lua-backed functions can be exposed the same way. | Direction |
| D5 | **The server owns state.** Templates render server-supplied view models. Live/reactive behaviour belongs in HTMX/SSE/actors, not in template logic. | Direction |
| D6 | **Full Pug 3 compatibility is a non-goal.** We ship an honest, documented subset and fail unsupported constructs with source diagnostics. | Accepted |
| D7 | **Keep an AST/emitter seam** so a Lua expression/render backend can be added later without rewriting the parser. | Accepted |
| D8 | **Module path becomes `github.com/jordanbrauer/jade`; package name stays `jade`.** Keep `Preprocess(name, source)` working for `hex/view/jade`. | Accepted (fork TASK-1; hex TASK-114 cross-reference) |
| D9 | **hex keeps `html/template` as the default.** Jade is opt-in until loops, includes, and theme tests are proven. | Accepted (decision-9) |
| D10 | **Lua is staged:** Lua-backed funcs first, Lua expressions later, a Lua render engine only if needed. No commitment beyond L1 yet. | Proposed |
| D11 | **Fork and diverge from upstream** after the emitter rewrite; upstream fixes are best-effort cherry-picks, not a merge obligation. | Proposed |
| D12 | **Templates are trusted app code.** Third-party themes loaded as executable Lua would be untrusted and blocked on sandboxing (hex decision-6). | Proposed |
| D13 | **Go-expression translator.** An Amber-style translator turns an expression subset into template funcs: bare identifiers, operators, comparisons, boolean logic, a simple ternary and index/slice. It is the only expression language. | Superseded by decision-18 |
| D14 | **Amber is the reference, not a dependency.** Borrow the expression-translator pattern, `each`/range emission, and inheritance/inlining model; do not adopt Amber's syntax, old parser, or global `FuncMap`. | Accepted |
| D15 | **Client frameworks stay client-side.** HTMX, Alpine, and Tailwind attributes/classes are emitted as opaque HTML; their JavaScript is never executed server-side. Attribute names (`@click`, `:class`, `x-on:`, `hx-on::`) and Tailwind arbitrary values must survive parsing verbatim. | Accepted (fork decision-15) |
| D16 | **Lua/Teal/Fennel data files can sit next to templates.** A `data.lua`/`data.tl`/`data.fnl` executes at load time and its globals bind into the template: functions become template funcs, variables become template data, Algernon-style. Caching and state pooling are later performance work. | Proposed |
| D17 | **This repo is the compiler, not the view engine.** It owns Pug syntax, AST, scope/binding, expression translation, and emission to `html/template` source. Consumers own template sets, funcs, data, Lua/Teal/Fennel binding, caching, reload, and integration. | Accepted |

> **Decision numbering:** PLAN D-rows and fork Backlog decision IDs are
> independent namespaces. Fork decisions 11–17 are not PLAN D11–D17. See
> [`docs/decision-map.md`](docs/decision-map.md) for the mapping, statuses and
> grooming questions. Fork decisions 15–17 are accepted.

---

## 3. Why the fork exists: current state and the real bug

Joker/jade's `html/template` mode is a text emitter, not a working Pug
renderer. The known `each` bug is structural:

```go
// upstream config.go
cond__for = "{{/* %s, %s */}}{{ range %s }}"
```

It comments out the loop-variable assignment:

```pug
ul
  each user, name in users
    li #{name} #{user.email}
```

becomes:

```html
<ul>{{/* name, user */}}{{ range users }}
  <li>{{ name }} {{ user.email }}</li>
{{ end }}</ul>
```

`{{ name }}` and `{{ user.email }}` are not valid Go template actions. The
existing tests compare emitted text only; they never parse or execute it. That
is why the bug survives and why the upstream testdata `.tpl` files encode the
broken output.

Go template actions are also narrower than Pug/JS expressions. Verified with
the current Go toolchain:

```text
{{ print "a" + "b" }}        => illegal number syntax: "+"
{{ 1 + 2 }}                  => illegal number syntax: "+"
{{ user.isAnonymous }}       => function "user" not defined
{{ user.email }}             => function "user" not defined
{{ range $i, $v := .Items }} => valid
```

So Joker's output like `{{ print "user-" + name }}` is not merely un-Pug-like;
it is invalid `html/template`. The fork must replace the expression and scope
model, not just patch one format string.

There are two additional integration gaps:

- **No filesystem in `view.Preprocessor`.** `hex/view` passes only
  `(name, source)` to a preprocessor. Jade `include`/`extends` need a loader.
  The current adapter cannot resolve includes from an `embed.FS` or a theme
  overlay.
- **No Lua → `template.FuncMap` bridge.** Template capabilities are Go funcs
  only today (`hex/view.WithFuncs`).

The relevant hex backlog:

- **TASK-114** — hex-side cross-reference for the fork setup; completed here as fork TASK-1.
- **TASK-61** — hex-side adoption, loop verification, theme conversion.
- **TASK-85** — icebox: Jade as a `hex make frontend` option.
- **decision-9** — theme rendering goes through `hex/view`; default theme
  stays `html/template` until loops work.
- **decision-11** — frontend is generator scaffolding; hex embeds no theme,
  CSS, or JS.
- **decision-6** — Lua plugins are trusted repo-local code; sandboxing is
  post-1.0.
- **decision-20** — proposed additive `hex/actors` runtime; the relevant
  "server owns real state" direction.

### 3.1 Amber as the reference implementation

Amber is a small, MIT-licensed Go template engine that compiles a
Jade/HAML-inspired syntax to `html/template`. It is what Algernon uses for
`.amber` files. It is **not** Pug syntax and it is unmaintained (last commit
2017, no `go.mod`, 24 open issues), but it is the closest working reference
for the compiler we are building.

What Amber proves:

- A Jade-like syntax can compile to `html/template`, so Go's contextual
escaping stays in charge.
- A Go expression subset can be translated to template funcs without
JavaScript: Amber parses with `go/parser.ParseExpr`, maps bare identifiers to
`.Field`, maps `$var` to template variables, and emits helper calls such as
`__amber_add`, `__amber_gtr`, `not`, and `and`/`or`.
- `each $i, $v in Items` emits the correct `{{ range $i, $v := .Items }}`.
- Mixins, imports, and `extends`/`block` composition can be compile-time
inlined.

What Amber cannot do that this fork wants (verified against upstream):

- It is **not Pug syntax**: `a[href="..."]` instead of `a(href="...")`,
bare identifiers (`Items`) instead of `.Items`, and `$`-prefixed mixin args.
- No mixin blocks: `mixin card` + `block` renders a literal `<block>` element
(open issue #67).
- No `case`/`when`, `while`, `unless`, or `each ... else`. `case` and `while`
are silently parsed as HTML tags, which is worse than an error.
- No `script.` raw blocks: `script.` renders `<script>.</script>`.
- No `&attributes`, raw `include` of CSS/JS, or filters like `:markdown`.
- Only a Go expression subset: `items[0]` and `user["name"]` fail with
`Unsupported: *ast.IndexExpr`; slices, composite literals, pointers, type
assertions, function literals, and ternary are unsupported. `index(Items, 0)`
works.
- No `{{ define }}`/named templates; inheritance and imports are inlined into
plain template source. `Partial`/HTMX fragments need separate files or a
different renderer.
- It uses `http.FileSystem`, not `io/fs`, and a global mutable `FuncMap`.
There is no per-render context and no AST/backend seam for Lua.

What to borrow:

- The expression-translator pattern (Go AST → template funcs).
- Correct range emission and scope handling.
- Import/extends/block inlining and the compile-to-source model.
- Its tests as a sanity check for our expression translator.

What not to borrow:

- Amber syntax, its regex-based parser, global `FuncMap`, panic-based
diagnostics, old `http.FileSystem` API, and lack of named partials.
- Do not add Amber as a dependency. If hex ever wants `.amber` as a separate
optional backend, that is a small adapter package, not this fork's core.

---

## 4. The target model

### 4.1 What template authors write

```pug
doctype html
html(lang="en")
  head
    title= Title
  body
    h1= Heading

    if User.Anonymous
      p Welcome, guest
    else
      p Welcome back, #{User.Name}

    ul
      each val, key in Items
        li(data-key=key)= val

    a(href=URL) Link
```

### 4.2 What the compiler emits

```html
<!DOCTYPE html>
<html lang="en"><head><title>{{ .Title }}</title></head>
<body>
  <h1>{{ .Heading }}</h1>
  {{ if .User.Anonymous }}<p>Welcome, guest</p>{{ else }}<p>Welcome back, {{ .User.Name }}</p>{{ end }}
  <ul>{{ range $key, $val := .Items }}<li data-key="{{ print $key }}">{{ $val }}</li>{{ end }}</ul>
  <a href="{{ print .URL }}">Link</a>
</body></html>
```

### 4.3 Expression rules

There is one expression language, implemented by the Go-expression translator
and always on. It is **not Lua and not JavaScript**: it parses a documented Go
expression subset and rewrites it to `html/template` source, following Amber's
pattern.

- Bare identifiers map to the data root (`Title` → `.Title`) or to a scoped
  variable when one is declared.
- `$name` remains a template variable.
- Operators translate to helper funcs:
  `+ - * / %`, `== != < <= > >=`, `&& || !`, unary `+ -`, and parentheses.
- A simple ternary `cond ? a : b` maps to a `ternary` helper (a small addition
  beyond Amber).
- Selectors and calls work. Bracket access (`items[0]`, `user["name"]`) is
  translated through `index`/`slice` helpers; it must not silently produce
  wrong output.
- No arbitrary statements, closures, JavaScript truthiness/coercion, or
  `while`. Arithmetic and comparison follow Go semantics, not JS semantics.
- Unsupported expressions are source-located diagnostics, never emitted
  verbatim.
- Function calls use the caller's `template.FuncMap`; a bare identifier is
  always a data field, never an implicit function.
- The helper surface is `jade.RuntimeFuncMap()` (`safeHTML`, `add`, `sub`,
  `mul`, `div`, `mod`, `neg`, `pos`, `ternary`, `list`, `spreadAttrs`),
  documented in [`docs/compiler-api.md`](docs/compiler-api.md#expressions).
  `list` builds the template-data slice bound to a rest mixin parameter and
  carries tag attributes into `spreadAttrs`, which merges and renders
  `&attributes(...)` spreads.
- No JavaScript expression is translated: object/array literals, closures,
  statements and JS operators are outside the subset and diagnosed.
- Unescaped output is explicit, never a default: `!{expr}` and `!= expr`
  emit `{{ safeHTML (...) }}`, which marks the value as `template.HTML`.
  `#{expr}` and `= expr` keep html/template's contextual escaping. The
  `safeHTML` helper is part of `jade.RuntimeFuncMap()` (decision-14), and the
  emitted template needs that func map merged before it is parsed. In a
  script/style context html/template still JS/CSS-escapes the value, and in an
  attribute value it still applies attribute-context escaping. A quoted
  attribute literal with `!=` is static author text and is emitted as written;
  only dynamic attribute expressions are marked. Quoted attribute values also
  support server-side interpolation: `#{...}` emits a context-escaped action,
  `!{...}` marks only that fragment trusted under html/template's attribute
  context, and literal text stays author-written/opaque outside the sigils.

### 4.4 v1 support matrix

`yes` means the construct compiles and executes. `restricted` means it works
only in the documented context. `deferred` means v1 rejects it with a
source-located diagnostic and the row links the deferred task (m-6, or m-7 for
Lua L2/L3 work) that will add it.
`rejected` means it is retired and will not be added.

| Pug feature | v1 | Notes |
|---|---|---|
| `doctype html` and XHTML/legacy variants | yes | `doctype xml` is covered by the XML output row |
| tags, nested indentation | yes | |
| void tags | yes | `img`, `input`, `br`, etc. |
| `.class` / `#id` shorthand | restricted | literal form (`a.btn`, `#main`) only; interpolated shorthand (`a.foo-#{x}`) is not implemented |
| literal attributes | yes | quoted strings and literal booleans; space separation works when the next token starts a new `name=` attribute, but a bare boolean may follow only a quoted literal value |
| attribute expressions | yes | `a(href=URL)`, `input(value=Name)` |
| conditional boolean attributes | restricted | literal `checked` / `checked=false` toggles presence; a dynamic expression renders its string value (`checked="true"`), not a conditional attribute |
| attribute spread `&attributes(...)` | yes | map with string keys; `class` merges with spaces and `id` is last-write-wins (spread overrides tag, later spread overrides earlier; false/nil removes); booleans render `name="name"` for true and omit false/nil; values are attribute-escaped and URL-safe; statically non-map literals are compile diagnostics and dynamic non-map values are `spreadAttrs` execution errors |
| plain text and piped text | yes | |
| interpolation `#{expr}` | yes | escaped by html/template |
| tag interpolation `#[tag]` | yes | inline tags inside text blocks |
| escaped interpolation `\#{expr}` | yes | literal text without evaluation in text and quoted attribute values; `\#{...}` and `\!{...}` drop the escape backslash and render the interpolation text; malformed/unterminated escapes are source-located diagnostics |
| attribute-value interpolation | yes | server-side Go expressions inside quoted attribute values (`a(href="/items/#{item.id}")`, class/data attributes); `#{...}` segments are escaped by html/template in attribute context, `!{...}` segments use `safeHTML` but stay restricted to html/template attribute-context escaping (tags stripped/normalized; URL/CSS/JS filters still apply, so an unsafe URL becomes `#ZgotmplZ`); literal segments are HTML-escaped and `\#{...}` stays literal; ordinary quoted HTMX/Alpine/Tailwind values without sigils stay opaque (decision-15); unclosed, empty or malformed interpolation is a source-located diagnostic; XML output XML-escapes interpolated attribute values via `xmlAttr`; evidence: `testdata/matrix/attr-interpolation.pug` |
| unescaped interpolation `!{expr}` | restricted | `safeHTML` (decision-14); raw in text, JS-escaped in `script`/`style`; in quoted attribute values `!{...}` is trusted but html/template still applies attribute-context escaping |
| buffered code `= expr` | yes | Go expression; escaped by html/template |
| unescaped buffered `!= expr` | restricted | `safeHTML` (decision-14); raw in text, attribute context still escaped |
| unbuffered code `- ...` | deferred | m-7 TASK-13 (Lua L2/L3); v1 source-located diagnostic |
| `if` / `else if` / `else` | yes | direct mapping |
| `unless` | yes | `if not` |
| `each val in expr` | yes | `{{ range $val := expr }}` |
| `each val, key in expr` | yes | `{{ range $key, $val := expr }}`, with scope rewriting |
| `each ... else` | yes | Go `range`/`else` |
| `for val in expr` | yes | Pug synonym for `each` |
| `while expr` | deferred | m-7 TASK-22 (Lua L2/L3); v1 source-located diagnostic (decision-19) |
| `case expr` / `when` / `default` | yes | server-side equality chain over one captured value: `{{ $v := expr }}{{ if eq $v (...) }}`; string/int/bool values, several `when` branches, optional `default`, nested `case`; Go equality via `eq` (no JavaScript fallthrough or coercion); a case needs at least one `when`; malformed shapes are source-located diagnostics |
| mixins with args | yes | inline expansion with scoped `$param := arg` |
| rest mixin parameters `...args` | yes | trailing `...rest` binds zero or more trailing arguments to a template-data list via `list`; arity and malformed-rest errors are source-located diagnostics |
| mixin blocks | yes | caller indented content renders at bare `block`; `if block` / `unless block` folded at compile time (plain `else` only); nested and forwarded blocks, and `block` inside `each`/`if`; a call-site block for a mixin without `block` is ignored as in Pug; no JavaScript |
| includes | yes | compile-time inlining; `.pug`/`.jade` parsed; `.js`, `.css`, `.tpl`, `.md` copied verbatim |
| `extends` / `block` / `append` / `prepend` | yes | compile-time block composition |
| comments `//` / `//-` | yes | buffered vs omitted |
| raw HTML lines | yes | pass-through |
| `script.` / `style.` blocks | yes | raw client JS/CSS; `#{}`/`=` use the html/template context |
| `doctype xml` / XML output | restricted | requires XML output mode (`jade.WithOutputMode(jade.OutputXML)`); `doctype xml` emits a raw `<?xml version="1.0" encoding="utf-8"?>` processing instruction and static/dynamic text and attributes are escaped with `xmlText`/`xmlAttr` using `encoding/xml` rules; HTML raw-text elements (`script`, `style`), nested tags/raw markup/trusted raw content in `title`/`textarea`, filters, attribute spread, invalid XML names and HTML-mode `doctype xml` are source-located diagnostics; same single Go expression language |
| filters (`:markdown`, etc.) | restricted | `:markdown` renders block/inline Markdown to trusted HTML at compile time through the per-compiler Go filter registry (`jade.WithFilter`), emitted via `safeHTML`; other filter names are source-located diagnostics |
| `:go` filter | rejected | retired with codegen (decision-7); m-6 TASK-16 keeps it retired; source-located diagnostic |

Every row is enforced by `jade_matrix_test.go`: it parses this table, then
executes a fixture for every `yes`/`restricted` row and asserts file, line and
message for a fixture of every `deferred`/`rejected` row, including the linked
m-6 or m-7 task ID. Adding, removing or reclassifying a row without that evidence
fails the test.

JavaScript expression syntax (object/array literals, closures, statements) is
not a Pug construct in this matrix and is not translated; the Go-expression
subset supports `+`/`-`/`!`/`?:` and bracket access through helpers. See §4.3
for the boundary. The matrix does not add `while`, arbitrary statements, or JS
semantics; `while` remains deferred to m-7 TASK-22 (decision-19).

### 4.5 Semantics that need explicit documentation

- **Escaping:** `html/template` owns it. `=`/`#{}` keep contextual escaping;
  `!=`/`!{}` call the documented `safeHTML` helper, so the author explicitly
  marks the value trusted (decision-14). In `script`/`style` and attribute
  contexts html/template still applies its JS/CSS/attribute escaping. Keep
  `template.JS` values and use `#{}` for trusted JSON in a script block.
- **XML output mode:** XML templates use `jade.New(fsys,
  jade.WithOutputMode(jade.OutputXML))`; the expression language and parser are
  unchanged. `doctype xml` emits a raw XML processing instruction, static and
  dynamic text and attribute values are escaped with `encoding/xml` via
  `xmlText`/`xmlAttr` (bypassing html/template's HTML-only URL/CSS/JS filters),
  and raw XML lines/raw includes are trusted raw fragments. XML text/template
  constructs html/template cannot faithfully represent fail with source-located
  diagnostics (`script`/`style` elements, nested tags/raw markup/trusted raw
  content in `title`/`textarea`, filters, `&attributes`, invalid XML names,
  and `doctype xml` in HTML mode). `!=`/`!{}`/`safeHTML` remain the explicit trusted-raw escape
  hatch, so the author owns XML well-formedness there.
- **Filters:** filters run registered Go code at compile time, never
  JavaScript. `:markdown` output is trusted server-generated HTML emitted via
  `safeHTML`; its body is never re-parsed as template source, unknown filters
  fail with a source-located diagnostic, and `:go` stays retired (decision-7).
- **Attribute spread:** `&attributes(expr)` expects a Go map with string keys;
  `true` renders `name="name"`, `false`/`nil` omit, and values follow
  `html/template`'s attribute classification (HTML escaping, URL filtering and
  normalization, `on*` JS escaping, `style` CSS filtering, `srcset` filtering;
  trusted `template.URL`/`CSS`/`JS`/`Srcset` values bypass their filters).
  `class` merges with spaces, while `id` and other duplicate keys are
  last-write-wins (spread overrides tag, later spread overrides earlier).
- **Truthiness:** Go template truthiness, not JavaScript truthiness.
- **Iteration order:** Go map iteration is randomised; templates that need
  deterministic output must range over slices or sorted keys.
- **Missing values:** Go template renders zero values; Pug/JS often renders
  `undefined`. Use `default`/`with` helpers where absence matters.
- **Error location:** every diagnostic reports the Pug file, line, and, where
  practical, column.

### 4.6 Frontend interoperability: HTMX, Alpine, Tailwind

The template layer emits HTML. HTMX, Alpine, and Tailwind are client-side
concerns; they work if the compiler preserves attribute names and values
verbatim and never tries to evaluate client JavaScript. This is a hard
requirement, not a nice-to-have, because the default hex scaffolding uses
Alpine + HTMX + Tailwind.

Required compatibility:

- **HTMX:** `hx-get`, `hx-post`, `hx-put`, `hx-patch`, `hx-delete`,
  `hx-target`, `hx-swap`, `hx-trigger`, `hx-vals`, `hx-headers`,
  `hx-on::...`, `hx-boost`, `hx-push-url`, `hx-indicator`, `hx-confirm`,
  `hx-include`, `hx-select`, `hx-ext`.
- **Alpine:** `x-data`, `x-init`, `x-show`, `x-if`, `x-for`, `x-bind:...`,
  `x-on:...`, `x-model`, `x-modelable`, `x-text`, `x-html`, `x-ref`,
  `x-cloak`, `x-transition`, `x-effect`, `x-ignore`, `x-teleport`,
  the `@click` shorthand, `:class` shorthand, and `::` modifiers.
- **Tailwind:** class values containing `hover:`, `sm:`, `group-data-[...]`,
  arbitrary values like `bg-[url(...)]`, `w-[calc(...)]`,
  `text-[color:...]`, `data-[state=open]:`, `!`, and `/opacity`.
- Attribute values containing quotes, braces, parentheses, brackets, or
  colons must parse as one attribute when quoted. If the value is a Go
  template expression, it is emitted as a template action.
- Alpine and HTMX expressions are opaque strings. The server may interpolate
  values into them, but it never evaluates `@click`, `x-data`, `hx-on::...`,
  or any other client-side JavaScript.
- `hx-on::after-request` and `x-on:click` must not be mistaken for Pug `:`
  blocks, code, or filters.
- Tailwind arbitrary values with `[`/`]`/`(`/`)` must not confuse the
  attribute lexer.

**Acceptance:** a fixture page with HTMX attributes, Alpine `x-data` JSON,
`@click`, `:class`, and Tailwind arbitrary classes compiles, parses as
`html/template`, and renders with every attribute name and value intact. This
must be tested before hex adopts the fork.

---

## 5. Architecture

### 5.1 Pipeline

```text
Pug source
  → lexer/parser
  → AST (tags, attrs, text, if, each, case, mixin, block, expression nodes)
  → scope/binding pass
  → emitter backend
       → GoTemplateBackend   (v1)
       → LuaBackend          (future, see §8)
  → html/template source
  → html/template.Parse / Execute
```

### 5.2 AST and expression nodes

Do not hardcode `{{ ... }}` into every node. Expressions are typed AST nodes:

```go
type Expr struct {
    Source string
    Line   int
    Column int
}
```

The exact Go API is an implementation detail, but the invariant is not: the
AST stores expression source and provenance, and a backend decides how to
emit or evaluate it. That is what keeps a future Lua backend (L2/L3) from
being a rewrite.

### 5.3 Scope/binding pass

The binding pass is the fix for the upstream `each` bug and the source of most
correctness work.

- Maintain a scope stack: root data, each variables, mixin parameters, raw
  template variables.
- `each val, key in expr` declares `$val` and `$key` (unique names when loops
  nest), and rewrites references inside the body.
- Mixin invocation expands the mixin body with `$param := arg` declarations in
  a nested scope.
- `extends`/`block` composition happens after parsing but before emission, so
  the final template is a single valid `html/template` source.
- The pass must be string-aware: identifiers inside Go string literals,
  comments, and field names are not rewritten.

### 5.4 Filesystem and includes

Add an FS-aware compiler, while keeping the old function shape:

```go
// Package-level: standalone, no includes unless the OS filesystem is used.
func Preprocess(name string, source []byte) (string, error)

// Compiler: FS-aware includes/extends.
func New(fsys fs.FS, opts ...Option) *Compiler
func (c *Compiler) Preprocess(name string, source []byte) (string, error)
func (c *Compiler) Compile(name string, source []byte) (string, error)
```

`hex/view` can bind the method:

```go
compiler := jade.New(views.FS, jade.WithDir("."))
engine, err := view.New(views.FS,
    view.WithFuncs(funcs),
    view.WithPreprocessor(".jade", compiler.Preprocess),
    view.WithPreprocessor(".pug", compiler.Preprocess),
)
```

Include resolution rules:

- Relative to the including template's path.
- `.jade`/`.pug` are parsed and inlined.
- `.css`, `.js`, `.tpl`, and `.md` are copied as raw text.
- Missing includes and include cycles are startup errors.
- Theme overlays are resolved by the FS the caller passes; the compiler does
  not invent a second overlay order.
- **No page/include marker:** every `.pug` file is an ordinary template; the
  caller chooses what to render. Includes and base/layout files are
  conventions, not compiler metadata. The compiler emits plain source and does
  not add page markers or duplicate top-level definitions. See decision-11.

If the existing `view.Preprocessor` signature proves too limiting (for
example, a preprocessor needs to load sibling files), the preferred change is
an FS-aware preprocessor constructor or a small `Loader` option in hex/view,
not a fork-specific hack.

### 5.5 Diagnostics

Every unsupported construct gets a real error, not silent mangling:

```text
views/page.pug:3:5: unsupported expression "[]int{1, 2}": composite literals are not supported; pass data or call a helper function
views/page.pug:2:3: unbuffered code is not supported; use a data field or a template function
```

Never emit `{{ Error malformed each: ... }}` into the output as upstream does.

### 5.6 What belongs here vs. in a consumer

The fork is a **compiler**: Pug source + a template name + a caller-supplied
`fs.FS` in; `html/template` source + source-mapped errors out. It knows
nothing about a consumer framework, HTTP, request state, themes, assets, or Lua
data files.

| Concern | This repo | Consumer (e.g. `hex/view`) |
|---|---|---|
| Pug lexer/parser/AST | yes | |
| Pug semantics: tags, attrs, text, comments, doctype | yes | |
| `if`/`unless`/`case`, `each`/`else`, mixins/blocks | yes | |
| `include`, `extends`, `block`, `append`, `prepend` | yes | |
| Scope/binding pass (`$` vars, mixin args, nesting) | yes | |
| Expression translation (Go expressions -> template helpers) | yes | supplies app funcs |
| Runtime helper funcs (e.g. `jade.RuntimeFuncMap`) | yes | merges them |
| Emit `html/template` source | yes | parses/executes it |
| FS-relative include/extends resolution | yes, over a given `fs.FS` | supplies the FS/overlay |
| Source-mapped compiler diagnostics | yes | adds template/request context |
| HTMX/Alpine/Tailwind attribute preservation | yes, parser tests | integration tests |
| Template set discovery/naming/`Render`/`Partial` | | yes |
| Go `FuncMap` registration and merging | | yes |
| Template data/view models from handlers | | yes |
| Lua/Teal/Fennel data-file discovery/execution | | yes |
| Functions → funcs, variables → template data | | yes |
| Lua capabilities, state pooling, sandbox policy | | yes |
| Caching, reload, live reload | | yes |
| Asset/theme/i18n/site funcs | | yes |
| HTML escaping | | `html/template` |
| Path/permission/HTTP security | | `hex/web` |
| Code generation | no | no |

Two consequences worth keeping straight:

- The compiler does not need to know where `button_class` or `brand` comes
  from. `button_class(...)` is emitted as a function call and `brand` as a
  data field. The consumer decides which data file supplied them and how they
  merge.
- A consumer adapter is thin: bind the compiler to the FS/root, merge
  `jade.RuntimeFuncMap`, expose `Preprocess`. No Pug parsing lives in the
  consumer.

### 5.7 Package layout

The root `jade` package is a thin public facade; all compilation machinery
lives in focused internal packages with an acyclic dependency graph:

```text
internal/syntax   (tokens, positions; stdlib only)
  ├── internal/lexer
  └── internal/ast
internal/expr     (Go-expression translator; stdlib only)
internal/runtime  (template runtime helpers; stdlib only)

internal/ast + internal/expr + internal/lexer + internal/syntax
  └── internal/bind

internal/ast + internal/lexer + internal/syntax
  └── internal/parser
        └── internal/loader (adds internal/ast, internal/syntax, fs.FS)

internal/ast + internal/runtime + internal/syntax
  └── internal/emit

internal/compile (orchestration; goldmark for :markdown)
  ├── internal/ast, internal/bind, internal/emit, internal/loader,
  ├── internal/parser, internal/runtime, internal/syntax
  └── consumed by root package jade (plus internal/runtime)
```

Constraints enforced by `architecture_test.go`:

- `internal/ast` has no emitter, runtime, filesystem (`io/fs`, `os`,
  `path/filepath`, `net/http`) or public `jade` dependency.
- No internal package imports the public `jade` package; third-party imports
  are limited to goldmark in `internal/compile`.
- Each compile receives explicit, immutable configuration (format tokens,
  HTML/XML output mode, tab size, directory, filters, filesystem). There are
  no mutable global compiler configuration values or emission state;
  `config.go` and the undocumented upstream exports (`Config`,
  `ReplaseTokens`, `UseGoFilter`, `TabSize`, `ReadFunc`) are deleted rather
  than shimmed.
- Internal packages use no `jade_` file prefix, and generated stringers live
  beside the types they stringify (`internal/ast/node_string.go`,
  `internal/syntax/token_string.go`).

---

## 6. Phases and acceptance criteria

### Phase 0 — Fork hygiene (TASK-1; hex TASK-114 cross-reference)

**Status: complete.** The fork is initialized in commit `c84a879`.

- Renamed the module to `github.com/jordanbrauer/jade`; package stays `jade`.
- Pinned the Go directive to `1.26.11`, matching hex.
- Added CI: gofmt, vet, build, and `go test -race`.
- Replaced the README with the honest fork scope, non-goals, and status.
- Preserved the upstream LICENSE and provenance.
- Initialized the fork backlog with milestones, decisions, and compiler tasks.
- Retired `cmd/jade` and its Go-codegen fixtures from the supported build;
  removed `golang.org/x/tools`.
- Made no hex repository changes.

**Completed:** `go build ./...`, `go test ./...`, and CI are green; the README
and backlog state what this fork is; no codegen path is advertised.

### Phase 1 — The v1 compiler

- Keep/refactor the lexer and parser; replace the emitter and add the scope
  pass.
- Fix `each`, nested `each`, `each ... else`, `if`/`else if` inside `each`,
  mixin arguments, `case`, and attribute expressions.
- Add FS-aware includes and `extends`/`block` composition.
- Add executable tests:
  - compile → `template.New(...).Parse(...)` → `Execute` with fixture data.
  - assert both output and parse success. A golden-text test alone is not
    enough.
- Port the upstream `testdata/v1` and `testdata/v2` fixtures, updating the
  expected `.tpl` output to valid `html/template` source.
- Add targeted fixtures for:
  - nested loops with `$` variables
  - loops inside `if`/`else`
  - mixins with args and blocks
  - includes and inheritance
  - attributes with expressions and boolean attributes
  - `script.`/`style.` pass-through
  - unsupported JS diagnostics
- Add fuzz tests for the parser/compiler: no panics, no invalid output on
  arbitrary input.
- Add escaping tests for text, attribute, URL, script, and style contexts.

**Done when:** a loop-bearing theme fixture compiles and renders correctly
through `hex/view`, and unsupported constructs produce actionable errors.

### Phase 2 — consumer adoption (hex TASK-61, tracked in hex)

This phase is tracked in the consumer repository, not in this fork backlog.

- Swap `hex/go.mod` and `hex/view/jade/jade.go` to
  `github.com/jordanbrauer/jade`; record the dependency justification.
- Keep `viewjade.Preprocess` compatible, and add the FS-aware compiler path.
- Add a loop-bearing `.pug` theme test in `hex/site/render` (`.jade` alias covered too).
- Convert a real theme (docs/wiki and examples/wiki, or the agreed subset) to
  Jade with `extends`/`block` replacing `{{ define }}` partials, keeping the
  same view models.
- Update decision-9's “default theme stays html/template” clause only if the
  conversion is proven and the owner agrees. Otherwise leave the default as
  `gohtml` and treat Jade as opt-in.
- Update the wrapped-libraries reference and docs.

**Done when:** hex builds and tests green with the fork; the theme fixture
round-trips; no default theme is converted without a passing loop test.

### Phase 3 — Go expression language (TASK-8 + TASK-21, implemented)

The compiler has one expression language that makes templates feel Pug-like
without JavaScript. It landed in TASK-8 and became the only expression model
in TASK-21 (decision-18).

- Go-expression parser/translator in the fork, using
  `go/parser.ParseExpr` as Amber does.
- Bare identifiers resolve to the data root; `$name` stays a template
  variable, so the model is unambiguous.
- Operators translate to helper funcs: `+ - * / %`, comparisons, `&& || !`,
  unary `+ -`, parentheses, and a simple ternary.
- Selectors and calls work. Index/slice (`items[0]`, `user["name"]`) translate
  through `index`/`slice`; anything outside the subset is a diagnostic, never
  silently wrong output.
- The helper funcs are the documented `jade.RuntimeFuncMap()` set.
- Expression failures are source-located and non-panicking from the caller's
  perspective.
- Amber's translator is a reference; its parser, global `FuncMap` and
  panic-based error path are not copied.
- Execution tests cover arithmetic, comparisons, boolean logic, ternary,
  selectors, calls, index/slice, interpolation, attributes, control flow,
  includes/extends, trusted output, and failure cases.
- There is no alternative expression mode or consumer selection; the rules are
  documented in `docs/compiler-api.md`.

**Done when:** a page with arithmetic, comparisons, boolean logic, selectors,
calls, index/slice and a ternary compiles and renders correctly, and every
unsupported expression fails with a source-located diagnostic.

### Phase 4 — Lua capability bridge (L1)

This is a hex-side package, not a jade compiler change. Keep Go template
expressions; expose Lua functions as template funcs.

- Add a small adapter (working name: `hex/view/lua` or `hex/lua/template`)
  that turns selected Lua functions into `template.FuncMap`.
- Go → Lua arguments via `hex/lua/conv`.
- Lua → Go returns via the `(value, err)` convention (decision-18).
- Support returning `template.HTML` for explicitly trusted output.
- Error propagation with the Lua function name and template location.
- Add the data-file binding described in §8.1: sibling
  `data.lua`/`.tl`/`.fnl`, top-level globals, functions as funcs, variables as
  data. Start with the direct implementation; add compiled-chunk caching and
  state pooling as later performance work.
- Tests: success, error, type conversion, trusted HTML, request/actor context,
  data-file discovery, and variable/function binding.

**Done when:** an app can write `p= formatDate .Order.CreatedAt` where
`formatDate` is Lua, without changing the jade compiler.

### Phase 5 — Lua expressions under `html/template` (L2, exploratory)

Only if L1 is insufficient. Keep Go template structure (range/if), replace
expression evaluation with Lua calls.

- Emit calls like `{{ __expr_3 . }}` from the Lua expression backend.
- Precompile each expression once; pool Lua states per render.
- Start with buffered expressions and attribute expressions only.
- Define Lua truthiness, property access, table/array mapping, and error
  locations explicitly.
- Benchmark against the current Go expression path before deciding whether it
  is worth it.

**Done when:** a decision is recorded — adopt, defer, or reject — with
benchmarks and an escaping/error-handling report.

### Phase 6 — Lua render engine (L3, future)

Only if the product wants Lua to own control flow (`while`, arbitrary loops,
functions) and is willing to own a second renderer. m-7 TASK-22 owns Lua-backed
`while` loops (decision-19); TASK-13 owns unbuffered `-` statement blocks.

- Compile Pug → Lua chunk. Example shape:

  ```lua
  html.tag("a", { href = page.url }, function()
    html.text(page.label)
  end)
  ```

- Go provides a restricted `html` writer module: `tag`, `text`, `attr`, `raw`,
  `js`, `css`, etc. Go owns HTML construction and escaping; Lua owns logic.
- Reuse `html/template`'s public escapers where possible
  (`HTMLEscapeString`, `JSEscapeString`, `URLQueryEscaper`) and implement the
  missing URL/CSS rules. `html/template`'s contextual auto-escaper is not a
  public API, so the writer must make context decisions explicitly from the
  Pug AST (tag name, attribute name, script/style context).
- Restricted Lua environment: no `os`, `io`, `require`, `debug`, or `load`;
  only the writer, data, and explicitly registered capabilities.
- Per-render timeout via `LState.SetContext` (gopher-lua checks the context
  every VM instruction). Do not use `SetMx` for memory limits; it calls
  `os.Exit` on the limit.
- Compile once, cache the Lua chunk, pool `*LState`s, and benchmark against
  `html/template`.
- Generate readable Lua with line markers so runtime errors map back to Pug
  lines.
- `hex/view` needs a renderer interface (Render/Partial/Lookup) so the
  `html/template` engine and the Lua engine can coexist. `site/render`
  currently depends on `*view.Engine` and would need to generalise.
- XSS corpus and mutation tests are mandatory before this is offered as an
  option.

**Done when:** a spike proves or disproves the performance, escaping, and
ergonomics story, and a decision is recorded. It does not become the default
without that evidence.

---

## 7. Testing strategy

| Layer | What it proves |
|---|---|
| Lexer/parser unit tests | tokenization, indentation, attributes, includes |
| AST/scope tests | `each` variable binding, nested scopes, mixin args, shadowing |
| Golden tests | Pug → `html/template` text, updated to valid output |
| Execution tests | emitted source parses and renders with fixture data |
| Escaping tests | text, attribute, URL, JS, CSS; trusted vs untrusted values |
| Expression tests | arithmetic, comparisons, boolean logic, ternary, selectors/calls, index/slice, Go semantics |
| Frontend attribute tests | HTMX/Alpine/Tailwind names and values survive parsing and rendering |
| Amber parity tests | translation cases that overlap with Amber produce equivalent HTML |
| Integration tests | `hex/view/jade`, `hex/site/render`, a loop-bearing theme |
| Fuzz tests | no panic/invalid output on arbitrary input |
| Diagnostics tests | unsupported JS/while and malformed or non-map `&attributes` fail with file:line |

The golden tests are necessary but not sufficient. Every supported feature
must have an execution test. That is the direct lesson from upstream: text
that “looks right” can be unparseable.

---

## 8. Future direction: Lua

The long-term idea discussed was replacing Go template expressions with Lua.
That is coherent if we treat Lua as the template scripting language — the way
Blade uses PHP, ERB uses Ruby, and HEEx uses Elixir. It is not a small
extension of the current expression path, so it is staged:

The Go expression language is **not** a Lua level. It keeps `html/template`
and Go semantics, but improves expression ergonomics.

| Level | What Lua owns | Renderer | Escaping | Status |
|---|---|---|---|---|
| **L0** | nothing | `html/template` | `html/template` | now |
| **L1** | template funcs only | `html/template` | `html/template` | after L0, hex-side |
| **L2** | expressions | `html/template` structure | `html/template` | exploratory |
| **L3** | expressions + control flow + mixins | Go HTML writer | Go writer with explicit contexts | future spike |

### 8.1 Data files next to templates (L1, proposed)

Algernon's best DX trick is `data.lua`: a file next to a template that runs at
load time and exposes its globals to the template. We want the same model for
Lua, Teal, and Fennel.

- Recognise `data.lua`, `data.tl`, or `data.fnl` next to a template, with a
  root-level fallback.
- Execute the file and export all globals it defines, like Algernon. Skip Lua
  stdlib tables and internal helpers.
- Functions become template functions. Variables become template data. Do not
  wrap variables as zero-arg functions: Go's `FuncMap` is for functions only.
- A template can then use `button_class($variant, $size)` and `brand` (which
  resolves to `.brand`) naturally.
- Start with the direct implementation: load the data file and bind its
  globals. Caching compiled chunks and pooling Lua states are later
  performance work, not prerequisites for correctness.
- Data files are app-owned, trusted code. The template environment should not
  automatically expose OS/IO/database capabilities; that is a separate
  capability decision.

The target is sibling data files, Algernon-style. `hex/view` parses one
template set across directories, so making per-directory data files bind
cleanly may need a seam elsewhere. That is an integration detail, not a reason
to change the model.

### 8.2 Performance model (proposed)

The runtime is not a chain of interpreters. Pug parsing, scope binding,
expression translation, include/extends composition, data-file execution, and
Teal/Fennel compilation all happen at boot or theme reload. Per request, the
runtime is basically `html/template.Execute` plus whatever Go/Lua functions
the template calls.

| Work | When it runs | Production expectation |
|---|---|---|
| Pug lex/parse/AST/scope | template load | once per template/theme |
| Expression translation | template load | once per template/theme |
| includes/extends/mixins | template load | once per template/theme |
| data file execution | template load/reload | once, then cache exported globals |
| Teal/Fennel compile | template load/reload | once, then cache the chunk |
| `html/template.Execute` | request | normal render cost |
| Go template funcs | request | normal Go cost |
| Lua function calls | request | only where used; pool states |

What is genuinely optional, and what is not:

- **Template compilation per request is not acceptable.** `hex/view` already
  parses once; live reload rebuilds and swaps the engine.
- **Executing a data file per render is not acceptable** in production. Run it
  at boot/reload, cache its exported globals, and reuse them.
- **Creating a new `*lua.LState` per function call** is correct but expensive.
  It is acceptable for a first prototype, not for a hot request path.
- **Sharing one Lua state across requests is unsafe.** gopher-lua states are
  not goroutine-safe. The practical options are a state pool or a mutex;
  a mutex serialises Lua calls, so a pool is the production answer.
- **Pooling is a production-readiness gate, not a correctness prerequisite.**
  If Lua funcs are not on the request path yet, or the app is a static site
  build or low-traffic dev server, it can wait. Once Lua funcs are used per
  request under concurrency, it must land before production.
- **Caching compiled Lua chunks** is mostly a reload-time optimisation; it is
  cheap to add and avoids recompiling unchanged data files.
- **Expression helper funcs** are compile-time output but run per render.
  They use reflection and allocations; measure representative pages. If a hot
  loop calls them heavily, precompute in Go.

The only likely performance surprises are misuse of the Lua VM, doing compile
work per request, or calling Lua for trivial formatting inside large loops.
Go and `html/template` will not be the problem.

The L3 reframing matters: it is **not** “a Lua API for `html/template`.”
`html/template`'s contextual escaper is internal and not designed to be
driven from Lua. L3 is “Pug → Lua → Go HTML writer.” Go still runs; Lua is the
scripting layer; the writer centralises output and escaping.

If L3 is pursued, the Go HTML writer is the security-critical component. It
must be treated like a mini templating engine: explicit contexts, an XSS test
corpus, URL scheme filtering, CSS/JS escaping rules, and a clear `raw` escape
hatch. That is the price of getting Lua `while` and full Lua expressions.

Do not build L2/L3 before L1. The Go expression language is part of the Go
path. Keep the AST/backend seam from §5.2 so L2/L3 remain options, not
rewrites.

---

## 9. Non-goals

- Full Pug 3 compatibility.
- Amber syntax compatibility or replacing this fork with Amber.
- A JavaScript interpreter or JS semantics for expressions.
- Server-side execution of Alpine/HTMX scripts or Tailwind class computation.
- Go code generation (`cmd/jade` mode).
- A client-side Pug compiler.
- Replacing `html/template` as hex's default engine.
- Runtime template reload or per-request parsing. `hex/view` parses once;
  theme/site reload rebuilds the engine.
- Reactive template state. Server state is authoritative; live updates are
  HTMX/SSE/actor work, not template features.

---

## 10. Open questions

Deferred Pug feature questions were evaluated under m-6; the remaining Lua
L2/L3 work, including `while` and unbuffered code, is tracked in m-7 TASK-13 and
TASK-22. This list is limited to decisions that still affect the supported v1
compiler.

1. **Theme overlays:** how do includes across overlaid theme layers resolve,
   and what is the documented precedence when a base and brand layer both
   provide a file?
2. **Upstream:** do we accept best-effort cherry-picks, or freeze at
   `2a11849` and track everything ourselves?
3. **Default theme:** does TASK-61 convert docs/wiki, examples/wiki, or both,
   and does decision-9's “default stays html/template” clause get superseded
   or merely amended?
4. **Lua expression model (L2/L3):** property access, truthiness, table/array mapping,
   error locations, and whether authors write Lua or a Pug-like Lua subset.
5. **Third-party themes:** if templates become Lua programs, are external
   themes in scope? If so, sandboxing (decision-6/TASK-86) becomes a
   prerequisite.
6. **Frontend edge cases:** which real HTMX/Alpine/Tailwind attribute/value
   forms must the lexer accept before hex adoption is allowed? The fixture
   in §4.6 is the minimum.
7. **Data-file lookup:** how sibling, parent, and root data files combine,
   and how theme overlays merge their globals.
8. **Data vs handler data:** how data-file variables merge with the view
   model supplied by the handler, and which side wins on collision.
9. **Teal/Fennel selection:** one data file per directory, or a defined
   precedence when more than one exists.

---

## 11. Risks

- **Escaping:** the compiler inherits `html/template`'s safety. L3 does not;
  its Go writer is security-critical and needs an XSS corpus.
- **Trusted output:** `!{}` and `!=` call `safeHTML` and bypass HTML text
  escaping by design (decision-14). Reviewers must treat those forms as
  trusted app code; attribute and script/style contexts remain
  context-escaped, but the text-context marker is deliberate.
- **Expression translation:** nested loops, mixins and expression rewriting are
  where subtle bugs live. Execution tests are mandatory.
- **Filesystem resolution:** includes/extends across `embed.FS` and theme
  overlays can become ambiguous. Define precedence before implementing.
- **Upstream abandonment:** Joker/jade is effectively unmaintained. The fork
  must own its test suite and Pug inventory.
- **User expectations:** “Pug” implies JS expressions to many authors. The
  README, diagnostics, and docs must say “Pug-shaped, Go expressions” loudly.
- **Amber drift:** Amber is unmaintained and not Pug. Borrowing its ideas is
  safe; depending on it or assuming its syntax is not. Keep it a reference.
- **Data-file globals:** exporting all globals is ergonomic but implicit.
  Document the directory contract and define variable/function precedence so
  collisions are predictable.
- **MVP vs production readiness:** direct data-file binding is fine for the
  first working version, but data-file caching and Lua state pooling become
  production gates once Lua functions are on the request path. Do not confuse
  “can work without it” with “safe to ship without it.”
- **Expression semantics:** expression translation reintroduces type/coercion
  questions. It must use Go semantics, not JavaScript semantics, and must fail
  loudly on unsupported expressions.
- **Client attribute parsing:** Alpine (`@click`, `:class`, `x-on:`), HTMX
  (`hx-on::`), and Tailwind arbitrary values can break a naive attribute
  lexer. Test them before hex adoption.
- **Lua temptation:** L3 is powerful but expensive. Do not let it block the
  loop fix, the expression language, and hex adoption.
- **Test migration:** upstream `.tpl` fixtures encode broken output. Updating
  them is part of the work, not a regression.

---

## 12. References

### In this fork

- [`docs/decision-map.md`](docs/decision-map.md) — fork decision IDs, PLAN
  mapping, statuses and grooming questions.
- [`docs/compiler-api.md`](docs/compiler-api.md) — public compiler API, error
  behavior, include policy and the compiler-only boundary.
- `README.md` — fork scope, status, usage, and non-goals.
- `internal/syntax`, `internal/lexer`, `internal/ast`, `internal/expr`,
  `internal/bind`, `internal/parser`, `internal/loader`, `internal/runtime`,
  `internal/emit`, `internal/compile` — compiler pipeline packages; root
  `jade` is the public facade. `architecture_test.go` enforces their import
  boundaries.
- `testdata/v1`, `testdata/v2` — upstream fixtures, including the broken
  `each`/conditionals output. The codegen-specific filter fixtures were
  retired with `cmd/jade`.
- `cmd/jade` — retired in Phase 0; the Go-codegen mode and its fixtures are no
  longer in the supported tree.

### In hex

- `hex/backlog/tasks/task-114` — fork initialization.
- `hex/backlog/tasks/task-61` — adoption.
- `hex/backlog/tasks/task-85` — generator option icebox.
- `hex/backlog/decisions/decision-9` — theme rendering through `hex/view`.
- `hex/backlog/decisions/decision-11` — frontend is generator scaffolding.
- `hex/backlog/decisions/decision-6` — Lua trust/sandboxing posture.
- `hex/backlog/decisions/decision-20` — actors direction.
- `hex/view/view.go` — `Preprocessor`, `WithFuncs`, `Render`, `Partial`.
- `hex/view/jade/jade.go` — current adapter.
- `hex/site/render/render.go` — theme template loading.
- `hex/site/theme/theme.go` — theme contract and overlays.
- `hex/backlog/docs/designs/doc-10 - Frontend-and-docs-artifact-pipeline.md` —
  hex-side frontend/docs artifact plan.

### Upstream and reference implementations

- Joker/jade: <https://github.com/Joker/jade>
- Amber: <https://github.com/eknkc/amber> — MIT, last commit 2017; reference
  for the expression translator and compile-to-`html/template` model.
- Pug.go: <https://github.com/eknkc/pug> — the author's direct Pug port;
  abandoned (2018) and described upstream as “somewhat hacky.” Not a base.
- Algernon: <https://github.com/xyproto/algernon> — production user of Amber,
  Pongo2, and `data.lua` template functions; reference for DX and middleware
  ordering, not for sandboxing.
- Pug language reference: <https://pugjs.org/language/>
- Pug iteration: <https://pugjs.org/language/iteration.html>
- Pug code: <https://pugjs.org/language/code.html>
- Pug inheritance: <https://pugjs.org/language/inheritance.html>
