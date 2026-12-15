---
id: decision-18
title: >-
  Use one expression language: B-style Go expressions; remove A and dialect
  configuration
date: '2026-12-12T17:28:00Z'
status: accepted
---
## Context

A/B dialect selection was a de-risking scaffold: A (raw Go template actions) first,
then B (an Amber-style Go-expression translator) as an optional layer. The fork is
a rewrite, not a compatibility project, and the dialect knob leaked a development
detail into the public API. It also made every expression path, fixture and doc
carry two models.



## Decision

There is one expression language: the B-style Go-expression model. It is always
on, with no dialect option or consumer selection. Bare identifiers resolve to the
data root, `$name` is a template variable, operators translate to runtime helpers,
selectors and calls are supported, bracket access translates to `index`/`slice`,
and a simple ternary is translated. Unsupported expressions are source-located
diagnostics. This is Go semantics, not JavaScript. The compiler still emits
`html/template` source, and `RuntimeFuncMap`/`safeHTML` remain part of the helper
surface.



## Consequences

- `Dialect`, `DialectA`, `DialectB`, `ParseDialect` and `WithDialect` are removed.
- Raw A expressions (`.Field`, Go template actions such as `printf`/`eq`) are no
  longer a separate language; fixtures and docs migrate to the single model.
- There is no configuration knob and no A/B compatibility promise.
- `RuntimeFuncMap` remains required for helpers, including `safeHTML`.
- The change is compiler-wide but does not add JavaScript execution, Go codegen,
  or any deferred m-6/m-7 feature.

