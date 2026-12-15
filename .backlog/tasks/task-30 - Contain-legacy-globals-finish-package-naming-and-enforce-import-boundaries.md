---
id: TASK-30
title: >-
  Delete legacy globals and config, finish package naming, and enforce import
  boundaries
status: To Do
assignee: []
created_date: '2026-12-15T18:59:00Z'
updated_date: '2026-12-15T19:02:00Z'
labels: []
milestone: m-8
dependencies:
  - TASK-29
references:
  - config.go
  - config_string.go
  - compiler.go
  - jade_xml.go
  - README.md
  - PLAN.md
  - docs/compiler-api.md
priority: medium
type: chore
ordinal: 30000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The final architecture task deletes the upstream legacy configuration surfaces rather than keeping a compatibility layer, finishes package naming and generated-file placement, and makes the new package boundaries enforceable and documented. The documented public API remains a thin facade over the internal compiler.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Undocumented upstream compatibility symbols (`Config`, `ReplaseTokens`, `UseGoFilter`, `TabSize`, `ReadFunc`) are deleted rather than shimmed; docs and tests that reference them are updated or removed.
- [ ] #2 Emitter format tokens and HTML/XML output mode are explicit, immutable per-compile configuration; no global mutable emission templates or legacy globals remain inside the compiler.
- [ ] #3 Source files follow package ownership and naming: no `jade_` prefixes inside internal packages, and generated stringers live with the types they stringify.
- [ ] #4 An automated check or test enforces the key import boundaries (for example, `internal/ast` has no emitter/runtime/fs/public-jade dependency and package imports follow the documented graph).
- [ ] #5 README, PLAN, or docs reflect removed compatibility surfaces and package architecture; `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass with emitted output unchanged.
<!-- AC:END -->
