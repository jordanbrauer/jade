---
id: decision-17
title: 'Include and filter policy is explicit: raw extensions, filters, and cycles'
date: '2026-12-08T22:57:00Z'
status: proposed
---

## Context

Includes can reference Pug templates or raw assets. Filters (such as the former
`:go` codegen filter) can pull arbitrary behaviour into the template language.
The compiler needs an explicit, testable policy rather than inheriting all
upstream behaviour.

## Decision

Include and filter policy is explicit: relative includes resolve through the
caller-supplied `fs.FS`; `.pug`/`.jade` includes are parsed and composed; raw
extensions are copied as text; filters are limited to a documented set; missing
includes and cycles are errors. The `:go` codegen filter is not supported.

## Consequences

- Tests cover relative paths, raw files, missing includes, cycles and filters.
- Unsupported filters fail with source-located diagnostics.
- The exact filter set and raw-extension list remain open.
- This record is proposed; the support matrix and TASK-4 should reflect the
  settled policy before implementation.
