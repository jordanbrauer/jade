# Hex integration contract

**Status:** draft; Phase 0 complete (fork TASK-1). This document defines the
target compiler API and the boundary between this compiler and hex. It is not
an ADR and does not replace hex's decisions.

Hex is at `github.com/jordanbrauer/hex`. The relevant hex plan is
`backlog/docs/designs/doc-10 - Frontend-and-docs-artifact-pipeline.md`.
Hex adoption is TASK-61; fork setup is fork TASK-1 (hex TASK-114 is the
cross-reference).

## Ownership split

| Concern | This repository | hex/view / hex/site |
|---|---|---|
| Pug lexer, parser, AST | yes | |
| scope and binding pass | yes | |
| expression dialect A and B | yes | |
| includes, extends, block composition | yes | |
| emit `html/template` source | yes | |
| source-located compiler diagnostics | yes | |
| template set discovery and naming | | yes |
| `html/template` parsing/execution | | yes |
| template funcs and `RuntimeFuncMap` merging | supplies compiler helpers | yes |
| Lua/Teal/Fennel data files | | yes |
| template caching and reload | | yes |
| HTTP, assets, themes, site pages | | yes |
| `hex make frontend --templating jade` | | yes |
| theme conversion and loop-bearing theme tests | | yes |

## Non-negotiable rule

**This repository must not import hex.** The compiler is usable by any Go
program. Tests compile Pug, parse the result with stdlib `html/template`, and
execute it with fixture data.

## API surface

### Stable today

```go
func Parse(fname string, text []byte) (string, error)
func Preprocess(name string, source []byte) (string, error) // equivalent to Parse

// ParseDialect compiles one source string with an explicitly selected
// expression dialect. Parse is ParseDialect(name, source, DialectA).
func ParseDialect(name string, source []byte, dialect Dialect) (string, error)

// SafeHTML marks a value as trusted HTML for Pug's unescaped output forms
// (!{expr} and != expr); it returns template.HTML (decision-14).
func SafeHTML(v any) template.HTML

// RuntimeFuncMap returns the compiler helpers emitted source relies on. It
// includes safeHTML (needed by A templates that use !{} or !=) and the dialect
// B helpers (add, sub, mul, div, mod, neg, pos, ternary), as a fresh
// template.FuncMap for hex/view to merge with app funcs before parsing emitted
// source.
func RuntimeFuncMap() template.FuncMap
```

The package-level `Preprocess` has the shape hex/view expects, so callers
without an FS — and callers whose relative includes should read through the OS
filesystem — can keep using it:

```go
type Preprocessor func(name string, source []byte) (string, error)
```

### Compiler surface (landed in TASK-5)

```go
// New builds an FS-aware compiler.
func New(fsys fs.FS, opts ...Option) *Compiler

// WithDir scopes template names and include resolution to a subtree of fsys.
func WithDir(dir string) Option

// WithDialect selects DialectA (default) or DialectB. B is never inferred.
func WithDialect(dialect Dialect) Option

// Compile compiles one template, resolving includes/extends through fsys.
func (c *Compiler) Compile(name string, source []byte) (string, error)

// Preprocess is the hex/view.Preprocessor-compatible method.
func (c *Compiler) Preprocess(name string, source []byte) (string, error)
```

Requirements:

- `Compile` and `Preprocess` return valid `html/template` source or an error.
- Compile errors are `*jade.Error` values (`Name`, `Line`, `Col`, `Msg`, and an
  optional `Err` cause) so callers can report or map them without parsing the
  message text. A failed compile returns no source.
- Compile errors include the template name, line, and where practical column.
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
- B runtime helpers are exposed through a documented `RuntimeFuncMap` that
  hex/view can merge with app funcs. B also emits the `html/template` built-ins
  `eq`, `ne`, `lt`, `le`, `gt`, `ge`, `and`, `or`, `not`, `index`, `slice` and
  `len`, so hex does not register those.
- `RuntimeFuncMap` also supplies `safeHTML`, the decision-14 marker used by
  `!{}` and `!=` in both dialects. A-view adapters should merge it
  unconditionally, because an A template may use an unescaped form even when B
  is off.
- B source is a documented Go-expression subset, not JavaScript: bare
  identifiers are data fields, `$name` is a template variable, operators
  translate to helpers, bracket access translates to `index`/`slice`, and
  closures, statements and other unsupported expressions are source-located
  diagnostics. The full table is in
  [`dialect-b.md`](dialect-b.md).
- Hex merges maps in caller order:
  `template.New(name).Funcs(jade.RuntimeFuncMap()).Funcs(appFuncs)`. An app func
  may override a helper name deliberately; the compiler does not mutate a
  shared map.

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
  html/template still applies its attribute-context escaper, so a dynamic
  value cannot inject live markup. A quoted attribute *literal* with `!=` is
  author-written static text and is emitted as written; there is no dynamic
  value for `safeHTML` to mark. Repeated attributes merge with a space, and an
  explicit `!=` fragment marks the merged value trusted. The compiler never
  evaluates client JavaScript.
- A quoted attribute value containing `#{...}` or `!{...}` is attribute-value
  interpolation, which is deferred to m-6 TASK-19 and is a source-located
  diagnostic. Other quoted values remain opaque client-side text; a backtick
  value keeps `#{}`/`!{}` literal when those characters are intended.
