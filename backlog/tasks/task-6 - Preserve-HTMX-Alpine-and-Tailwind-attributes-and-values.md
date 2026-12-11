---
id: TASK-6
title: Preserve HTMX, Alpine, and Tailwind attributes and values
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T20:15:00Z'
labels:
  - compiler
  - frontend
milestone: m-3
dependencies:
  - TASK-1
references:
  - decision-15
type: task
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The default hex stack relies on HTMX, Alpine, and Tailwind attribute syntax. The compiler must preserve opaque client-side expressions and arbitrary values verbatim; this is a hard prerequisite for hex adoption.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A fixture page with hx-*, x-*, @click, :class, x-on:, hx-on::, and Tailwind arbitrary values compiles, parses, and renders with every attribute name and value intact.
- [ ] #2 Quoted attribute values containing quotes, braces, brackets, parentheses, and colons parse as one value.
- [ ] #3 Client-side JavaScript is never evaluated or rewritten.
- [ ] #4 The fixture is part of the default test suite.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Blocked until decision-15 (attribute preservation) moves from proposed to accepted; PLAN D15 records the same direction.

Groom 2026-12-11: decision-15 accepted; task unblocked.
<!-- SECTION:NOTES:END -->
