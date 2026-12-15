# jade

**Pug-shaped templates for Go.**

`jade` is a standalone Go library that compiles Pug-shaped template syntax into
Go `html/template` source. `html/template` parses and executes the result, so
its contextual escaping remains in charge.

The compiler is intentionally not a JavaScript runtime and not a Go code
generator. Templates use one Go expression language, server-side filters, and
explicit trusted-output markers.

```text
.pug source  ->  jade compiler  ->  html/template source  ->  html/template  ->  HTML
```

Jade was renamed to Pug in 2016; this library uses `.pug` canonically and keeps
`.jade` as a compatibility alias. See [Is Jade the same as
Pug?](https://jade-lang.com/is-jade-the-same-as-pug) for the naming history.

**Status:** pre-1.0. The v1 compiler feature set is implemented and covered by
executable tests, but the API may change before 1.0.

## Install

```bash
go get github.com/jordanbrauer/jade
```

Requires Go 1.26.11 or newer (pinned in `go.mod`).

## Quick start

```go
package main

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/jordanbrauer/jade"
)

func main() {
	source := []byte(`
doctype html
html(lang="en")
  head
    title= Title
  body
    h1= Title
    if Count > 2 && Enabled
      p many
    each val, key in Items
      li(data-key=key)= val
`)

	compiled, err := jade.Parse("page.pug", source)
	if err != nil {
		panic(err)
	}

	tmpl := template.Must(
		template.New("page").
			Funcs(jade.RuntimeFuncMap()).
			Parse(compiled),
	)

	var out bytes.Buffer
	err = tmpl.Execute(&out, map[string]any{
		"Title":   "Demo",
		"Count":   3,
		"Enabled": true,
		"Items":   []string{"alpha", "beta"},
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(out.String())
}
```

Merge `jade.RuntimeFuncMap()` before parsing compiled output. It supplies the
runtime helpers emitted source may reference (`safeHTML`, arithmetic/ternary,
`list`, `spreadAttrs`, and XML helpers). App functions can be merged in the
same `FuncMap`.

## Features

- Pug-shaped syntax: indentation, tags, attributes, text, interpolation,
  conditionals, iteration, `case`, mixins with arguments/rest parameters/blocks,
  includes, and `extends`/`block` inheritance.
- One Go expression language: bare identifiers resolve to the data root,
  `$name` stays a template variable, operators translate to template helpers,
  and bracket access becomes `index`/`slice`.
- `html/template` escaping by default; `!{}` and `!=` are the explicit trusted
  output escape hatch through `safeHTML`.
- FS-aware includes and extends over `io/fs` — works with `embed.FS`,
  `os.DirFS`, or a caller-supplied overlay filesystem.
- Attribute preservation for HTMX, Alpine, and Tailwind, plus server-side
  attribute interpolation and `&attributes(map)` spreading.
- Server-side compile-time filters with a built-in `:markdown` filter
  (CommonMark via goldmark in safe mode) and a per-compiler custom registry.
- Explicit XML output mode with `encoding/xml` escaping.
- Source-located `*jade.Error` diagnostics. Failed compiles return no template
  source; compiler panics are converted into diagnostics and the parser is
  fuzz-tested.
- No JavaScript execution, no Go code generation, and no framework dependency.

## Expressions

Templates use one Go expression language. Bare identifiers resolve to the data
root, `$name` is a template variable, and loop/mixin bindings become `$`
variables.

```pug
h1= Title
p Welcome, #{User.Name}
if Count > 2 && Enabled
  p many
each val, key in Items
  li(data-key=key)= val
a(href=Settings["Home"] title=Count > 2 ? "many" : "few")= Upper(User.Name)
```

Supported:

- arithmetic: `+ - * / %`
- comparisons: `== != < <= > >=`
- boolean logic: `&& || !`
- unary `+ -` and parentheses
- field/index selectors and function/method calls
- a simple ternary: `cond ? yes : no`
- bracket access: `Items[0]`, `Settings["Home"]` (translated to `index`/`slice`)

Not supported: closures, statements, composite/array literals, JavaScript
truthiness or coercion. Arithmetic follows Go types: mixed numeric types are
errors rather than silently coerced.

Emitted source relies on `jade.RuntimeFuncMap()` plus your app funcs:

```go
tmpl := template.New("page").
	Funcs(jade.RuntimeFuncMap()).
	Funcs(appFuncs)
tmpl, err = tmpl.Parse(compiled)
```

## Templates and attributes

```pug
doctype html
html(lang="en")
  body
    h1.title#main= Title
    a(href=URL title=Label)= LinkText
    input(type="checkbox" checked)
```

- Literal attributes, Go-expression attributes, and literal boolean attributes
  (`checked`, `checked=false`) are supported.
- Literal `#id` and `.class` shorthand is supported. Interpolated shorthand
  (`.class-#{name}`) is not.
- Quoted attribute values remain opaque for HTMX, Alpine, and Tailwind:

```pug
button(
  hx-post="/items/save"
  hx-target="#result"
  hx-on::after-request="refresh()"
  x-data="{ open: false }"
  @click="open = !open"
  :class="open ? 'bg-slate-900' : 'bg-slate-100'"
  class="rounded-md px-3 py-2 hover:bg-slate-800 data-[state=open]:block"
)
```

The compiler never evaluates or rewrites those client-side expressions.
`#{...}` and `!{...}` inside quoted attributes are explicit server interpolation:

```pug
a(href="/items/#{Item.ID}" class="item item-#{Item.Kind}")= Item.Name
```

`#{...}` is attribute-context escaped. `!{...}` goes through `safeHTML` but
remains restricted by `html/template`'s attribute-context escaper. Backslash
escapes are literal: `\#{...}` and `\!{...}` render the interpolation text
without evaluating it.

### Attribute spread

```pug
div.foo(data-bar="foo")&attributes(Attrs)
```

`Attrs` must be a Go map with string keys (`map[string]string`, `map[string]any`,
or a named string-key type). `class` values merge with spaces; a spread `id`
overrides the tag id (later spreads win; `false`/`nil` removes it); other keys
are last-write-wins; `true` renders `name="name"`; false/nil omits. Non-map
values, non-string keys, and invalid attribute names fail with an error.

## Interpolation and trusted output

`html/template` owns escaping. Escaped forms are the default; unescaped forms
are an explicit escape hatch.

```pug
p Escaped: #{Markup}
p Escaped code: = Markup
p Trusted: !{Markup}
p Trusted code: != Markup
```

- `#{}` and `=` keep `html/template`'s contextual escaping.
- `!{}` and `!=` emit through `jade.SafeHTML`, which marks the value as
  `template.HTML`; merge `jade.RuntimeFuncMap()` before parsing.
- `SafeHTML` is deliberately blunt: a plain string passed to `!{}` renders as
  markup. Treat unescaped forms, raw HTML lines, and raw includes as trusted app
  code.
- In `script`/`style` contexts `html/template` JS/CSS-escapes the value. For
  trusted JSON in a script block, keep the value as `template.JS` and use `#{}`
  or `=`, not `!{}`.
- In attribute values, `html/template` still applies its attribute-context
  escaping; dynamic unescaped attributes cannot inject live markup.
- A backslash escapes interpolation in text and quoted attributes:
  `\#{expr}` and `\!{expr}` render literally and are never evaluated.

## Control flow

```pug
if User.Admin
  p Admin
else if User.Member
  p Member
else
  p Guest

unless Hidden
  p Visible

each val, key in Items
  li(data-key=key)= val
else
  p No items

case Kind
  when "guide"
    p Guide
  when "reference"
    p Reference
  default
    p Other
```

`case` is compiled to an equality chain over one captured value. It uses Go
`eq` semantics — no JavaScript fallthrough or coercion.

## Mixins

```pug
mixin card(title, ...items)
  section.card
    h2= title
    if block
      block
    each item in items
      p= item

+card("Hello", "one", "two")
  p Caller content
```

- Mixins take fixed arguments, trailing rest parameters (`...items`), and an
  optional caller block (`block`).
- `if block` / `unless block` fold at compile time; a declared `block` binding
  keeps ordinary meaning.
- Blocks can be nested and forwarded; block content binds in the caller scope.
- Arity errors, malformed rest declarations, and block misuse are source-located
  diagnostics.

## Includes and layouts

```pug
include partials/head

extends layouts/base

block content
  p Page body

block append scripts
  script(src="/js/page.js")
```

- Paths resolve relative to the including template over the compiler's `fs.FS`.
- Extensionless paths prefer `.pug`, then `.jade`.
- `.pug` and `.jade` includes are parsed and composed.
- `.js`, `.css`, `.tpl`, and `.md` includes are copied verbatim.
- Missing includes, include cycles, and `extends` cycles are source-located
  diagnostics.
- Every `.pug`/`.jade` file is an ordinary template. There is no page/include
  marker or routing metadata; the caller chooses what to render.

### FS-aware compiler

`jade.New` builds a compiler over a caller-supplied `fs.FS`, so embedded or
overlaid templates work without the OS filesystem:

```go
compiler := jade.New(viewsFS) // or jade.New(viewsFS, jade.WithDir("views"))

compiled, err := compiler.Compile("pages/home.pug", source)
if err != nil {
	panic(err)
}

// Bind to a standard preprocessor shape.
type Preprocessor func(name string, source []byte) (string, error)
var preprocess Preprocessor = compiler.Preprocess
```

The compiler is safe for concurrent use when its options and filters are safe.
`Parse`/`Preprocess` use the OS filesystem for includes; use `New(fsys)` for
`embed.FS`, `os.DirFS`, or merged overlays.

## Filters

Filters are server-side Go code that runs at compile time, never JavaScript in
the browser.

```pug
:markdown
  # Heading

  Some **Markdown**.
```

`:markdown` is built in and renders CommonMark using goldmark in safe mode
(raw HTML in Markdown is omitted). Its output is inserted as trusted HTML
through `safeHTML`.

Register custom filters per compiler:

```go
compiler := jade.New(viewsFS,
	jade.WithFilter("badge", func(in jade.FilterInput) (template.HTML, error) {
		return template.HTML("<span class=\"badge\">" + strings.ToUpper(in.Body) + "</span>"), nil
	}),
)
```

`WithFilter` registers/replaces one filter; `WithFilters` copies a map. The
registry has no mutable global state. Unknown filters and filter errors are
source-located diagnostics. `:go` is retired with Go code generation and remains
rejected even if registered.

## XML output

XML is an explicit output mode, orthogonal to the expression language:

```go
compiler := jade.New(viewsFS, jade.WithOutputMode(jade.OutputXML))
compiled, err := compiler.Compile("feed.pug", source)
```

In XML mode `doctype xml` emits a real `<?xml version="1.0" encoding="utf-8"?>`
processing instruction. Static and dynamic text and attributes are escaped
with `encoding/xml` through the `xmlText`/`xmlAttr` helpers in
`jade.RuntimeFuncMap()`. HTML-only constructs that cannot be faithfully
represented in XML (`script`/`style` elements, nested/raw content in
`title`/`textarea`, filters, `&attributes`, invalid XML names, and
`doctype xml` in HTML mode) fail with source-located diagnostics. Raw lines,
raw includes, and `!=`/`!{}` remain trusted raw output whose well-formedness is
the author's responsibility.

## Diagnostics

Compile failures are `*jade.Error` values with the template name, 1-based line,
and where practical column:

```text
views/page.pug:2:9: while is not supported; use each ... in ... for iteration
```

```go
var diag *jade.Error
if errors.As(err, &diag) {
	log.Printf("%s:%d:%d: %s", diag.Name, diag.Line, diag.Col, diag.Msg)
}
```

`Error` also exposes an optional `Err` cause (for example `fs.ErrNotExist` for a
missing include). A failed compile returns no template source, and the emitted
`html/template` source never contains compiler error text. The parser is
fuzz-tested to turn malformed input and internal panics into diagnostics.

## API summary

```go
// Package-level entry points (OS filesystem for includes).
func Parse(name string, source []byte) (string, error)
func Preprocess(name string, source []byte) (string, error)
func ParseFile(name string) (string, error)
func ParseWithFileSystem(name string, source []byte, fs http.FileSystem) (string, error)
func ParseFileFromFileSystem(name string, fs http.FileSystem) (string, error)

// FS-aware compiler.
func New(fsys fs.FS, opts ...Option) *Compiler
func WithDir(dir string) Option
func WithOutputMode(mode OutputMode) Option // OutputHTML (default), OutputXML
func WithFilter(name string, filter Filter) Option
func WithFilters(filters map[string]Filter) Option
func (c *Compiler) Compile(name string, source []byte) (string, error)
func (c *Compiler) Preprocess(name string, source []byte) (string, error)

// Runtime helpers and diagnostics.
func SafeHTML(v any) template.HTML
func RuntimeFuncMap() template.FuncMap

type Error struct {
	Name string
	Line int
	Col  int
	Msg  string
	Err  error
}

type FilterInput struct {
	Body      string
	Args      string
	Subfilter string
}

type Filter func(FilterInput) (template.HTML, error)
```

`RuntimeFuncMap()` returns a fresh map containing `safeHTML`, arithmetic and
ternary helpers (`add`, `sub`, `mul`, `div`, `mod`, `neg`, `pos`, `ternary`),
`list`, `spreadAttrs`, `xmlText`, and `xmlAttr`. `html/template` built-ins
(`eq`, `ne`, `lt`, `le`, `gt`, `ge`, `and`, `or`, `not`, `index`, `slice`,
`len`) are used directly.

## Supported subset and limitations

The tested, row-by-row Pug 3 compatibility matrix is
[`docs/compatibility.md`](docs/compatibility.md). Summary:

Supported:

- HTML doctypes and legacy/XHTML doctype variants; XML doctype in XML mode.
- Tags, void tags, literal `.class`/`#id` shorthand, attributes, text, piped
  text, long text, comments, raw HTML lines, `script.`/`style.` blocks.
- One Go expression language: operators, comparisons, boolean logic, selectors,
  calls, simple ternary, bracket index/slice.
- `if`/`unless`/`else if`/`else`, `each`/`for` with key/value and `else`,
  `case`/`when`/`default`.
- Mixins with arguments, rest parameters, and blocks; `include`; `extends`/
  `block`/`append`/`prepend`.
- Attribute spread, attribute-value interpolation, escaped interpolation,
  HTMX/Alpine/Tailwind opaque attributes.
- Server-side filters (`:markdown` plus per-compiler custom filters) and XML
  output mode.

Not supported:

- JavaScript execution or JavaScript expression semantics.
- Full Pug 3 compatibility; the compiler implements an honest documented subset.
- `while` loops (v1 diagnostic; future Lua L2/L3 work).
- Unbuffered `-` code blocks (v1 diagnostic; future Lua L2/L3 work).
- Go code generation (`cmd/jade` mode is retired).
- A page/include marker or routing metadata.
- View-engine features: template discovery, caching, data files, Lua/Teal/Fennel
  integration, HTTP serving, and site rendering belong to the consumer.

## Escaping and security model

- **HTML output:** `html/template` performs contextual escaping for text,
  attributes, URLs, JavaScript, CSS, and `srcset` contexts.
- **Trusted output:** `!{}`, `!=`, `safeHTML`, raw HTML lines, raw includes,
  custom filters, and Markdown output are trusted paths. Do not use untrusted
  templates.
- **Client-side JavaScript:** HTMX/Alpine expressions are emitted as opaque
  attribute text and are never evaluated server-side. CSP and client-side
  security remain the consumer's responsibility.
- **XML mode:** XML escaping uses `encoding/xml`; it intentionally bypasses
  HTML URL/CSS/JS filtering. Raw XML escape hatches are author-trusted.
- **Markdown:** goldmark runs in safe mode, so raw HTML in Markdown is omitted.
- **Templates are app code:** the compiler does not sandbox templates or
  filters.

## Package architecture

The public `jade` package is a thin facade over focused internal packages. Each
compile receives explicit configuration (format tokens, HTML/XML output mode,
tab size, compiler directory, filter registry and filesystem); there are no
mutable global compiler configuration values or legacy compatibility surfaces.
The undocumented upstream exports (`Config`, `ReplaseTokens`, `UseGoFilter`,
`TabSize`, `ReadFunc`) and `config.go` were deleted rather than shimmed.

| Package | Responsibility | Depends on (internal) |
|---|---|---|
| `internal/syntax` | Lexical token kinds and source positions | none |
| `internal/lexer` | Pug scanner with explicit tab size | `syntax` |
| `internal/ast` | Pure syntax tree, attributes, mixin nodes and `NodeType` stringer | `syntax` |
| `internal/expr` | Go-expression subset translator | none |
| `internal/bind` | Lexical scope and binding pass | `ast`, `expr`, `lexer`, `syntax` |
| `internal/parser` | Token-to-AST grammar and parse-time composition boundary | `ast`, `lexer`, `syntax` |
| `internal/loader` | `fs.FS` path resolution, includes/extends, cycles and raw includes | `ast`, `parser`, `syntax` |
| `internal/runtime` | `RuntimeFuncMap` helpers, escaping and spread attributes | none |
| `internal/emit` | Explicitly configured `html/template` emitter | `ast`, `runtime`, `syntax` |
| `internal/compile` | Pipeline orchestration, filters, lowering, XML validation and diagnostics | `ast`, `bind`, `emit`, `loader`, `parser`, `runtime`, `syntax` |
| `jade` (root) | Documented public API, options, error adaptation and runtime facade | `compile`, `runtime` |

`internal/ast` is deliberately free of emitter, runtime, filesystem and public
`jade` dependencies, and no internal package imports the public package.
Generated stringers (`node_string.go`, `token_string.go`) live beside the types
they stringify, and internal packages do not use the `jade_` file prefix.
`architecture_test.go` enforces this import graph and packaging layout.

## Development

```bash
gofmt -l .
go vet ./...
go build ./...
go test -race ./...
```

The fixture suite compiles `.pug` fixtures under `testdata/`, parses the
emitted source with stdlib `html/template`, executes it with fixture data, and
compares rendered HTML with cupaloy snapshots stored under `.snapshots/`
(grouped by test and subtest path). Normal runs fail on missing or stale
snapshots without writing files. Regenerate snapshots in one step after an
intentional rendering change with:

```bash
UPDATE_SNAPSHOTS=true go test ./...
```

Run the full suite with `go test ./...`; run the fixture tests alone with:

```bash
go test -run Fixtures ./...
```

Fuzz the parser contract with:

```bash
go test -run FuzzParse -fuzz FuzzParse -fuzztime 60s .
```

CI runs gofmt, vet, build, and `go test -race ./...` on pushes and pull
requests without `UPDATE_SNAPSHOTS`, so snapshots are never updated in CI.

## Releasing

Releases are semantic-version Git tags pushed to this repository; Go module
consumers install them through the Go module proxy. See
[`docs/releasing.md`](docs/releasing.md) for the standalone tag, push, proxy
verification, and optional GitHub Release steps. The tag-triggered
`.github/workflows/release.yml` workflow validates the tag, repeats the gates,
and creates a GitHub Release with notes.

More design detail:

- [`docs/compatibility.md`](docs/compatibility.md) — tested Pug 3 compatibility
  matrix.
- [`docs/compiler-api.md`](docs/compiler-api.md) — compiler API, expression,
  attribute, filter, XML, and escaping contracts.
- [`PLAN.md`](PLAN.md) — supported subset, architecture, and deferred work.
- [`docs/releasing.md`](docs/releasing.md) — repeatable semantic-version release
  instructions.
- [`docs/decision-map.md`](docs/decision-map.md) — decision status and
  rationale.
- `.backlog/` — implemented and deferred compiler work.

## Provenance and license

This repository is a fork of [`github.com/Joker/jade`](https://github.com/Joker/jade)
at `2a11849` (2023). The upstream [`LICENSE.md`](LICENSE.md) is preserved
unchanged (BSD 3-Clause, Copyright (c) 2015, Joker). See [`NOTICE`](NOTICE) for
full provenance and third-party notices, including the local formatter in
`example/v1.0/internal/pretty` adapted from `github.com/Joker/hpp` v1.0.0
under its own BSD 3-Clause license.

The fork keeps the compile-to-`html/template` architecture, replaces the
expression/scope/emission layers, retires the Go-codegen command and fixtures,
and adds executable tests, FS-aware compilation, diagnostics, filters, XML
output, and the supported Pug-shaped subset.

## References

- [Is Jade the same as Pug?](https://jade-lang.com/is-jade-the-same-as-pug) —
  naming history for Jade and Pug.
- [Pug language reference](https://pugjs.org/language/)
- [Amber](https://github.com/eknkc/amber) — reference for compiling a
  Jade-like syntax and a Go expression subset to `html/template`; not a
  dependency.
- [goldmark](https://github.com/yuin/goldmark) — CommonMark renderer used by
  the built-in `:markdown` filter.
