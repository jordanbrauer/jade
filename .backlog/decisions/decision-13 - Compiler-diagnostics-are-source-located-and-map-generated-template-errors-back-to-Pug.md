---
id: decision-13
title: >-
  Compiler diagnostics are source-located and map generated-template errors back
  to Pug
date: '2026-12-08T22:57:00Z'
status: accepted
---

## Context

Compiler errors can point at the Pug source, but errors raised later by
`html/template` refer to the generated template text. Users need to map those
errors back to the original template and line.

## Decision

Compiler diagnostics are source-located. Compilation errors report the Pug
template, line and, where practical, column. Generated-template parse/execute
errors are mapped back to the originating Pug file and line where the emitted
source retains a source map or equivalent line mapping. Unmapped positions are
reported honestly rather than silently attributed to the wrong line.

## Consequences

- The emitter must preserve enough source provenance to build a line map.
- The compiler API must expose mapped errors without panicking or writing
  diagnostics into rendered output.
- Tests cover compile-time failures and runtime template failures.
- The exact typed-error shape and hex/view adapter remain implementation
  details; this record does not settle them.
