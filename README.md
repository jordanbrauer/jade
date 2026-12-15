# jade — Pug-shaped templates for Go

**Status:** early fork. Fork hygiene, the scope/binding pass, the executable
fixture harness, source-located diagnostics, the FS-aware compiler, frontend
attribute preservation, the Go expression language, the decision-14
trusted-output markers, and the server-side filter registry are implemented.
Not yet production-ready and not yet tagged for consumer adoption.

`jade` is a fork of [`github.com/Joker/jade`](https://github.com/Joker/jade)
that compiles a documented **Pug-shaped** template syntax to Go
`html/template` source. Go's `html/template` still parses and executes the
result, so contextual escaping stays in charge.

The goal is a pleasant presentation-layer syntax for Go server-rendered apps
and documentation themes — not a Pug/JavaScript implementation.

```text
Pug-shaped source  ->  html/template source  ->  HTML
```

## What this is

- A runtime compiler: templates are compiled at load time, then rendered by
  `html/template`.
- Pug-shaped syntax with one Go expression language: bare identifiers resolve
  to the data root, and arithmetic, comparisons, boolean logic, selectors,
  calls, a simple ternary, and index/slice translate to template helpers with
  Go semantics.
- Canonical extension `.pug`; `.jade` remains a compatibility alias
  (decision-12).
- A compiler that preserves HTMX, Alpine and Tailwind attributes verbatim.
- Attribute spread: `&attributes(map)` emits map entries as attributes, merges
  `class` with spaces, resolves `id`/duplicate conflicts last-write-wins, and
  escapes values with boolean and non-map diagnostics.
- Attribute-value interpolation: quoted attributes support `#{expr}` escaped
  and `!{expr}` trusted server-side interpolation with attribute-context
  escaping, while ordinary HTMX/Alpine/Tailwind quoted values stay opaque.
- An explicit trusted-output escape hatch: `!{}` and `!=` call `safeHTML`
  (decision-14), while `#{}` and `=` stay contextually escaped.
- Server-side filters: registered Go filters run at compile time; `:markdown`
  renders CommonMark to trusted HTML, unknown filters fail with source-located
  diagnostics, and `:go` remains retired.
- Explicit XML output mode (`jade.WithOutputMode(jade.OutputXML)`):
  `doctype xml` emits a real XML declaration, text/attributes are XML-escaped
  with `encoding/xml` rules, and XML-incompatible HTML constructs fail with
  source-located diagnostics. The expression language is unchanged.
- An FS-aware compiler for `include`/`extends` over `io/fs`, bound to the
  caller's filesystem or theme overlay (`jade.New(fsys, ...)`).
- A standalone library any Go program can consume through a thin adapter.

## What this is not

- Not a JavaScript runtime and not a Pug/JS semantics implementation.
- Not a Go code generator. The upstream `cmd/jade` mode is retired.
- Not full Pug 3 compatibility. We ship an honest subset and fail unsupported
  constructs with source-located diagnostics.
- Not a replacement for `html/template`'s escaping or Go's expression
  semantics.
- Not a view engine. Consumers own template sets, funcs, data files,
  Lua/Teal/Fennel integration, caching, and site rendering.

## Why fork

Upstream v1.1.3's `html/template` mode is a text emitter, not a working Pug
renderer: `each` emits loop variables in comments, producing invalid
`html/template`, and upstream tests compare emitted text without executing it.
The fork replaces the expression/scope model, adds executable tests, and keeps
the compile-to-`html/template` architecture.

See [`PLAN.md`](PLAN.md) for the design and the supported Pug subset,
[`docs/decision-map.md`](docs/decision-map.md) for decision statuses and
grooming questions, and [`docs/compiler-api.md`](docs/compiler-api.md) for the
compiler API and behavior contract.

## Current usage

The package currently preserves the upstream `Parse` entry point:

```go
package main

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/jordanbrauer/jade"
)

func main() {
	source := []byte("p= Message\n")
	compiled, err := jade.Parse("hello.pug", source)
	if err != nil {
		panic(err)
	}

	tmpl := template.Must(template.New("hello").Parse(compiled))

	var out bytes.Buffer
	if err := tmpl.Execute(&out, map[string]string{"Message": "hi"}); err != nil {
		panic(err)
	}

	fmt.Println(out.String())
}
```

### Compiling includes and extends

`jade.New` builds an FS-aware compiler. `include` and `extends` resolve
relative to the including template through the `fs.FS` you supply, so an
`embed.FS`, `os.DirFS` or merged theme overlay works without the compiler
touching the OS filesystem:

```go
// viewsFS is the caller's embed.FS, os.DirFS or merged theme overlay.
compiler := jade.New(viewsFS) // or jade.New(viewsFS, jade.WithDir("views"))

compiled, err := compiler.Compile("pages/home.pug", source)
if err != nil {
	panic(err)
}

// Bind the method to a standard preprocessor shape in the consumer:
type Preprocessor func(name string, source []byte) (string, error)
var preprocess Preprocessor = compiler.Preprocess
```

`Compile` and `Preprocess` return the same source. Extensionless paths prefer
`.pug` (canonical) and then the `.jade` alias. `.pug`/`.jade` includes are
compiled and composed; `.js`, `.css`, `.tpl` and `.md` includes are copied
verbatim; other extensions are diagnostics. Missing includes, include cycles
and `extends` cycles fail with the file, line and column, and a failed compile
returns no template source.

Every `.pug`/`.jade` file is an ordinary template: there is no page or include
marker, so the caller decides which compiled template to render (decision-11).
The package-level `jade.Preprocess(name, source)` and `jade.Parse` keep working
without a compiler; relative includes then read through the OS filesystem.

### Server-side filters

Pug filters (`:name`) run Go code at compile time, not JavaScript. `:markdown`
is built in and renders inline or indented CommonMark blocks to trusted HTML
through `safeHTML`; Markdown output is not re-parsed as template source. The
filter registry is per-compiler and extensible without mutable global state:

```go
compiler := jade.New(viewsFS,
	jade.WithFilter("badge", func(in jade.FilterInput) (template.HTML, error) {
		return template.HTML("<span class=\"badge\">" + strings.ToUpper(in.Body) + "</span>"), nil
	}),
)
```

`WithFilter` registers or replaces one filter and `WithFilters` copies a map of
them. Registered filters receive the dedented body plus raw `Args` and
`Subfilter` text from `:name:sub(args)`. Filter errors and unknown filter names
are source-located `*jade.Error` diagnostics and return no template source.
`:go` remains rejected with Go code generation retired (decision-7). Merge
`jade.RuntimeFuncMap()` before parsing emitted source because filter output is
emitted through `safeHTML`. See
[`docs/compiler-api.md`](docs/compiler-api.md#filters) for the full contract.

### XML output

XML templates compile in an explicit output mode, orthogonal to the single Go
expression language:

```go
compiler := jade.New(viewsFS, jade.WithOutputMode(jade.OutputXML))
compiled, err := compiler.Compile("feed.pug", source)
```

`doctype xml` emits `<?xml version="1.0" encoding="utf-8"?>` as a real
processing instruction. Static and dynamic text and attribute values are
escaped with `encoding/xml` rules through the `xmlText`/`xmlAttr` helpers in
`jade.RuntimeFuncMap()`; raw lines and raw includes stay trusted raw XML.
HTML-only constructs that html/template cannot faithfully represent in XML
(`script`/`style` elements, nested tags/raw content in `title`/`textarea`,
filters, `&attributes`, invalid XML names, and `doctype xml` in HTML mode)
fail with source-located diagnostics. See
[`docs/compiler-api.md`](docs/compiler-api.md#xml-output) for the supported
subset and the trusted-raw boundary.

### Trusted output (`!{}` and `!=`)

`html/template` owns escaping. `#{expr}` and `= expr` keep its contextual
escaping. The unescaped forms are an explicit escape hatch (decision-14):

```pug
p Escaped: #{Markup}
p Escaped code: = Markup
p Trusted: !{Markup}
p Trusted code: != Markup
```

`!{}` and `!=` emit `{{ safeHTML (...) }}`. `jade.SafeHTML` marks the value as
`template.HTML`, so `jade.RuntimeFuncMap()` must be merged before the emitted
source is parsed:

```go
tmpl := template.New("page").Funcs(jade.RuntimeFuncMap())
tmpl, err = tmpl.Parse(compiled)
```

`template.HTML` values remain accepted by `=`/`#{}`, because html/template
already honours the type. The marker is blunt: a plain string passed to `!{}`
renders as markup. Treat those forms as trusted app code.

Contexts stay context-escaped. In `script`/`style` html/template JS/CSS-escapes
the value; for trusted JSON in a script block keep `template.JS` and use `#{}`
(html/template honours `template.JS` in a JS context, while `safeHTML` is an
HTML-text marker). In an attribute value html/template still applies its
attribute-context escaper, so a dynamic unescaped attribute cannot inject live
markup. A quoted attribute *literal* with `!=` is author-written static text
and is emitted as written, because there is no dynamic value to mark. Repeated
attributes merge with a space, and an explicit `!=` fragment marks the merged
value trusted. Quoted attribute values also support server-side interpolation:
`#{expr}` stays contextually escaped in the attribute, `!{expr}` uses
`safeHTML` but remains restricted by html/template's attribute-context escaper,
and ordinary quoted client values without a sigil stay opaque (decision-15).
Unclosed, empty or malformed attribute interpolation is a source-located
diagnostic; a backtick value keeps `#{}`/`!{}` literal when those characters are
intended. A backslash escapes interpolation in text and quoted attribute values:
`\#{expr}` and `\!{expr}` drop the backslash and render the literal
interpolation text without evaluating it; an unterminated escape is a
source-located diagnostic.

### Expressions

Templates use one Go expression language, translated to `html/template`
helpers. Bare identifiers resolve to the data root (`Title` -> `.Title`),
`$name` stays a template variable, loop and mixin names bind to `$` variables,
and bracket access becomes `index`/`slice`:

```pug
h1= Title
p Welcome, #{User.Name}
if Count > 2 && Enabled
  p many
each val, key in Items
  li(data-key=key)= val
a(href=Settings["Home"] title=Count > 2 ? "many" : "few")= Upper(User.Name)
```

Arithmetic (`+ - * / %`), comparisons, boolean logic, unary `! - +`,
selectors, calls, a simple ternary and index/slice are supported; closures,
statements and composite literals are source-located diagnostics. Arithmetic
uses Go types: there is no JavaScript coercion. Emitted source needs the
documented runtime helpers plus your app funcs:

```go
tmpl := template.New("page").Funcs(jade.RuntimeFuncMap()).Funcs(appFuncs)
tmpl, err = tmpl.Parse(compiled)
```

See [`docs/compiler-api.md`](docs/compiler-api.md#expressions) for the
translation table, `RuntimeFuncMap` contract and unsupported expressions.

Attribute spread uses the same expression language and a Go map with string
keys; the emitted source needs `spreadAttrs` and `list` from
`jade.RuntimeFuncMap()`:

```pug
div.foo(data-bar="foo")&attributes(Attrs)
```

`class` values join with spaces, a spread `id` overrides the tag id (later
spreads win; false/nil removes it), `true` renders `name="name"`, false/nil
omits, and values are attribute-escaped with unsafe URL schemes defanged.
Statically non-map literals fail compilation; dynamic non-map values fail
execution through `spreadAttrs`. See
[`docs/compiler-api.md`](docs/compiler-api.md#attributes) for the full rules.

### Diagnostics

A compile failure is a source-located `*jade.Error` that names the Pug
template, the 1-based line and, where practical, the column:

```text
views/page.pug:2:9: while is not supported; use each ... in ... for iteration
```

Malformed indentation, unsupported constructs, missing includes, include and
`extends` cycles and malformed expressions are reported this way. A failed
compile returns no template source, so a caller can never render a half-built
template, and the emitted `html/template` source never contains compiler error
text. Panics are converted into diagnostics instead of escaping `Parse`; the
`FuzzParse` target keeps that contract honest:

```go
var diag *jade.Error
if errors.As(err, &diag) {
	log.Printf("%s:%d:%d: %s", diag.Name, diag.Line, diag.Col, diag.Msg)
}
```

```bash
go test -run FuzzParse -fuzz FuzzParse -fuzztime 60s .
```

## Backlog

This repository uses [Backlog.md](backlog/config.yml). Compiler work only —
consumer adoption lives in the consumer repository.

```bash
backlog task list --plain
backlog milestone list --plain
backlog decision list --plain
```

The milestones map to the PLAN phases:

- Fork hygiene
- Parser parity
- HTML renderer
- Pug 3 gaps
- Compiler API
- Docs and release

## Agent workflow

The repo-local Backlog workflows live under `.agents/skills/`:

- `ship-backlog-task` — implement exactly one ticket through review and one
  commit.
- `drive-backlog-run` — owner-invoked orchestration of a bounded milestone run.
- `groom-backlog` — owner-invoked, report-first backlog reconciliation.

The consumer repository's package/generator/manpage/release skills are
intentionally not copied: they encode consumer-specific conventions. Compiler
work here uses the PLAN and the compiler API contract instead.

## Development

```bash
gofmt -l .
go vet ./...
go build ./...
go test ./...
```

CI runs the same checks on pushes and pull requests.

### Executable fixture suite

The Pug fixtures under `testdata/v1`, `testdata/v2`, `testdata/each`,
`testdata/frontend`, `testdata/compiler`, `testdata/matrix` and
`testdata/expressions` are compiled to `html/template` source, parsed, executed
with fixture data, and compared with the neighbouring `.html` golden. Partials
are exercised through the include/extends fixture that uses them. Run the suite
with one command:

```bash
go test ./...
```

Use `go test -run Fixtures ./...` for the golden-fixture suite alone; the
matrix coverage tests run as part of `go test ./...`.

`testdata/unsupported` holds constructs outside the supported matrix; those
tests assert a real compiler diagnostic instead of allowing silently wrong
output. `jade_matrix_test.go` parses the `PLAN.md` §4.4 v1 support matrix and
fails when a supported row has no execution fixture or a deferred/rejected row
has no source-located diagnostic tied to its deferred task (m-6, or m-7 for Lua
L2/L3). After an intentional
output change, rewrite the upstream goldens with:

```bash
go test -run TestUpstreamFixtures -update .
```

## Provenance and license

This repository is a fork of Joker/jade at `2a11849` (2023), which is MIT
licensed. The upstream `LICENSE.md` is preserved. The fork keeps the
compile-to-`html/template` path and retires the Go-codegen command and its
fixtures.

## References

- [PLAN.md](PLAN.md) — design, Pug subset, expression rules, risks.
- [docs/decision-map.md](docs/decision-map.md) — decision statuses and grooming
  questions.
- [docs/compiler-api.md](docs/compiler-api.md) — compiler API, expression
  language and behavior contract.
- Consumer adapters and adoption are tracked in the consumer repository, not
  here.
- [Amber](https://github.com/eknkc/amber) — reference for compiling a
  Jade-like syntax and a Go expression subset to `html/template`; not a
  dependency.
- [Pug language reference](https://pugjs.org/language/)
