---
id: decision-15
title: Preserve HTMX, Alpine, and Tailwind attributes and values verbatim
date: '2026-12-08T22:57:00Z'
status: proposed
---

## Context

The default hex stack uses HTMX, Alpine and Tailwind. Their attribute names and
values are opaque client-side syntax; a compiler that rewrites or
mis-tokenizes them is unusable for hex themes.

## Decision

Preserve HTMX, Alpine and Tailwind attribute names and values verbatim. This
includes `hx-*`, `x-*`, `@click`, `:class`, `x-on:`, `hx-on::`, and Tailwind
arbitrary values containing brackets, parentheses, colons and quotes. Client
JavaScript is never evaluated or rewritten server-side.

## Consequences

- A fixture covering the required attribute forms is part of the test suite.
- Attribute lexing must handle quoted values containing punctuation.
- This record is proposed; PLAN D15 records the same direction as accepted
  planning guidance. Its status should be reconciled before TASK-6 starts.
