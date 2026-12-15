---
id: TASK-23
title: Extract runtime helpers into internal/runtime
status: To Do
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:02:00Z'
labels: []
milestone: m-8
dependencies: []
references:
  - jade_runtime.go
  - jade_api_test.go
  - jade_attr_spread_test.go
  - jade_xml_test.go
  - docs/compiler-api.md
priority: medium
type: task
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`jade_runtime.go` mixes the exported runtime API (`SafeHTML`, `RuntimeFuncMap`) with emitted-helper implementations and attribute-context escaping, so runtime behavior cannot be tested independently of root compiler code. Isolate the implementations behind an internal runtime package while preserving the single public runtime surface.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Runtime helper implementations (safeHTML, arithmetic/ternary, list, spreadAttrs, and XML helpers) live in `internal/runtime` and do not import compiler, parser, AST, or filesystem packages.
- [ ] #2 `jade.SafeHTML` and `jade.RuntimeFuncMap` remain the public entry points with unchanged names, signatures, fresh-map behavior, and runtime semantics.
- [ ] #3 Existing runtime, attribute-spread, escaping-parity, XML, and public API tests pass, and emitted `html/template` source is unchanged.
- [ ] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #5 The old root runtime implementation is deleted after extraction; no duplicate helper implementations or compatibility shim remain.
<!-- AC:END -->
