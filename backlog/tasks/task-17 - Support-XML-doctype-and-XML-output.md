---
id: TASK-17
title: Support XML doctype and XML output
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 rejects doctype xml because html/template escapes processing instructions. Add an explicit XML output path or document a safe alternative before implementing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doctype xml emits a valid XML declaration
- [ ] #2 XML content is escaped correctly for text and attribute contexts
- [ ] #3 Unsupported XML constructs fail with diagnostics
- [ ] #4 Executable fixtures cover XML output
<!-- AC:END -->
