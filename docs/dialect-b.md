# Dialect B: the Go-expression subset

**Status:** implemented in TASK-8; selected explicitly.

Dialect A (the default) writes Go template actions directly in Pug source:
`.Title`, `$var`, `if gt (len .Items) 0`, `printf "%s" .Name`.

Dialect B is an optional Amber-style front end for authors who prefer
Go-looking expressions: `Title`, `Count + 1`, `Count > 2 ? "many" : "few"`.
It is **not JavaScript** and it does not add JavaScript semantics, closures,
statements, code generation or `while`. The compiler translates the documented
subset to `html/template` function calls, so `html/template` still parses,
escapes and executes the result.

Dialect A remains the default. A template is never inferred into B, and A-mode
output is unchanged when B is off.

## Selecting the dialect

Package-level compilation:

```go
compiled, err := jade.ParseDialect("page.pug", source, jade.DialectB)
```

FS-aware compilation:

```go
compiler := jade.New(fsys, jade.WithDir("views"), jade.WithDialect(jade.DialectB))
compiled, err := compiler.Compile("pages/home.pug", source)
```

`jade.Parse`, `jade.Preprocess` and `jade.New(fsys)` stay on dialect A. An
included or extended file inherits the dialect of the template that pulled it
in. An unknown dialect value is a `*jade.Error`, not a silent fallback.

## Runtime funcs

B source needs the compiler helpers registered before the emitted source is
parsed:

```go
tmpl := template.New(name).
    Funcs(jade.RuntimeFuncMap()). // safeHTML, add, sub, mul, div, mod, neg, pos, ternary
    Funcs(appFuncs)               // Upper, button_class, ...

compiled, err := jade.ParseDialect(name, source, jade.DialectB)
tmpl, err = tmpl.Parse(compiled)
```

`RuntimeFuncMap()` returns a fresh `template.FuncMap` on every call, so a
caller can add to or override it without affecting another template set.
`safeHTML` is the decision-14 marker shared with dialect A: B emits it for
`!{}` and `!=`, so the same map merge is required even for A templates that use
an unescaped form. Comparisons and boolean logic use the `html/template`
built-ins (`eq`, `ne`, `lt`, `le`, `gt`, `ge`, `and`, `or`, `not`), and bracket
access uses the built-ins `index` and `slice`, so those are not duplicated in
the map.

### Unescaped output

B uses the same trusted-output boundary as A (decision-14): `#{...}`/`=` stay
escaped, while `!{...}`/`!=` emit `{{ safeHTML (...) }}`. The value is rendered
as HTML text; html/template still JS/CSS-escapes it in a `script`/`style`
context and still applies its attribute-context escaper to unescaped attribute
values. In an attribute, `title!=Markup` emits `safeHTML` but cannot inject live
markup. Interpolation inside a quoted attribute value (`#{...}`/`!{...}`) is
deferred to m-6 TASK-19 and is a source-located diagnostic.

## Translation

| B source | Emitted template expression |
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

Bare identifiers map to the data root exactly like `.Name` in dialect A.
Identifiers bound by `each` and mixin parameters map to their `$` template
variables. `$name` is always left as a template variable; B does not reinterpret
it as a data field. Inside `each`, Go's `range` rebinds dot to the current
element (the same as dialect A), so write `$.Root` when the template root is
needed from inside a loop.

Mixin block content follows the selected dialect too: the content passed to a
`block` placeholder is translated as B expressions, even though it is written at
the call site. A bare `block` in dialect B is an ordinary data identifier
(`= block` reads `.block`); it is not the placeholder. `if block` /
`unless block` are compile-time presence tests inside a mixin definition in both
dialects, but only when `block` is not a binding in that scope; a loop variable
or mixin parameter named `block` keeps its ordinary meaning there.

### Attributes

A single- or double-quoted attribute value is a Pug attribute literal, exactly
as in dialect A. B never parses or translates it, so HTMX, Alpine and Tailwind
values keep their quotes, braces, brackets, colons, regexps and Windows paths
verbatim (decision-15):

