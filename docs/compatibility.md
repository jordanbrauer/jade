# Pug 3 compatibility matrix

**Status:** v1 pre-1.0 compiler subset. This document is the public, tested
compatibility statement for the standalone `jade` compiler.

`jade` implements Pug-shaped syntax, not full Pug 3 or JavaScript semantics.
Templates compile to Go `html/template` source and use one Go expression
language. The matrix below is the authoritative list of supported, restricted,
deferred, and rejected rows for the v1 compiler.

## Legend

- `yes` means the construct compiles and executes.
- `restricted` means it works only in the documented context.
- `deferred` means v1 rejects it with a source-located diagnostic and the row
  links the deferred task (m-6, or m-7 for Lua L2/L3 work) that will add it.
- `rejected` means it is retired and will not be added; the row links the task
  that keeps it retired where applicable.

## v1 support matrix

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

## How this matrix is tested

Every row is enforced by `jade_matrix_test.go`: it parses this table, then:

- for every `yes`/`restricted` row, executes fixture evidence under
  `testdata/matrix/` (plus upstream and compiler fixtures) through stdlib
  `html/template`, asserting rendered HTML and, where it matters, the emitted
  source;
- for every `deferred`/`rejected` row, asserts the file, line, and message of a
  source-located diagnostic fixture under `testdata/unsupported/`, including
  the linked m-6 or m-7 task ID;
- fails when a matrix fixture is orphaned or a row is added, removed, or
  reclassified without matching evidence.

JavaScript expression syntax (object/array literals, closures, statements) is
not a Pug construct in this matrix and is not translated; the Go-expression
subset supports `+`/`-`/`!`/`?:` and bracket access through helpers. See
[`PLAN.md`](../PLAN.md) §4.3 for the boundary and
[`compiler-api.md`](compiler-api.md) for the expression contract. The matrix
does not add `while`, arbitrary statements, or JavaScript semantics; `while`
remains deferred to m-7 TASK-22 (decision-19).
