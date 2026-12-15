---
id: TASK-10
title: Add compatibility matrix, provenance notes, and release workflow
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-15T21:30:00Z'
labels:
  - docs
  - release
milestone: m-5
dependencies:
  - TASK-1
type: task
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The standalone compiler library needs a tested public compatibility statement and a repeatable release path: supported/rejected Pug subset, license/provenance, version tags, and release notes. README scope is established in TASK-1; this task completes the post-compiler documentation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A compatibility matrix matches the supported/rejected Pug 3 rows covered by tests.
- [ ] #2 LICENSE and provenance/NOTICE are preserved and documented.
- [ ] #3 A release workflow produces a tagged semantic-version module release with notes that consumers can install from the Go module proxy.
- [ ] #4 The compatibility matrix is linked from README and PLAN.
<!-- AC:END -->
