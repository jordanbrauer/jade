---
id: TASK-12
title: Implement Pug mixin blocks
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 12000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects mixin blocks with a diagnostic. Add block content, nested blocks, and interaction with mixin arguments.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A mixin block receives and renders caller block content
- [ ] #2 Nested mixin blocks and block content inside each/if render correctly
- [ ] #3 Mixins without a block keep current behavior
- [ ] #4 Executable fixtures cover nested blocks and no JavaScript execution
<!-- AC:END -->
