# Compiler API

**Status:** standalone compiler; the public surface below is implemented and
covered by tests. This document is not an ADR and does not replace the consumer's
own decisions.

`jade` is a standalone Pug-shaped compiler for Go. It turns template source into
`html/template` source. It does not import a web framework, own template sets,
serve HTTP, load data files, or execute JavaScript.

```text
Pug-shaped source  ->  html/template source  ->  HTML
```

## Public surface

### Package-level entry points

```go
func Parse(fname string, text []byte) (string, error)

// Preprocess is equivalent to Parse and has the shape a view engine's
// preprocessor hook expects.
func Preprocess(name string, source []byte) (string, error)

// ParseDialect compiles one source string with an explicitly selected
// expression dialect. Parse is ParseDialect(name, source, DialectA).
func ParseDialect(name string, source []byte, dialect Dialect) (string, error)

// SafeHTML marks a value as trusted HTML for Pug's unescaped output forms
// (!{expr} and != expr); it returns template.HTML (decision-14).
func SafeHTML(v any) template.HTML

// RuntimeFuncMap returns the compiler helpers emitted source relies on. It
// includes safeHTML (needed by A templates that use !{} or !=) and the dialect
// B helpers (add, sub, mul, div, mod, neg, pos, ternary), as a fresh
// template.FuncMap for the caller to merge with app funcs before parsing
// emitted source.
func RuntimeFuncMap() template.FuncMap
```

The preprocessor shape is:

```go
type Preprocessor func(name string, source []byte) (string, error)
```

`Preprocess` and `Parse` read includes/extends through the OS filesystem via
`ReadFunc`. Callers with an `embed.FS`, `os.DirFS`, or merged filesystem should
build a `Compiler` and bind its `Preprocess` method instead.

### FS-aware compiler

```go
// Option configures a Compiler.
type Option func(*Compiler)

// New builds an FS-aware compiler.
func New(fsys fs.FS, opts ...Option) *Compiler

// WithDir scopes template names and include resolution to a subtree of fsys.
func WithDir(dir string) Option

// WithDialect selects DialectA (default) or DialectB. B is never inferred.
func WithDialect(dialect Dialect) Option

// Compile compiles one template, resolving includes/extends through fsys.
func (c *Compiler) Compile(name string, source []byte) (string, error)

// Preprocess is the Preprocessor-compatible method.
func (c *Compiler) Preprocess(name string, source []byte) (string, error)
```

Requirements:

- `Compile` and `Preprocess` return valid `html/template` source or an error.
- A nil `fsys` falls back to the OS filesystem, matching the package-level
  `Parse`/`Preprocess` entry points.
- Compile errors are `*jade.Error` values (`Name`, `Line`, `Col`, `Msg`, and an
  optional `Err` cause) so callers can report or map them without parsing the
  message text. A failed compile returns no source, on the package-level and
  compiler paths alike.
- Generated-template parse/execute errors are mapped back to the originating
  Pug file and line where the emitted source retains a source map; unmapped
  positions are reported honestly. The compiler does not build a line map yet,
  so adapter-side mapping of `html/template` errors is still future work
  (decision-13).
- The compiler never panics on malformed input and never writes diagnostics
  into the rendered output.
- `New` resolves includes/extends relative to the calling template's path over
  the supplied `fs.FS`; the caller controls overlays. `WithDir` scopes names
  and resolution to a subtree; diagnostics report resolved paths inside the
  filesystem.
- `New` replaces the old upstream `New(name string) *tree` constructor, which
  was never a documented API. `Parse` remains the standalone entry point.
- The optional B dialect is selected explicitly; A-mode output is unchanged
  when B is off. `DialectA` is the zero value and the only dialect the
  package-level `Parse`/`Preprocess` use; `New` without `WithDialect` uses A.
  A `Dialect` value the compiler does not implement is a `*jade.Error`, never a
  silent fallback to A.
- `RuntimeFuncMap` is required when emitted source uses compiler helpers:
  merge it with app funcs before parsing the emitted template. A consumer may
  deliberately override a helper name; the compiler does not mutate a shared
  map.

## Expression dialects

```go
type Dialect int

const (
	DialectA Dialect = iota // default: Go template actions
	DialectB                // optional Go-expression subset
)
```

### A (default)

Go template actions:

```pug
h1= .Title
if .User.Anonymous
  p Welcome, guest
each val, key in .Items
  li(data-key=key)= val
```

