---
id: TASK-15
title: Implement attribute spread with &attributes
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects &attributes. Add map attribute spreading and class/id merge semantics.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 &attributes(map) emits each entry as an attribute
- [ ] #2 class and id merges follow Pug semantics
- [ ] #3 Escaping and boolean attributes behave correctly
- [ ] #4 Executable fixtures cover spread and diagnostics for non-map values
<!-- AC:END -->
