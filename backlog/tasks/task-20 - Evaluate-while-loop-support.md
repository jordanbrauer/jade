---
id: TASK-20
title: Evaluate while-loop support
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: spike
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 rejects while because Go templates have no while. Evaluate a bounded helper or Lua-backed implementation and record the decision before implementation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A decision records whether while is implemented via a bounded helper, Lua backend, or stays unsupported
- [ ] #2 If implemented, while loops execute with a bounded/terminating guard
- [ ] #3 Unbounded or unsafe forms fail with diagnostics
- [ ] #4 Executable fixtures cover the chosen behavior
<!-- AC:END -->
