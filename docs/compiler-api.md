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

// SafeHTML marks a value as trusted HTML for Pug's unescaped output forms
// (!{expr} and != expr); it returns template.HTML (decision-14).
func SafeHTML(v any) template.HTML

// RuntimeFuncMap returns the compiler helpers emitted source relies on. It
// includes safeHTML (needed by templates that use !{} or !=), the expression
// helpers (add, sub, mul, div, mod, neg, pos, ternary), list (which builds the
// template-data slice for rest mixin parameters and the base-attribute list for
// attribute spread), spreadAttrs (which merges and renders &attributes
// spreads), and xmlText/xmlAttr (needed by XML output mode), as a fresh
// template.FuncMap for the caller to merge with app funcs before parsing
// emitted source.
func RuntimeFuncMap() template.FuncMap
```

The preprocessor shape is:

```go
type Preprocessor func(name string, source []byte) (string, error)
```

`Preprocess` and `Parse` resolve includes/extends through the OS filesystem.
Callers with an `embed.FS`, `os.DirFS`, or merged filesystem should build a
`Compiler` and bind its `Preprocess` method instead.

### FS-aware compiler

```go
// Option configures a Compiler.
type Option func(*Compiler)

// New builds an FS-aware compiler.
func New(fsys fs.FS, opts ...Option) *Compiler

// WithDir scopes template names and include resolution to a subtree of fsys.
func WithDir(dir string) Option

// WithFilter registers or replaces one server-side filter.
func WithFilter(name string, filter Filter) Option

// WithFilters copies a set of server-side filters onto the compiler.
func WithFilters(filters map[string]Filter) Option

// OutputMode selects HTML or XML output escaping and doctype conventions.
type OutputMode int

const (
	OutputHTML OutputMode = iota // default html/template escaping
	OutputXML                    // XML declaration and encoding/xml escaping
)

// WithOutputMode selects the compiler output mode. It is orthogonal to the
// single expression language: parsing, binding and expressions are unchanged.
func WithOutputMode(mode OutputMode) Option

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
  was never a documented API. `Parse` remains the standalone entry point. The
  undocumented upstream compatibility configuration (`Config`, `ReplaseTokens`,
  `UseGoFilter`, `TabSize`, `ReadFunc`) is not provided; all compiler
  configuration is explicit per compile or per `Compiler`.
- `RuntimeFuncMap` is required when emitted source uses compiler helpers:
  merge it with app funcs before parsing the emitted template. A consumer may
  deliberately override a helper name; the compiler does not mutate a shared
  map.

## Expressions

There is one expression language: a documented Go-expression subset translated
to `html/template` source. It is not JavaScript and it does not add JavaScript
semantics, closures, statements, code generation or `while`. The compiler
translates the documented subset to `html/template` function calls, so
`html/template` still parses, escapes and executes the result. There is no
alternative expression mode, no consumer selection and no configuration knob.

```pug
h1= Title
p Welcome, #{User.Name}
if Count > 2 && Enabled
  p many
each val, key in Items
  li(data-key=key)= val
a(href=Settings["Home"] title=Count > 2 ? "many" : "few")= Upper(User.Name)
```

### Translation

| Source | Emitted template expression |
|---|---|
| `Title` | `.Title` |
| `User.Name` | `.User.Name` |
| `$item` | `$item` (a template variable, unchanged) |
| `item` inside `each item in Items` | `$item` (the bound loop variable) |
| `Count + 1` | `(add .Count 1)` |
| `Count - 1` | `(sub .Count 1)` |
| `Count * 2` | `(mul .Count 2)` |
| `Count / 2` | `(div .Count 2)` |
| `Count % 2` | `(mod .Count 2)` |
| `-Count` / `+Count` | `(neg .Count)` / `(pos .Count)` |
| `Count >= 2` | `(ge .Count 2)` |
| `Enabled && !Hidden` | `(and .Enabled (not .Hidden))` |
| `Hidden || Enabled` | `(or .Hidden .Enabled)` |
| `Count > 2 ? "many" : "few"` | `(ternary (gt .Count 2) "many" "few")` |
| `Items[0]` | `(index .Items 0)` |
| `Settings["Theme"]` | `(index .Settings "Theme")` |
| `Items[1:3]` | `(slice .Items 1 3)` |
| `Items[1:]` | `(slice .Items 1)` |
| `Items[:2]` | `(slice .Items 0 2)` |
| `Upper(User.Name)` | `(Upper .User.Name)` |
| `User.Greeting("Hello")` | `(.User.Greeting "Hello")` |

