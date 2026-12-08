---
id: decision-12
title: >-
  Canonical extension is .pug with Pug syntax; .jade remains a compatibility
  alias
date: '2026-12-08T22:57:00Z'
status: accepted
---

## Context

Pug is the current name for the language; Jade is its former name. The fork,
module and package keep the `jade` name for continuity, but new documentation
and examples should use the current extension.

## Decision

`.pug` is the canonical extension and Pug syntax. `.jade` remains a
compatibility alias and is accepted wherever `.pug` is accepted. The module and
package names remain `github.com/jordanbrauer/jade` and `jade`.

## Consequences

- New docs, examples and tests use `.pug` first; `.jade` remains covered as an
  alias.
- `hex/view` may register both extensions through the same preprocessor.
- The upstream `.jade` fixtures remain useful compatibility coverage.
- No module/package rename is implied.
