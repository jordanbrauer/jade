---
id: TASK-9
title: Publish the standalone compiler API
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-12T00:08:00Z'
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
The compiler needs a stable, documented public surface for any Go consumer: Parse/Preprocess compatibility, the FS-aware compiler, dialect selection, RuntimeFuncMap/safeHTML, source-located errors, include policy, and the rule that the compiler does not depend on a consumer framework. Consumer-specific adoption stays in the consumer repository.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/compiler-api.md documents Parse, Preprocess, ParseDialect, SafeHTML, RuntimeFuncMap, New(fsys), WithDir, WithDialect, Compile, error behavior, and include policy.
- [ ] #2 The documented API is covered by integration tests against stdlib html/template.
- [ ] #3 The API doc describes the compiler-only boundary without naming a specific consumer or duplicating its tasks.
- [ ] #4 README and PLAN link the API doc; consumer adoption remains in the consumer repository.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Groom 2026-12-11: decision-15 accepted; task unblocked.

Groom 2026-12-11: hex-specific integration contract removed. docs/hex-integration.md was renamed to docs/compiler-api.md; TASK-9 now covers the standalone compiler API only. Hex adoption remains tracked in the hex backlog.
<!-- SECTION:NOTES:END -->