```pug
a(href="C:\Users\jorb" @click="re = /\d+/g" :class="open ? 'a' : 'b'") link
```

Pug class shorthand and repeated attributes are merged by the parser before
emission. B translates each merged fragment: an all-literal merge stays one
literal (`div.foo.bar` -> `class="foo bar"`), while an expression fragment is
joined with the `print` built-in (`div.foo(class=Base)` ->
`class="{{ print (print "foo" " " .Base) }}"`).

Backtick attribute values are Go raw strings in B, not A-style `${...}`
interpolation: B does not expand `${...}`. Use string concatenation or a helper
function instead.

### Includes and extends

Included and extended files inherit the selecting template's dialect. A B
diagnostic raised inside one of those files names that file and its own line and
column, not the page that pulled it in.

### `case` / `when`

`case` is a server-side switch in both dialects, and B applies the same
translation to its head and its `when` values as to any other expression, so
bare identifiers and loop variables work:

```pug
case Status
  when "draft"
    p Draft
  when "live"
    p Live
  default
    p Other
```

That emits `{{ $__case1 := .Status }}{{ if eq $__case1 ("draft") }}...{{ else
if eq $__case1 ("live") }}...{{ else }}...{{ end }}`. A `when` value B cannot
translate (for example a function literal) is a source-located diagnostic at the
`when` line, not an execution error. See
[`compiler-api.md`](compiler-api.md#case--when--default) for the semantics both
dialects share.

## Go semantics, not JavaScript

- Numbers keep their Go dynamic types. Operands must have the same type:
  `int64` and `int` do not mix, and `int` and `float64` do not mix. `Price * 2`
  is a mismatch when `Price` is `float64`; write `Price * 2.0`. This mirrors
  Go's typed arithmetic instead of JavaScript coercion. (Go's untyped
  constants are typed by html/template before a B helper sees them.)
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
  `brand` is `.brand`. Type conversions such as `int(Count)` are calls too; B
  has no conversion syntax, so they fail unless the caller registers such a
  func.
- Single-quoted values are Pug string literals and are converted to Go string
  literals. Double-quoted and backtick literals follow Go syntax. Rune literals
  are not supported. A bare `nil` is accepted as an operand (for example
  `X == nil`) but is not a useful standalone value; rendering it is an
  execution error.

## Unsupported expressions

A B expression outside the subset fails compilation with a source-located
`*jade.Error` (file, line, column) and returns no template source:

- closures and function literals;
- statements or assignments (`value := 1`);
- composite literals (`[]int{1, 2}`), map/struct/interface type expressions,
  pointers and type assertions;
- selectors on a literal or predeclared value (`"abc".Len`, `true.Name`);
- variadic call spreads (`f(xs...)`) and three-index slicing (`a[1:2:3]`);
- JavaScript operators and semantics, `while`, and arbitrary code execution.

Index and slice expressions are **supported** through `index`/`slice`; they are
not rejected and are never emitted as invalid Go template syntax.

Example diagnostic:

```text
views/page.pug:3:5: dialect B expression "[]int{1, 2}": composite literals are not supported; pass data or call a helper function
```

## A stays the default

`jade.Parse`, `jade.Preprocess` and a compiler built without `WithDialect` emit
the dialect A form unchanged. The executable fixtures under
`testdata/v1`, `testdata/v2`, `testdata/each`, `testdata/frontend` and
`testdata/compiler` are the regression suite for that guarantee. Dialect B has
its own executable fixtures under `testdata/b`, including an include that proves
the dialect reaches composed files.

## See also

- `PLAN.md` §4.3 (expression rules) and Phase 3 (B).
- `docs/compiler-api.md` — compiler API and `RuntimeFuncMap`
  merging.
- `jade_bexpr.go` (translator), `jade_runtime.go` (helpers),
  `jade_bexpr_test.go` (execution tests).
