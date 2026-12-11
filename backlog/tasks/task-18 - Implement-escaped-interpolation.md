---
id: TASK-18
title: Implement escaped interpolation
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 rejects backslash-escaped interpolation. Add literal interpolation syntax without evaluating it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Backslash-escaped interpolation renders the literal interpolation text
- [ ] #2 Escaped and unescaped interpolation are distinguished in fixtures
- [ ] #3 Malformed escapes produce diagnostics
- [ ] #4 Executable fixtures cover text and attribute contexts
<!-- AC:END -->
