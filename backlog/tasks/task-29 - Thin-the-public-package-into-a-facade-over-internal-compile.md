---
id: TASK-29
title: Thin the public package into a facade over internal/compile
status: To Do
assignee: []
created_date: '2026-12-15T18:59:00Z'
updated_date: '2026-12-15T19:02:00Z'
labels: []
milestone: m-8
dependencies:
  - TASK-23
  - TASK-27
  - TASK-28
references:
  - compiler.go
  - template.go
  - errors.go
  - jade_filter.go
  - jade_xml.go
  - jade_api_test.go
  - jade_diagnostics_test.go
  - jade_filter_test.go
  - docs/compiler-api.md
priority: high
type: task
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After phase extraction, the root package still contains compilation orchestration, config plumbing, filter execution, and wrapper APIs. Make `package jade` a thin public facade delegating to an internal compile pipeline while preserving every documented public contract.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Root `package jade` contains public API and types only (`Compiler`, options, `Parse`/`Preprocess` and legacy FS helpers, `Filter`/`FilterInput`, `OutputMode`, `Error`, `SafeHTML`, `RuntimeFuncMap`) and delegates compilation to `internal/compile`.
- [ ] #2 `internal/compile` orchestrates load/parse, bind, compile-time filter execution, and emit; public filter types are adapted at the boundary without internal packages importing `package jade`.
- [ ] #3 Public diagnostics remain `*jade.Error` with `Name`, `Line`, `Col`, `Msg`, and `Err`, `errors.As`/`Unwrap` support, and no source returned on failure; internal diagnostics are converted at the public boundary.
- [ ] #4 Root contract tests remain external `package jade_test` except focused package-internal unit tests, and pass unchanged, including exact emitted source and executable fixtures.
- [ ] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #6 The old flat compilation orchestration is deleted; the root facade contains only public API delegation and no duplicate implementation or compatibility layer.
<!-- AC:END -->
