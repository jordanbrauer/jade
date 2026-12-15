---
id: TASK-28
title: Extract the lexical binding pass into internal/bind
status: To Do
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:02:00Z'
labels: []
milestone: m-8
dependencies:
  - TASK-26
  - TASK-25
references:
  - jade_bind.go
  - jade_bind_test.go
  - jade_each_test.go
  - jade_case_test.go
  - jade_mixin_rest_test.go
  - jade_mixin_block_test.go
  - jade_attr_interpolation_test.go
priority: high
type: task
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`jade_bind.go` mixes scope allocation, AST walking, attribute interpolation binding, and expression translation. Move the lexical binding pass into its own package over the internal AST and expression translator so scope rules are separate from parsing, loading, and emission.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `internal/bind` owns scope chains, name collision and allocation, each/for/case/mixin bindings, attribute interpolation and merged-attribute binding, and invokes `internal/expr` through a narrow lookup contract.
- [ ] #2 Binding operates on the internal AST only and contains no parser state, filesystem access, or template emission.
- [ ] #3 White-box coverage from `jade_bind_test.go` is preserved by moving or adapting tests to the owning package or to public compiler-reuse behavior; root public contract tests remain `package jade_test`.
- [ ] #4 Existing scope, each, case, mixin rest/block, attribute-interpolation, and fixture tests pass, and emitted `html/template` source is unchanged.
- [ ] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #6 The old root binder implementation is deleted after extraction; no duplicate binding code or compatibility shim remains.
<!-- AC:END -->
