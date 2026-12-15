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
errors. v1 supports one built-in server-side filter, `:markdown` (TASK-16),
plus a documented per-Compiler filter registry; unknown filters fail with
source-located diagnostics. `:go` is retired with code generation and is
rejected even if registered.

## Consequences

- Tests cover relative paths, raw files, missing includes, cycles, `:markdown`
  rendering, unknown-filter diagnostics and the retired `:go` filter.
- Unsupported filters fail with source-located diagnostics.
- The raw-extension list is settled at `.js`, `.css`, `.tpl`, and `.md`.
- Accepted 2026-12-11; amended 2026-12-15 after TASK-16 shipped `:markdown` and
  the per-Compiler filter registry. TASK-5 and TASK-4 remain unblocked.
