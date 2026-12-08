---
id: decision-16
title: B is an explicit, documented Go-expression subset; A remains the default
date: '2026-12-08T22:57:00Z'
status: proposed
---

## Context

Dialect A uses Go template actions and is the default. A Pug-like surface can
also translate a documented subset of Go expressions to template funcs, but
that must not silently change A's semantics or become JavaScript.

## Decision

B is an explicit, documented Go-expression subset. A remains the default. B
supports the documented arithmetic, comparison, boolean, selector, call and
ternary subset using Go semantics, with explicit diagnostics for unsupported
expressions. B is selected explicitly, not inferred.

## Consequences

- A-mode output is unchanged when B is off.
- B requires a documented `RuntimeFuncMap` and execution tests.
- No JavaScript truthiness, coercion, `while`, closures or codegen is added.
- This record is proposed; its coverage and exact syntax remain open.