`#{}` / `=` stay contextually escaped by `html/template`. The supported Pug
subset and deferred constructs are in [`PLAN.md`](../PLAN.md) §4.4.

### B (explicit)

B is an optional Go-expression front end translated to template funcs. It is
not JavaScript. Bare identifiers resolve to the data root, `$name` remains a
template variable, and operators translate to helpers. It supports arithmetic
(`+ - * / %`), comparisons, boolean logic, unary operators, parentheses,
selectors, calls, a simple ternary, and bracket access through `index`/`slice`.
Closures, statements, JavaScript semantics, and other unsupported expressions
are source-located diagnostics. See [`dialect-b.md`](dialect-b.md).

Select B with `jade.ParseDialect(..., jade.DialectB)` or
`jade.New(fsys, jade.WithDialect(jade.DialectB))`.

## `case` / `when` / `default`

`case` is a server-side switch, not JavaScript. It compiles to an equality
chain over one captured value and `html/template` selects the branch when the
template executes:

```pug
case .Status
  when 'draft'
    p Draft
  when 'live'
    p Live
  default
    p Other
```

```html
{{ $__case1 := .Status }}{{ if eq $__case1 ("draft") }}<p>Draft</p>
{{ else if eq $__case1 ("live") }}<p>Live</p>{{ else }}<p>Other</p>{{ end }}
```

Semantics:

- The case expression is evaluated **once** (the template-variable capture),
  not once per branch.
- String, int and bool case values are the documented shapes; any Go-comparable
  value of the same type as the case expression works. Comparisons use
  `html/template`'s `eq` built-in, so they are Go equality: no JavaScript
  fallthrough, no `==` coercion of `1` to `"1"`, and no truthiness shortcut.
  Only the first matching branch renders; a case needs no `break`.
- `default` is optional, exactly as in Pug. A case without a default renders
  nothing when no `when` matches; it does not fall through to surrounding
  markup.
- `when` values are expressions in the active dialect: Go template operands in
  A (single-quoted values are Pug strings), the Go-expression subset in B. They
  resolve `each` and mixin variables through the binding pass, and a nested
  `case` inherits the enclosing scope. As everywhere in dialect A, a case head
  or `when` value is emitted as a template action and is not syntax-checked by
  the compiler: a malformed A expression (`when 1 2`) is rejected by
  `html/template` when it parses the emitted source, not at compile time.
- Because the case expression is untyped at compile time, equality is checked
  when the template executes: a case value that is not comparable with a `when`
  value (for example a slice, or an `int` against a string) is an
  `html/template` execution error (`incompatible types for comparison`), never a
  silent match or a wrong branch.
- A case needs at least one `when` branch. Malformed shapes - a `when`/`default`
  that is not a direct child of a case, a case with no `when`, a body that is not
  a branch, a comment between branches, a missing `when` value, several values
  in one `when` (`when 1, 2`), a duplicate `default`, or a `when` after
  `default` - are source-located `*jade.Error` diagnostics with no emitted
  source.
- The generated variable name (`$__case1`, `$__case2`, ...) is reserved: the
  compiler avoids loop and mixin bindings that are already visible, but an
  author variable spelled like one of those names can still be shadowed.
- No runtime helper is needed: `case` works with stdlib `html/template` alone,
  even when `safeHTML` is not registered.

The matrix row is proven by `testdata/matrix/case.pug` (executed by
`jade_matrix_test.go`) and `jade_case_test.go`.

## Mixin blocks

A mixin definition may contain a bare `block`, which is the position where the
caller's indented content renders. The block is resolved on the server, per
call, so one definition can be expanded with different content or with none:

```pug
mixin article(title)
  article.article
    h1= title
    if block
      block
    else
      p.empty No content provided

+article('Hello world')
  p This is my amazing article.
```

```html
<article class="article"><h1>Hello world</h1><p>This is my amazing article.</p></article>
```

Semantics:

- Caller content renders exactly at the placeholder, in the mixin's emitted
  order. A definition may reference `block` more than once; the content renders
  at each placeholder.
- `if block` and `unless block` are presence tests, and presence is static for
  each call. They are folded at compile time: only the selected branch is
  emitted, with a plain `else` as the alternative. No template action on an
  undefined `block` function and no JavaScript is generated. An `else if` chain
  after an absent block, and `else if block` itself, are source-located
  diagnostics. A `block` name that is a real binding - a loop variable or a mixin
  parameter in that scope - keeps its ordinary meaning, so `if block` there is an
  emitted runtime condition rather than a presence fold.
