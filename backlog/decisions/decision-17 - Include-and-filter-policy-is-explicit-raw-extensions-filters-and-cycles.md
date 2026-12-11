---
id: decision-17
title: 'Include and filter policy is explicit: raw extensions, filters, and cycles'
date: '2026-12-08T22:57:00Z'
status: accepted
---

## Context

Includes can reference Pug templates or raw assets. Filters (such as the former
`:go` codegen filter) can pull arbitrary behaviour into the template language.
The compiler needs an explicit, testable policy rather than inheriting all
upstream behaviour.

## Decision

Include and filter policy is explicit. Relative includes resolve through the
caller-supplied `fs.FS`; extensionless paths prefer `.pug` then `.jade`;
`.pug`/`.jade` includes are parsed and composed; `.js`, `.css`, `.tpl`, and
`.md` includes are copied verbatim as text; missing includes and cycles are
errors. Filters are not supported in v1: `:go` is retired with codegen, and
other filters including `:markdown` fail with a source-located diagnostic.

## Consequences

- Tests cover relative paths, raw files, missing includes, cycles and filter
  rejection.
- Unsupported filters fail with source-located diagnostics.
- The raw-extension list is settled at `.js`, `.css`, `.tpl`, and `.md`; no
  filters ship in v1.
- Accepted 2026-12-11. TASK-5 and TASK-4 are unblocked; `:markdown` is deferred
  to a later decision or task.
