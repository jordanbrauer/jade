---
id: TASK-14
title: Implement rest mixin parameters
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects rest mixin parameters. Add variadic mixin arguments and binding.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A mixin with ...rest receives zero or more trailing arguments
- [ ] #2 Rest parameter values are template data and bind correctly in the mixin body
- [ ] #3 Too few or too many arguments produce diagnostics
- [ ] #4 Executable fixtures cover rest arguments
<!-- AC:END -->