- Blocks nest. A mixin call inside caller block content keeps its own block, and
  a mixin can forward its block to a nested mixin (`+panel(title)` followed by
  `block`) to any depth.
- A placeholder inside `each`, `if`/`unless`, `case`, or a tag renders the caller
  content at that position, so it repeats per iteration or renders only in a
  taken branch. Caller block content may itself contain any supported construct.
- A mixin without a `block` ignores caller indented content, as Pug does; its
  output is unchanged from a call without content. Mixins that are never given
  a block keep their previous emission and rendering.
- Caller block content is bound in the caller's scope, not the mixin's parameter
  scope: a caller variable and a mixin parameter of the same name stay distinct
  template variables, so the parameter cannot capture a caller reference and
  does not leak into later caller content. Declarations made *inside* the block
  (a nested mixin's parameters) also avoid the enclosing mixin's parameter
  variables, so an inlined block cannot shadow a parameter the rest of the body
  still uses. Like any Pug expression, the block content follows the selected
  dialect (A or B).
- Bare `block` is only the mixin placeholder inside a mixin definition. Outside
  one it is a diagnostic (a template-inheritance block needs a name), as are a
  `block` presence test outside a mixin, a bare `block` operand inside a mixin
  definition (`= block`, `div(title=block)`, `each x in block`, `case block`,
  `when block`, `+inner(block)`), a named template-inheritance block declared
  inside a mixin definition, `else if block`, and the `else if` shape above.
  Every malformed use inside a mixin definition or its block content is a
  source-located `*jade.Error` with no emitted source. Dialect B is the
  exception the other way: there a bare `block` operand is an ordinary data
  identifier (`= block` reads `.block`), because B maps bare identifiers to the
  data root; only `if block` / `unless block` keep their presence meaning, and
  only when `block` is not a declared binding. A `block` operand in a template-level
  (non-mixin) dialect A expression is ordinary expression text, like any other
  identifier, and is left for `html/template` to resolve (for example a
  consumer-registered function named `block`).

The matrix row is proven by `testdata/matrix/mixin-block.pug` (executed by
`jade_matrix_test.go`) plus `jade_mixin_block_test.go`; no runtime helper and no
JavaScript is involved. The legacy `ReplaseTokens.CodeMixBlock` and
`MixinVarBlock*` slots are retained for API compatibility but no longer affect
emission.

## Trusted output (decision-14)

Escaping stays `html/template`'s job. `#{expr}` and `= expr` keep contextual
escaping; the unescaped forms are an explicit escape hatch:

- `!{expr}` and `!= expr` compile to `{{ safeHTML (...) }}`; `jade.SafeHTML`
  marks the value as `template.HTML`, so HTML text is rendered as markup. Plain
  strings and `template.HTML` values both work.
- `template.JS` values stay accepted by `#{}`/`=` because html/template honours
  the type in its context. In a `script`/`style` context `safeHTML` is an
  HTML-text marker, so html/template JS/CSS-escapes it; for trusted script data
  keep `template.JS` and use `#{}`.
- Unescaped attribute values use the same marker but stay restricted:
  html/template still applies its attribute-context escaper, so a dynamic value
  cannot inject live markup. A quoted attribute literal with `!=` is
  author-written static text and is emitted as written. Repeated attributes
  merge with a space, and an explicit `!=` fragment marks the merged value
  trusted. The compiler never evaluates client JavaScript.
- A quoted attribute value containing `#{...}` or `!{...}` is attribute-value
  interpolation, which is deferred to m-6 TASK-19 and is a source-located
  diagnostic. Other quoted values remain opaque client-side text; a backtick
  value keeps `#{...}`/`!{...}` literal when those characters are intended.
- `safeHTML` is part of `RuntimeFuncMap`; a consumer that renders source using
  `!{}` or `!=` must merge it.

## Frontend attribute preservation (decision-15)

HTMX, Alpine, and Tailwind attribute names and values are client-side syntax.
The compiler passes them through and never evaluates client JavaScript:

- every attribute name is emitted as written, including `hx-*`, `x-*`,
  `@click`, `:class`, `x-on:...`, and `hx-on::...`;
- Tailwind arbitrary values keep their brackets, parentheses, colons, and
  quotes;
- a quoted value is one value: quotes, braces, brackets, parentheses, and
  colons inside it do not split or end it. A backslash escapes the delimiter
  quote and is decoded again, because HTML has no backslash escapes; only the
  delimiter is decoded, so a backslash before the other quote character
  survives for client-side JavaScript. A quoted value cannot end in a lone
  backslash: it escapes the closing quote and is reported as an unterminated
  attribute list;
- HTML entity encoding is the only transformation of a single- or
  double-quoted value, so the browser decodes the exact value the template
  author wrote. The `!=` form is emitted without it;
- such a value is emitted as attribute text, not converted into a
  `{{ print ... }}` action, so client expressions are never parsed, translated,
  or evaluated by the compiler. As everywhere in dialect A, the emitted text is
  template source: a value that literally contains `{{ ... }}` is a template
  action;
- a quoted value containing `#{...}` or `!{...}` is attribute-value
  interpolation, deferred to m-6 TASK-19 and diagnosed;
- `testdata/frontend/interop.pug` is the executable fixture.
  `jade_frontend_test.go` compiles it, parses the emitted source, renders it,
  and asserts every attribute name and decoded value.

## Includes and extends

Include resolution is implemented over `io/fs`:

- paths resolve relative to the including template;
- an extensionless `include`/`extends` resolves to `<path>.pug` first, then
  `<path>.jade` (decision-12);
- `.js`, `.css`, `.tpl`, and `.md` includes are inlined verbatim; other
  extensions are rejected with a diagnostic;
- filters are not supported in v1; `:go` is retired with codegen, and other
  filters (including `:markdown`) are diagnosed;
- missing files, include cycles, and `extends` cycles are source-located
  diagnostics. A missing file's `Err` wraps the underlying `fs` error (for
  example `fs.ErrNotExist`); a cycle diagnostic names the resolved path chain;
