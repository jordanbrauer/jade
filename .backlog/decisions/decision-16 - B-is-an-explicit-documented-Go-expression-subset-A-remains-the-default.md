---
id: decision-16
title: B is an explicit, documented Go-expression subset; A remains the default
date: '2026-12-08T22:57:00Z'
status: superseded by decision-18
---

## Context

Dialect A uses Go template actions and is the default. A Pug-like surface can
also translate a documented subset of Go expressions to template funcs, but
that must not silently change A's semantics or become JavaScript.

## Decision

B is an explicit, documented Go-expression subset. A remains the default. B
supports arithmetic (`+ - * / %`), comparisons, boolean logic (`&& || !`),
unary operators, parentheses, selectors, calls, and a simple ternary using Go
semantics. Bare identifiers resolve to the data root; `$name` remains a
template variable. Bracket access (`items[0]`, `user["name"]`) is translated
through `index`/`slice` helpers rather than emitted as invalid Go template
syntax. Unsupported expressions (closures, statements, JavaScript semantics)
produce explicit diagnostics. B is selected explicitly, not inferred.

## Consequences

- A-mode output is unchanged when B is off.
- B requires a documented `RuntimeFuncMap` and execution tests.
- No JavaScript truthiness, coercion, `while`, closures or codegen is added.
- Accepted 2026-12-11 with TASK-8's subset plus bracket-access helper
  translation. TASK-8 is unblocked.
