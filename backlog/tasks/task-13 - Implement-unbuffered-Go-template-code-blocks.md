---
id: TASK-13
title: Implement unbuffered Go-template code blocks
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects unbuffered - code. Add a documented Go-template action escape hatch, not JavaScript. Decide single-line vs block statements and diagnostics.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Single-line - actions emit valid html/template actions and execute
- [ ] #2 Unsupported JavaScript statements fail with file/line diagnostics
- [ ] #3 The documented boundary between Go-template actions and client JavaScript is clear
- [ ] #4 Executable fixtures cover assignment, if, and with flow
<!-- AC:END -->