- `safeHTML` is part of the documented helper surface hex/view must merge.
  Hex-side docs should repeat the warning that unescaped output bypasses HTML
  text escaping by design.

## Frontend attribute preservation (decision-15)

HTMX, Alpine and Tailwind attribute names and values are client-side syntax.
The compiler passes them through and never evaluates client JavaScript:

- every attribute name is emitted as written, including `hx-*`, `x-*`,
  `@click`, `:class`, `x-on:...` and `hx-on::...`;
- Tailwind arbitrary values keep their brackets, parentheses, colons and
  quotes;
- a quoted value is one value: quotes, braces, brackets, parentheses and
  colons inside it do not split or end it. A backslash escapes the delimiter
  quote (`@click="alert(\"hi\")"`) and is decoded again, because HTML has no
  backslash escapes; only the delimiter is decoded, so a backslash before the
  other quote character survives for client-side JavaScript
  (`@click="it\'s"` keeps `it\'s`). A quoted value cannot end in a lone
  backslash: it escapes the closing quote, which is reported as an unterminated
  attribute list;
- HTML entity encoding (`&#39;`, `&#34;`, `&amp;`, `&lt;`, `&gt;`) is the only
  transformation of a single- or double-quoted value, so the browser decodes
  the exact value the template author wrote. The `!=` form is emitted without
  it;
- such a value is emitted as attribute text, not converted into a
  `{{ print ... }}` action, so `@click="count += 1"`,
  `:class="open ? 'a' : 'b'"` and `hx-on::...` are never parsed, translated or
  evaluated by the compiler. As everywhere in dialect A, the emitted text is
  template source: a value that literally contains `{{ ... }}` is a template
  action;
- the Pug interpolation sigils are the one exception: a quoted value that
  contains `#{...}` or `!{...}` is attribute-value interpolation, which is
  deferred to m-6 TASK-19 and is a source-located diagnostic rather than
  opaque text;
- backtick values keep their previous behaviour (Go template string
  literals); the pass-through rule above covers single- and double-quoted
  values;
- `testdata/frontend/interop.pug` is the executable fixture. It compiles,
  parses as `html/template`, renders, and every attribute name and decoded
  value is asserted exactly (`jade_frontend_test.go`).

## Filesystem and template-set semantics

Hex/view walks a template tree and loads every file matching a registered
extension. Per fork decision-11, **views are untyped templates**: there is no
page/include marker. Every `.pug` file (or `.jade` alias) is an ordinary
template; the caller chooses which compiled template to render. Layout and
include files are conventions, not compiler metadata.

The compiler and hex still must agree on:

- how `extends`/`block` composition avoids duplicate top-level definitions;
- how theme overlays resolve include paths (the FS supplied by the caller is
  authoritative; the compiler does not invent an overlay order);
- whether a compiled file may reference another template by name or must be
  self-contained.

The compiler test suite (`jade_compiler_test.go`) covers this mechanism over
`fs.FS` before hex adoption.

Include resolution (implemented in TASK-5 over `io/fs`):

- paths resolve relative to the including template;
- an extensionless `include`/`extends` resolves to `<path>.pug` first, then
  `<path>.jade` (decision-12);
- `.js`, `.css`, `.tpl` and `.md` includes are inlined verbatim; other
  extensions are rejected with a diagnostic;
- missing files, include cycles and `extends` cycles are source-located
  diagnostics. A missing file's `Err` wraps the underlying `fs` error (for
  example `fs.ErrNotExist`); a cycle diagnostic names the resolved path chain.

## Hex-side responsibilities

Hex/view and hex/site own:

- constructing the compiler over an `embed.FS`, `os.DirFS`, or merged theme FS;
- registering preprocessors for `.pug` (canonical) and `.jade` (alias);
- template naming, `Render`, `Partial`, and `html/template` execution;
- `template.FuncMap` registration and `RuntimeFuncMap` merging (including
  `safeHTML`);
- Lua/Teal/Fennel data files and Lua capability bridging;
- caching, reload, and live-reload swaps;
- the frontend generator option and its HTMX/Alpine/Tailwind fixture;
- docs theme adoption and loop-bearing integration tests.

None of that is a reason to add a hex dependency here.

## Adoption checklist (hex side)

1. Pin a tagged fork version in `hex/go.mod`.
2. Swap `hex/view/jade` to the fork.
3. Expose an FS-aware adapter (for example `viewjade.New(fsys)`).
4. Build `site/render`'s compiler over the theme overlay FS.
5. Add a loop-bearing `.pug` theme test (with `.jade` alias coverage) and the
   client-attribute fixture.
6. Keep `html/template` the default; treat Jade as opt-in.
7. Add `--templating jade` to the generator only after the compiler and
   fixture pass.

## Cross-references

- Fork design: [`PLAN.md`](../PLAN.md)
- Decision map: [`docs/decision-map.md`](decision-map.md)
- Fork backlog: `backlog/`
- Hex plan:
  `hex/backlog/docs/designs/doc-10 - Frontend-and-docs-artifact-pipeline.md`
- Hex adoption: TASK-61
- Hex generator option: TASK-85
- Hex theme rendering decision: decision-9
