---
id: TASK-4
title: Inventory the Pug 3 subset and close the supported gaps
status: To Do
assignee: []
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-11T20:15:00Z'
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
type: task
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
PLAN.md defines an honest Pug 3 subset. Turn that matrix into executable coverage and explicit diagnostics for unsupported constructs, including attr spread, while/for, JS expressions, filters, and unescaped interpolation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A documented support matrix lists supported, restricted, and rejected Pug constructs.
- [ ] #2 Every supported row has at least one execution or diagnostic test.
- [ ] #3 Unsupported constructs fail with file, line, and a useful message; none silently emit wrong HTML.
- [ ] #4 No JavaScript execution or Go code generation is introduced.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Decision-14 (explicit unescaped output) and decision-17 (include/filter policy, proposed) are not yet fully represented in these ACs; grooming candidates.

Groom 2026-12-11: decision-17 accepted (no filters; raw .js/.css/.tpl/.md). decision-14's unescaped-output/trusted-value AC coverage remains open.
<!-- SECTION:NOTES:END -->
