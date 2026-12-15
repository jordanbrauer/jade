---
id: TASK-25
title: Extract expression translation into internal/expr
status: To Do
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:02:00Z'
labels: []
milestone: m-8
dependencies: []
references:
  - jade_expression.go
  - jade_expression_test.go
  - jade_attr_interpolation_test.go
  - jade_each_test.go
  - docs/compiler-api.md
priority: medium
type: task
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`jade_expression.go` translates the Go-expression subset while depending on root binder scope types. Isolate expression parsing and rewriting behind a narrow scope lookup boundary so the expression language can be tested and evolved without owning AST walking or emission.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Expression parsing and rewriting live in `internal/expr` and depend on a narrow scope-lookup contract, not binder internals, parser internals, emitter internals, or the public package.
- [ ] #2 Supported operators, selectors, calls, bracket index/slice, simple ternary, quote normalization, static non-map diagnostics, and unsupported JavaScript diagnostics are preserved.
- [ ] #3 Existing expression, attribute-interpolation, each-scope, case, mixin-rest, and runtime tests pass, and emitted `html/template` source is unchanged.
- [ ] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #5 The old root expression implementation is deleted after extraction; no duplicate translator or compatibility shim remains.
<!-- AC:END -->
