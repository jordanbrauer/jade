---
id: decision-11
title: >-
  Views are untyped templates: no page/include marker, the caller chooses what
  to render
date: '2026-12-08T22:57:00Z'
status: accepted
---

## Context

The compiler emits plain `html/template` source. Earlier planning left open how a
template file would be marked as a page versus an include/layout so that
`hex/view` could avoid loading duplicate definitions. That marker would leak a
view-engine concern into the compiler and complicate theme overlays.

## Decision

Views are untyped templates. Every `.pug` (or legacy `.jade`) file is an
ordinary template; there is no page/include marker, frontmatter flag, or
compiler-owned routing metadata. `include`/`extends` composition happens at
compile time, and the caller decides which compiled template to render.

Layouts and include files are conventions, not compiler metadata.

## Consequences

- The compiler API has no page/include option and `hex/view` does not need a
  marker convention.
- Include/base files can still be loaded as templates; the caller simply does
  not render them directly.
- Tests must cover rendering a child template that extends a base and verify
  that no duplicate top-level definition is emitted.
- `docs/hex-integration.md` must not require a page/include distinction.