Parentheses group as they do in Go: `(2 + 3) * 4` emits
`(mul ((add 2 3)) 4)`. A ternary is supported at the top level of an
expression, in a parenthesised expression, and in either branch of another
ternary. A ternary nested inside another operator (`1 + (a ? b : c)`) is a
diagnostic, not silently wrong output.

Bare identifiers map to the data root (`Title` -> `.Title`). Identifiers bound
by `each` and mixin parameters map to their `$` template variables. `$name` is
always left as a template variable and is never reinterpreted as a data field.
Inside `each`, Go's `range` rebinds dot to the current element, so write
`$.Root` when the template root is needed from inside a loop.

Mixin block content follows the same rules: content passed to a `block`
placeholder is translated where it is written, even though it is emitted at the
placeholder.

### Runtime funcs

Emitted source needs the compiler helpers registered before it is parsed:

```go
tmpl := template.New(name).
    Funcs(jade.RuntimeFuncMap()). // safeHTML, add, sub, mul, div, mod, neg, pos, ternary, list, spreadAttrs
    Funcs(appFuncs)               // Upper, button_class, ...

tmpl, err := tmpl.Parse(compiled)
```

`RuntimeFuncMap()` returns a fresh `template.FuncMap` on every call, so a
caller can add to or override it without affecting another template set.
Comparisons and boolean logic use the `html/template` built-ins (`eq`, `ne`,
`lt`, `le`, `gt`, `ge`, `and`, `or`, `not`), and bracket access uses the
built-ins `index` and `slice`, so those are not duplicated in the map. `list`
builds the template-data slice bound to a rest mixin parameter (`list` with no
arguments is an empty slice) and passes base tag attributes to `spreadAttrs`.
`spreadAttrs` merges and renders `&attributes(...)` spreads as documented under
Attributes. `xmlText` and `xmlAttr` provide the XML escaping documented under
[XML output](#xml-output).

### Attributes

A single- or double-quoted attribute value without an unescaped interpolation
sigil is a Pug attribute literal and is never parsed or translated, so HTMX,
Alpine and Tailwind values keep their quotes, braces, brackets, colons,
regexps and Windows paths verbatim (decision-15):

```pug
a(href="C:\Users\jorb" @click="re = /\d+/g" :class="open ? 'a' : 'b'") link
```

Pug class shorthand and repeated attributes are merged by the parser before
emission. Each merged fragment is translated: an all-literal merge stays one
literal (`div.foo.bar` -> `class="foo bar"`), while an expression fragment is
joined with the `print` built-in (`div.foo(class=Base)` ->
`class="{{ print (print "foo" " " .Base) }}"`).

#### Attribute-value interpolation

A quoted attribute value may contain server-side interpolation using the same
single Go expression language:

```pug
a(href="/items/#{item.id}" class="chip #{State}" data-id="item-#{item.id}") link
```

- `#{expr}` is the escaped form. Literal segments are HTML-escaped like a
  static attribute literal; each `#{expr}` segment is emitted as an
  `html/template` action inside the attribute, so html/template applies its
  attribute-context escaping: URL-bearing attributes are URL-filtered and
  normalized (an unsafe `javascript:` URL becomes `#ZgotmplZ`), `on*` handlers
  are JS-context-escaped, `style`/`srcset` use their filters, and plain
  attributes are entity-escaped. Because the segment is a direct action,
  html/template also honours typed values such as `template.JS` or
  `template.URL` in the attribute context.
- `!{expr}` is the explicit trusted form, emitted at that segment through
  `safeHTML`. It does not bypass html/template's attribute-context escaper:
  markup tags are stripped and values normalized, URL/CSS/JS filters still
  apply (an unsafe URL still becomes `#ZgotmplZ`), and a dynamic value cannot
  inject live markup. In XML output mode, interpolated attribute values go
  through `xmlAttr` and are always XML-escaped, including `!{}` values, so the
  document stays well-formed.
- Literal text around the sigils keeps decision-15 opacity (quotes, braces,
  brackets, colons and backslashes are not parsed as expressions); delimiter
  quotes decode as usual and a backslash-escaped `\#{...}`/`\!{...}` stays
  literal with the backslash dropped. A backtick value keeps `#{...}`/`!{...}`
  literal. Ordinary quoted values with no unescaped sigil take the unchanged
  opaque literal path.
- An unclosed interpolation, an empty `#{}`/`!{}`, an unterminated escaped
  interpolation, or an expression outside the documented Go subset is a
  source-located `*jade.Error` diagnostic with no emitted source.
  Interpolation applies to quoted attribute values only; mixin arguments keep
  their previous literal handling.
- An explicit `!=` on an interpolated attribute marks the merged value trusted,
  like any other `!=` attribute, and still goes through html/template's
  attribute-context escaper. With `&attributes(...)`, interpolated base
  attributes are rendered through `spreadAttrs` per segment: literal segments
  are HTML-escaped, `#{...}` segments use the attribute's context
  filtering/escaping, and `!{}` segments use trusted-attribute
  normalization/filtering, so a trusted segment does not relax escaping for
  its siblings. An explicit `!=` still marks the whole merged value trusted.

#### Attribute spread (`&attributes(...)`)

`&attributes(expr)` spreads a Go map onto the tag using the single Go
expression language:

```pug
div.foo(data-bar="foo")&attributes(Attrs)
```

The expression must evaluate to a Go map with string keys (`map[string]string`,
`map[string]any`, `map[string]bool`, named string key types, and so on). A
typed nil map is an empty spread. Values follow Pug attribute rules:

- `class` values from the tag's shorthand/explicit attributes come first,
  followed by spread class values in spread order, joined with a single space;
  a string slice value is flattened and false/nil/empty elements contribute
  nothing.
- A spread `id` overrides the tag's own id; a later spread id overrides an
  earlier one, and a false or nil spread id removes the id. Other duplicate
  attribute names are last-write-wins, so no duplicate HTML attribute is
  emitted.
- A boolean `true` renders boolean-style as `name="name"` (matching literal Pug
  booleans such as `checked`), while `false` and `nil` omit the attribute.
- Strings, numbers and string-like values are escaped in HTML attribute
  context using the same `html/template` attribute classification as a dynamic
  attribute: URL-bearing attributes (including `data-*` and namespaced forms
  such as `xlink:href`, plus the `src`/`uri`/`url` name heuristics) are
  scheme-filtered and URL-normalized (an unsafe `javascript:` becomes
  `#ZgotmplZ`), `on*` handlers are JS-string/JSON-escaped so data cannot become
  executable statements, `style` goes through `html/template`'s conservative
  CSS value filter (`ZgotmplZ` on rejection), and `srcset` is filtered per
  candidate. `template.URL`, `template.CSS`, `template.JS` and
  `template.Srcset` values are explicitly trusted by the app. Static quoted
  attribute literals on the tag stay opaque/verbatim as documented above.
- The output is deterministic with no JavaScript: class first, then id, then the
  remaining attributes sorted by name. Spread expressions resolve `each` and
  mixin bindings like any other expression. The tag's own attributes keep their
  existing modes when a spread is present: quoted literals stay opaque,
  dynamic `!=` values keep html/template's trusted-HTML attribute handling, and
  static `!=` class/id literals stay raw.

A statically non-map value (a string, number, bool or nil literal, or a scalar
arithmetic/comparison expression) is a compile-time `*jade.Error` diagnostic
with no emitted source. A dynamic non-map value, non-string map key, invalid
attribute name, or unsupported value type (struct, nested map, ...) is an
execution error from the emitted `spreadAttrs` helper, so template execution
fails loudly instead of emitting wrong HTML.

Emitted source for a spread uses `spreadAttrs` and `list`, both in
`RuntimeFuncMap()`. Merge the runtime func map before parsing emitted source as
usual. The executable fixture is `testdata/matrix/attr-spread.pug`, covered by
`jade_matrix_test.go` and `jade_attr_spread_test.go`.

Backtick attribute values are Go raw strings, not `${...}` interpolation: use
string concatenation or a helper function instead.

### Composed templates

Included and extended files are compiled in the same language, so an expression
diagnostic raised inside one of those files names that file and its own line and
column, not the page that pulled it in.

### Go semantics, not JavaScript

- Numbers keep their Go dynamic types. Operands must have the same type:
  `int64` and `int` do not mix, and `int` and `float64` do not mix. `Price * 2`
  is a mismatch when `Price` is `float64`; write `Price * 2.0`. This mirrors
  Go's typed arithmetic instead of JavaScript coercion. (Go's untyped
  constants are typed by html/template before a helper sees them.)
