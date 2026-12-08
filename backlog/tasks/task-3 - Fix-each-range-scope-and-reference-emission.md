---
id: TASK-3
title: Fix each/range scope and reference emission
status: To Do
assignee: []
created_date: '2026-12-08T22:41:00Z'
labels:
  - compiler
  - bug
milestone: m-1
dependencies:
  - TASK-1
type: task
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Joker/jade emits loop variables in comments, producing invalid html/template ({{/* name, user */}}{{ range users }}). The binding pass must declare unique template variables for each/range, rewrite references in loop bodies, and handle nested loops and mixins without corrupting strings or field names.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each val in items emits a valid range with a bound variable and works when executed.
- [ ] #2 each val, key in items binds both variables with the correct order and scopes them to the loop body.
- [ ] #3 Nested loops and loops inside if/else use unique variables and render correctly.
- [ ] #4 References inside string literals, comments, and field names are not rewritten.
- [ ] #5 Regression tests execute the rendered templates, not only golden text.
<!-- AC:END -->
