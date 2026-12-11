---
id: TASK-8
title: Add the optional B Go-expression dialect
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T20:15:00Z'
labels:
  - compiler
  - expressions
milestone: m-3
dependencies:
  - TASK-1
references:
  - decision-16
type: task
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After dialect A is correct, add an Amber-style Go-expression front end that translates a documented Go expression subset to template funcs. B is explicit and optional; A output is unchanged when B is off.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 B supports arithmetic, comparisons, boolean logic, parentheses, selectors, calls, and a simple ternary using Go semantics.
- [ ] #2 Bare identifiers map to the data root or scoped variables only in B mode; A mode behavior is unchanged.
- [ ] #3 Unsupported expressions (index/slice, closures, statements) produce explicit diagnostics or documented helper calls.
- [ ] #4 Runtime helpers are available through a documented RuntimeFuncMap and covered by execution tests.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Blocked until decision-16 (B expression subset) moves from proposed to accepted.

Groom 2026-12-11: decision-16 accepted with bracket access translated via index/slice helpers; task unblocked.
<!-- SECTION:NOTES:END -->