- Integer `/` truncates, integer `%` is a remainder, and integer division or
  modulo by zero is an execution error.
- `%` is not defined for floats. `-` on an unsigned value wraps, as it does in
  Go.
- String `+` concatenates. No other arithmetic operator accepts strings.
- `&&`, `||` and `!` use `html/template` truthiness and short-circuiting
  (`PLAN.md` §4.5), not JavaScript truthiness. They are the template `and`,
  `or` and `not` built-ins, so `&&`/`||` return an operand rather than a typed
  Go bool and accept non-boolean operands. Use a comparison when a typed bool
  or a strict check is required.
- The ternary condition must be a Go `bool`; a non-boolean value is an
  execution error. A ternary is an ordinary function call, so both branches are
  evaluated before the helper chooses one: keep error-free, side-effect-free
  expressions in both branches.
- Functions are named funcs in the template `FuncMap`. A call is a function
  call, never an implicit data field: `button_class(...)` is a func and
  `brand` is `.brand`. Type conversions such as `int(Count)` are calls too;
  there is no conversion syntax, so they fail unless the caller registers such
  a func.
- Single-quoted values are Pug string literals and are converted to Go string
  literals. Double-quoted and backtick literals follow Go syntax. Rune literals
  are not supported. A bare `nil` is accepted as an operand (for example
  `X == nil`) but is not a useful standalone value; rendering it is an
  execution error.

