---
id: TASK-4
title: Align the v1 Pug support matrix and trusted-output coverage
status: To Do
assignee: []
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-11T23:36:00Z'
labels:
  - compiler
  - docs
milestone: m-3
dependencies:
  - TASK-1
references:
  - decision-12
  - decision-14
  - decision-17
  - TASK-11
  - TASK-12
  - TASK-13
  - TASK-14
  - TASK-15
  - TASK-16
  - TASK-17
  - TASK-18
  - TASK-19
  - TASK-20
type: task
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
PLAN defines an honest Pug subset. TASK-2 added executable fixtures and diagnostics; this task aligns the support matrix with actual v1 behavior, covers decision-14 explicit unescaped output, and links every deliberately deferred Pug construct to its m-6 task. Deferred features are not implemented here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A documented support matrix lists supported, restricted, and deferred/rejected Pug constructs and matches actual v1 compiler behavior.
- [ ] #2 The decision-14 trusted-output path is implemented and tested: #{} and = stay escaped; !{} and != use the documented safeHTML helper; text and attribute contexts are covered; the mixed =/!= attribute-flag bug is fixed or explicitly diagnosed.
- [ ] #3 Every supported row has an execution test; every deferred or rejected construct has a source-located diagnostic test and is linked to its m-6 task.
- [ ] #4 No JavaScript execution or Go code generation is introduced, and deferred feature work is not implemented in this task.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
v1 scope: align the support matrix with actual compiler behavior; cover decision-14 safeHTML/unescaped-output and the mixed =/!= attribute-flag bug; link every deferred construct to its m-6 task. Deferred Pug gaps are m-6 TASK-11..TASK-20. decision-13 runtime html/template error mapping remains a TASK-7 coverage gap.
<!-- SECTION:NOTES:END -->
