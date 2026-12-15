---
id: decision-19
title: Keep `while` unsupported in v1; Lua L2/L3 owns future while loops
date: '2026-12-15T03:45:00Z'
status: accepted
---
## Context

TASK-20 evaluated whether Pug `while expr` support should be a bounded Go
helper, Lua-backed, or stay unsupported in v1. Go `html/template` has no while
loop: it provides `range`/`if` structure and function calls, not mutable
variables or arbitrary statements. The single expression language
(decision-18) is a Go-expression subset with no assignment or statement
semantics, and `jade` does not generate Go or execute JavaScript (decision-1,
decision-7). A bounded Go helper would still need mutable loop state and a way
to emit body output per iteration through a callback the template cannot pass;
numeric or collection iteration is already covered by `each`/`for`. Arbitrary
control flow and statements are staged to Lua L2/L3 (decision-8, TASK-13),
where the render backend can own termination guards, capabilities and timeouts.

## Decision

v1 keeps `while` unsupported. Any `while expr` construct fails compilation with
the existing source-located `*jade.Error` diagnostic (`while is not supported;
use each ... in ... for iteration`) and returns no template source. No bounded
Go helper or Go-template action is added. Future while-loop support belongs to
Lua L2/L3 under decision-8: m-7 TASK-22 is the implementation follow-up, with a
bounded/terminating guard and the Lua capability/timeout policy.

## Consequences

- `testdata/unsupported/while.pug`, `jade_diagnostics_test.go` and
  `jade_fixture_test.go` keep proving the v1 rejection path (file, line,
  column, message, no emitted source); the fixture's deferred-task link moves to
  m-7 TASK-22.
- PLAN §4.4 keeps the `while` row deferred and points at m-7 TASK-22; the docs
  and decision map record decision-19.
- No JavaScript, Go code generation, mutable template state or new runtime
  helper is introduced.
- Lua L2/L3 work must design loop state, template data access,
  bounded/termination behavior, diagnostics and fixtures under TASK-22; no Lua
  backend is implemented by this decision.