- `extends`/`block`/`append`/`prepend` compose at compile time and emit valid
  `html/template` source.

Every `.pug`/`.jade` file is an ordinary template: there is no page or include
marker. The caller decides which compiled template to render (decision-11).
Layouts and partials are conventions, not compiler metadata.

## Test coverage

The public surface is exercised through the package's exported API in
[`jade_api_test.go`](../jade_api_test.go) and the executable fixture suite:

- `TestPublicAPIParseAndPreprocess` — `Parse`/`Preprocess` equivalence,
  execution, and OS-filesystem include resolution;
- `TestPublicAPIParseDialect` — A/B selection, `RuntimeFuncMap` execution and
  unknown-dialect diagnostics;
- `TestPublicAPISafeHTML` — the marker, the `RuntimeFuncMap` helper and the
  escaped/unescaped boundary;
- `TestPublicAPICompiler` — `New`, `WithDir`, `WithDialect`, `Compile`, `.pug`
  includes and raw includes;
- `TestPublicAPIErrors` — source-located `*jade.Error` values, wrapped
  `fs.ErrNotExist` and the include extension policy;
- `TestPublicAPIRuntimeFuncMap` — documented helpers, fresh maps and app-func
  merging.

Every positive-path test that emits source parses it with stdlib
`html/template` and executes it; the error-path test asserts that a failed
compile returns no source. The fixture tests under `testdata/` add the full Pug
subset, frontend attribute and dialect coverage; see `README.md` for the
fixture command.

## Consumer responsibilities

The compiler emits source. The consumer owns everything around it:

- walking/embedding the template tree and choosing template names;
- parsing and executing the emitted `html/template` source;
- registering `template.FuncMap` entries, including `jade.RuntimeFuncMap()`;
- template data/view models;
- Lua/Teal/Fennel data files, caching, reload, and live reload;
- HTTP, assets, themes, and site rendering;
- path/permission/HTTP security;
- HTML escaping policy: `html/template` owns it.

The compiler must not import a consumer framework. Tests compile Pug, parse the
result with stdlib `html/template`, and execute it with fixture data.

## Cross-references

- Design and support matrix: [`PLAN.md`](../PLAN.md)
- Fixture suite: [`README.md`](../README.md#executable-fixture-suite)
- Decision map: [`decision-map.md`](decision-map.md)
- Dialect B: [`dialect-b.md`](dialect-b.md)
- Backlog: `backlog/`