### Unsupported expressions

An expression outside the subset fails compilation with a source-located
`*jade.Error` (file, line, column) and returns no template source:

- closures and function literals;
- statements or assignments (`value := 1`);
- composite literals (`[]int{1, 2}`), map/struct/interface type expressions,
  pointers and type assertions;
- selectors on a literal or predeclared value (`"abc".Len`, `true.Name`);
- variadic call spreads (`f(xs...)`) and three-index slicing (`a[1:2:3]`);
- JavaScript operators and semantics, `while`, and arbitrary code execution.

`while` stays a source-located v1 diagnostic; any future while-loop
implementation belongs to Lua L2/L3 (decision-19, m-7 TASK-22).

Index and slice expressions are **supported** through `index`/`slice`; they are
not rejected and are never emitted as invalid Go template syntax.

Example diagnostic:

```text
views/page.pug:3:5: unsupported expression "[]int{1, 2}": composite literals are not supported; pass data or call a helper function
```

The executable fixtures under `testdata/expressions` cover operators,
selectors, calls, index/slice, ternary, interpolation, attributes, `each`,
mixins, includes/extends, trusted output and diagnostics; `case` coverage lives
in `testdata/matrix/case.pug` and `jade_case_test.go`.

## `case` / `when` / `default`

`case` is a server-side switch, not JavaScript. It compiles to an equality
chain over one captured value and `html/template` selects the branch when the
template executes:

```pug
case Status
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
- `when` values are expressions in the one expression language (single-quoted
  values are Pug strings). They resolve `each` and mixin variables through the
  binding pass, and a nested `case` inherits the enclosing scope. A malformed
  case head or `when` value outside the supported subset is a compile-time
  diagnostic with the `when` line.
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

## Mixins

Mixins are compile-time inlined. Fixed parameters bind in the mixin's scope,
and a final `...rest` parameter receives zero or more trailing arguments as one
template-data list:

```pug
mixin list(id, ...items)
  ul(id=id)
    each item in items
      li= item

