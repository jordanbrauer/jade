---
id: TASK-11
title: Implement case/when/default
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects case with a diagnostic; add the construct after the compiler is stable. Decide equality-chain vs switch helper, support default and nested cases, and keep diagnostics source-located.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 case expr with when value/default compiles and executes for string, int, and bool values
- [ ] #2 Multiple when branches and a default branch render correctly
- [ ] #3 Unsupported case shapes fail with file/line diagnostics
- [ ] #4 Executable fixtures cover nested case and no JavaScript execution
<!-- AC:END -->
