---
id: TASK-19
title: Implement attribute-value interpolation
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 leaves interpolation inside quoted attributes unsupported. Add server-side interpolation in attribute values with correct contextual escaping.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Quoted attribute values containing interpolation compile and execute
- [ ] #2 Interpolated values are escaped for the attribute context
- [ ] #3 Unclosed or malformed interpolation produces diagnostics
- [ ] #4 Executable fixtures cover URL, class, and data attributes
<!-- AC:END -->
