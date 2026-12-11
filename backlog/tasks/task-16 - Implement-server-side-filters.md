---
id: TASK-16
title: Implement server-side filters
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred by decision-17 and TASK-4. v1 rejects all filters. Add a documented server-side filter registry; implement :markdown first, keep :go retired, and keep filters in Go rather than JavaScript.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 :markdown renders Markdown to HTML through a server-side filter
- [ ] #2 The filter registry is documented and extensible; unknown filters fail with file/line diagnostics
- [ ] #3 :go remains unsupported and no Go code generation is introduced
- [ ] #4 Executable fixtures cover markdown and filter errors
<!-- AC:END -->
