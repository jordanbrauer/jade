---
id: TASK-2
title: Port upstream v1/v2 fixtures to executable compiler tests
status: To Do
assignee: []
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-08T23:12:00Z'
labels:
  - tests
  - compiler
milestone: m-1
dependencies:
  - TASK-1
references:
  - decision-12
type: task
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The upstream testdata/v1 and testdata/v2 suites contain useful Pug coverage, but many expected .tpl files encode the broken each/ref output and the tests compare text only. Build the harness that proves emitted source parses and executes, then port the fixtures onto it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every ported fixture is compiled, parsed with html/template, and executed with fixture data; output is asserted, not just emitted text.
- [ ] #2 Upstream fixtures that encode broken output are corrected or explicitly marked unsupported with a diagnostic.
- [ ] #3 Tests cover nested loops, loops inside conditionals, mixins with arguments, and include/extends cases.
- [ ] #4 A single documented command runs the fixture suite.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Canonical extension is .pug (decision-12); upstream .jade fixtures remain compatibility coverage.
<!-- SECTION:NOTES:END -->