+list('empty')
+list('many', 'a', 'b', 'c')
+list('mixed', Value, Count, Items[0])
```

Semantics:

- Arguments use the single Go expression language and are translated in the
  caller's scope, like any other expression. Fixed parameters keep their
  existing binding and default-value behaviour.
- The rest parameter binds through `list(...)`, a `RuntimeFuncMap` helper that
  returns the trailing argument values as a template-data slice. Zero trailing
  arguments bind an empty slice. The rest name is an ordinary template
  variable inside the body, so it works in `each`, `len(...)`, index/slice,
  interpolation, attributes and other expressions, and it composes with mixin
  blocks. The template must merge `RuntimeFuncMap()` when it uses a rest
  parameter.
- A rest parameter must be the last parameter, must have a name, and cannot
  have a default value.
- Calling a mixin with too few required fixed arguments, or with extra
  arguments to a mixin that has no rest parameter, is a source-located
  `*jade.Error` with no emitted source. A missing parameter with a declaration
  default still uses that default, and a rest parameter accepts any number of
  trailing arguments.
- Rest values are ordinary server-side template data; no JavaScript is
  generated or executed.

The matrix row is proven by `testdata/matrix/mixin-rest.pug` (executed by
`jade_matrix_test.go`) plus `jade_mixin_rest_test.go`.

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
  still uses. Like any Pug expression, the block content is translated with the
  single expression language.
- Bare `block` is only the mixin placeholder inside a mixin definition. Outside
  one it is a diagnostic (a template-inheritance block needs a name), as are a
  `block` presence test outside a mixin, a named template-inheritance block
  declared inside a mixin definition, `else if block`, and the `else if` shape
  above. Every malformed use is a source-located `*jade.Error` with no emitted
  source. Only the statement forms are placeholders: a bare `block` operand
  (`= block`, `div(title=block)`, `each x in block`, `case block`,
  `when block`, `+inner(block)`) is an ordinary data identifier, because bare
  identifiers map to the data root, so `= block` reads `.block`. `if block` /
  `unless block` keep their presence meaning, and only when `block` is not a
  declared binding.

The matrix row is proven by `testdata/matrix/mixin-block.pug` (executed by
`jade_matrix_test.go`) plus `jade_mixin_block_test.go`; no runtime helper and no
JavaScript is involved.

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
- A quoted attribute value containing `#{...}` or `!{...}` uses attribute-value
  interpolation (see [Attributes](#attributes)): `#{...}` segments stay
  contextually escaped and `!{...}` segments use `safeHTML` while remaining
  subject to html/template's attribute-context escaper. Other quoted values
  remain opaque client-side text; a backtick value keeps `#{...}`/`!{...}`
  literal when those characters are intended. Backslash-escaped interpolation
  (`\#{...}` or `\!{...}`) is literal in both text and quoted attribute
  values: the backslash is dropped and the interpolation text renders without
  being evaluated. An unterminated escaped interpolation is a source-located
  diagnostic; literal characters are still escaped normally in attribute and
  XML contexts.
- `safeHTML` is part of `RuntimeFuncMap`; a consumer that renders source using
  `!{}` or `!=` must merge it.

## XML output

`html/template` is HTML-contextual: it escapes a literal `<?xml ...?>`
processing instruction, applies HTML URL/CSS/JS filters to dynamic attributes,
and treats `script`/`style` as raw text contexts. XML output is therefore an
explicit compiler mode, orthogonal to the single Go expression language:

```go
compiler := jade.New(fsys, jade.WithOutputMode(jade.OutputXML))
compiled, err := compiler.Compile("feed.pug", source)
```

`OutputHTML` is the default and keeps every existing behavior unchanged.
`OutputXML` changes only doctype and value/attribute escaping; parsing, scope
binding, expressions, `if`/`each`/`case`, mixins, includes and `extends` are
the same. Package-level `Parse` and `Preprocess` remain HTML mode; use a
`Compiler` with `WithOutputMode(OutputXML)` for XML templates.

Supported in XML mode:

- `doctype xml` emits a real processing instruction:
  `<?xml version="1.0" encoding="utf-8"?>` (emitted as trusted text so
  html/template does not HTML-escape it). `doctype xml` in HTML mode, and
  `doctype xml` with arguments in either mode, are source-located diagnostics.
- Pug elements, nesting, shorthand, literal attributes and expressions emit
  XML elements and quoted attributes. HTML void tag names still self-close
  (`<link .../>`), which is well-formed XML.
- Static Pug text and quoted attribute literals are XML-escaped at compile time
  with `encoding/xml` rules (`&`, `<`, `>`, quotes, tabs and newlines). Dynamic
  `= expr` and `#{expr}` text goes through the `xmlText` helper; dynamic
  attributes are emitted as whole `name="..."` attributes through `xmlAttr`,
  which returns `template.HTMLAttr`. Both helpers XML-escape values and mark
  them trusted so html/template's HTML contextual escaper does not re-escape or
  HTML-filter them. `xmlText` passes a `template.HTML` value through raw,
  matching the explicit trusted marker; `xmlAttr` always XML-escapes its value.
- Raw lines (`<...`) and raw includes (`.js`, `.css`, `.tpl`, `.md`) are
  emitted as trusted raw XML fragments, so processing instructions, CDATA and
  pre-escaped markup can be written deliberately. They are not re-parsed as
  template actions.
- `!=`/`!{}` and `safeHTML` remain the explicit trusted-raw escape hatch in
  text outside RCDATA elements; the author owns XML well-formedness there. A
  quoted attribute literal with `!=` stays author-written raw static text as in
  HTML mode; use `=` for XML-escaped literals. Buffered `//` comments are
  preserved as XML comments when their content contains no `--` and does not
  end with `-`.

Unsupported constructs fail with a source-located `*jade.Error` and return no
source instead of emitting silently wrong XML:

- HTML raw-text elements `script` and `style` (html/template switches to
  JS/CSS escaping there, which is not XML escaping);
- nested element tags, raw markup lines/includes, comments, or trusted raw
  `!=`/`!{}` output inside `title` or `textarea` (html/template treats them as
  RCDATA and escapes tags/raw output);
- element names html/template would not parse as a tag (they must start with an
  ASCII letter; use a raw XML line for other XML names);
- filters (filter output is trusted HTML, not guaranteed well-formed XML);
- `&attributes(...)` (attribute spread follows HTML attribute rules);
- attribute names that are not valid XML names (for example `@click` or
  `:class`).

XML output mode requires `RuntimeFuncMap()` for `xmlText`, `xmlAttr` and
`safeHTML`. The executable fixture is `testdata/matrix/xml.pug`, covered by
`jade_matrix_test.go` and `jade_xml_test.go`; the rendered XML is validated
with stdlib `encoding/xml`.

## Frontend attribute preservation (decision-15)

HTMX, Alpine, and Tailwind attribute names and values are client-side syntax.
The compiler passes them through and never evaluates client JavaScript:

- every attribute name is emitted as written, including `hx-*`, `x-*`,
  `@click`, `:class`, `x-on:...`, and `hx-on::...`;
- Tailwind arbitrary values keep their brackets, parentheses, colons, and
  quotes;
- a quoted value is one value: quotes, braces, brackets, parentheses, and
  colons inside it do not split or end it. A backslash escapes the delimiter
  quote and is decoded again, because HTML has no backslash escapes. Apart
  from the escaped-interpolation form below, only the delimiter is decoded, so
  a backslash before the other quote character survives for client-side
  JavaScript. A quoted value cannot end in a lone backslash: it escapes the
  closing quote and is reported as an unterminated attribute list;
- HTML entity encoding is the only transformation of a single- or
  double-quoted value without interpolation, so the browser decodes the exact
  value the template author wrote. The `!=` form is emitted without it;
- such a value is emitted as attribute text, not converted into a
  `{{ print ... }}` action, so client expressions are never parsed, translated,
  or evaluated by the compiler. The emitted text is template source: a value
  that literally contains `{{ ... }}` is a template action;
- a quoted value containing `#{...}` or `!{...}` is explicit server-side
  attribute-value interpolation (see [Attributes](#attributes)), not client
  syntax; a backslash-escaped `\#{...}`/`\!{...}` is literal value text (the
  escape backslash is dropped);
- `testdata/frontend/interop.pug` is the executable fixture.
  `jade_frontend_test.go` compiles it, parses the emitted source, renders it,
  and asserts every attribute name and decoded value.

## Filters

Pug filters (`:name`) run registered **server-side Go functions at template
compile time**. They are not JavaScript, are never evaluated in the browser or
by `html/template`, and they do not generate Go code.

```pug
div#readme
  :markdown
    # Title

    A **bold** paragraph.
```

A filter block may be written inline (`:markdown **bold**`) or indented below
the filter line. The body is dedented by its common indentation (preserving
relative indentation such as nested Markdown lists); optional raw arguments
from `:name(args)` and a subfilter name from `:name:sub(args)` are passed to
the registered filter.

The built-in `:markdown` filter renders CommonMark to HTML with
[`github.com/yuin/goldmark`](https://github.com/yuin/goldmark) in its default
safe mode: raw HTML in the Markdown source is omitted rather than passed
through. `:markdown` accepts no arguments or subfilters.

Filter output is trusted compile-time HTML (`template.HTML`) inserted through
`safeHTML`:

```html
{{ safeHTML ("<h1>Title</h1>\n") }}
```

That means the output renders as markup (merge `RuntimeFuncMap()` as usual) but
is never re-parsed as template source, so `{{ ... }}` inside Markdown stays
literal data. No JavaScript execution or Go code generation is involved.

### Filter registry

The registry is per-`Compiler` and has no mutable global state. Every compiler
starts with the built-in `:markdown` filter; `New(nil)` still uses the OS
filesystem and the built-in registry. Package-level `Parse`/`Preprocess` use
the built-in registry and cannot be mutated globally.

```go
type FilterInput struct {
	Body      string // dedented inline or block body
	Args      string // raw text inside optional `:name(args)` parentheses
	Subfilter string // name from optional `:name:sub(...)`
}

// Filter returns trusted HTML rendered at compile time.
type Filter func(FilterInput) (template.HTML, error)

func WithFilter(name string, filter Filter) Option

func WithFilters(filters map[string]Filter) Option
```

```go
compiler := jade.New(fsys,
	jade.WithFilter("badge", func(in jade.FilterInput) (template.HTML, error) {
		return template.HTML("<span class=\"badge\">" + strings.ToUpper(in.Body) + "</span>"), nil
	}),
)
```

- `WithFilter` registers or replaces one name; `WithFilters` copies a map of
  them. Empty names and nil filters are ignored.
- The registration is copied into the compiler at construction, so later map
  mutations do not leak. Filters are shared with included/extended templates
  compiled by that compiler and are isolated from other compilers.
- A filter that returns an error (or panics) fails compilation with a
  source-located `*jade.Error` at the filter statement and no emitted source;
  a filter error is preserved as the diagnostic's `Err` cause.
- Unknown filter names fail with a source-located `*jade.Error` naming the
  filter; they never render silently.
- `:go` remains reserved and rejected with the decision-7 diagnostic even if a
  filter is registered under that name. Go code generation is retired and no
  JavaScript is executed.

The executable fixtures are `testdata/matrix/filter-markdown.pug` (the filters
row in [`compatibility.md`](compatibility.md)) and
`testdata/unsupported/filter-unknown.pug` (unknown-filter diagnostic), backed
by `jade_filter_test.go`.

## Includes and extends

Include resolution is implemented over `io/fs`:

- paths resolve relative to the including template;
- an extensionless `include`/`extends` resolves to `<path>.pug` first, then
  `<path>.jade` (decision-12);
- `.js`, `.css`, `.tpl`, and `.md` includes are inlined verbatim; other
  extensions are rejected with a diagnostic;
- filters are server-side Go run at compile time: `:markdown` is built in,
  unknown filters are source-located diagnostics, and `:go` is retired with
  codegen (see [Filters](#filters));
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
- `TestPublicAPIExpressionModel` — the single expression language on `Parse`,
  `Preprocess`, `Compile` and `Compiler.Preprocess`, with `RuntimeFuncMap`
  execution;
- `TestPublicAPISafeHTML` — the marker, the `RuntimeFuncMap` helper and the
  escaped/unescaped boundary;
- `TestPublicAPICompiler` — `New`, `WithDir`, `Compile`, `.pug` includes and
  raw includes;
- `TestPublicAPIErrors` — source-located `*jade.Error` values, wrapped
  `fs.ErrNotExist` and the include extension policy;
- `TestPublicAPIRuntimeFuncMap` — documented helpers, fresh maps and app-func
  merging.

Every positive-path test that emits source parses it with stdlib
`html/template` and executes it; the error-path test asserts that a failed
compile returns no source. The fixture tests under `testdata/` add the full Pug
subset, frontend attribute, attribute-spread and expression coverage;
`jade_attr_spread_test.go` covers spread merge/escaping/boolean semantics and
compile-time/runtime diagnostics; `jade_filter_test.go` covers the built-in
`:markdown` filter, per-compiler registry (`WithFilter`/`WithFilters`),
unknown-filter and filter-error diagnostics, the retired `:go` filter, and the
no-JavaScript/no-template-reevaluation boundary. `jade_xml_test.go` covers XML
output mode, `encoding/xml` validation, escaping, composition and diagnostics.
`jade_attr_interpolation_test.go` covers attribute-value interpolation escaping
boundaries, scope/delimiter cases, XML, spread composition, diagnostics and the
no-JavaScript boundary.
See `README.md` for the fixture command.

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

- Compatibility matrix: [`compatibility.md`](compatibility.md)
- Design and support matrix: [`PLAN.md`](../PLAN.md)
- Fixture suite: [`README.md`](../README.md#executable-fixture-suite)
- Decision map: [`decision-map.md`](decision-map.md)
- Backlog: `.backlog/`
