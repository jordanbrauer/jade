---
id: TASK-7
title: Add source-located diagnostics and non-panicking error handling
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-08T23:03:00Z'
labels:
  - compiler
  - diagnostics
milestone: m-1
dependencies:
  - TASK-1
references:
  - decision-13
type: task
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Unsupported constructs and malformed input must fail with file, line, and where practical column. The compiler should return errors rather than panic or emit error comments into output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Malformed indentation, unsupported constructs, missing includes, and include cycles return errors with file:line.
- [ ] #2 The compiler never panics on arbitrary input (fuzz coverage).
- [ ] #3 No error text is emitted into the rendered template output.
- [ ] #4 Diagnostics tests assert the file, line, and message.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Decision-13 also requires mapping html/template runtime errors back to Pug lines; current ACs cover compile-time diagnostics only. Grooming candidate.
<!-- SECTION:NOTES:END -->
