---
id: TASK-9
title: Publish the compiler API and hex integration contract
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T20:15:00Z'
labels:
  - docs
  - api
milestone: m-4
dependencies:
  - TASK-1
references:
  - decision-11
  - decision-13
  - decision-15
  - decision-3
type: task
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Hex needs a stable, compiler-only surface: Preprocess compatibility, an FS-aware constructor, RuntimeFuncMap, source-located errors, and a clear boundary that leaves template sets, data files, Lua, caching, and site rendering to hex/view.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/hex-integration.md documents Preprocess, New(fsys), Compile, RuntimeFuncMap, error behavior, and the no-hex-dependency rule.
- [ ] #2 The documented API is covered by integration tests against stdlib html/template.
- [ ] #3 The integration doc names what hex/view owns and what the compiler does not.
- [ ] #4 Hex-side adoption tasks are linked by reference, not duplicated.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Groom 2026-12-11: decision-15 accepted; task unblocked.
<!-- SECTION:NOTES:END -->
