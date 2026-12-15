---
id: TASK-23
title: Extract runtime helpers into internal/runtime
status: Done
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:05:00Z'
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
- [x] #1 Runtime helper implementations (safeHTML, arithmetic/ternary, list, spreadAttrs, and XML helpers) live in `internal/runtime` and do not import compiler, parser, AST, or filesystem packages.
- [x] #2 `jade.SafeHTML` and `jade.RuntimeFuncMap` remain the public entry points with unchanged names, signatures, fresh-map behavior, and runtime semantics.
- [x] #3 Existing runtime, attribute-spread, escaping-parity, XML, and public API tests pass, and emitted `html/template` source is unchanged.
- [x] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #5 The old root runtime implementation is deleted after extraction; no duplicate helper implementations or compatibility shim remain.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move runtime helper implementations (SafeHTML, RuntimeFuncMap internals, arithmetic/ternary, list, spreadAttrs, XML helpers) into a new stdlib-only internal/runtime package.
2. Reduce root package to public SafeHTML and RuntimeFuncMap entry points delegating to internal/runtime; update compiler XML callers to use shared internal/runtime XML helpers and delete the old root helper implementation.
3. Verify import boundary, unchanged public contract and emitted source via existing runtime, attr-spread, escaping-parity, XML, API, and fixture tests, plus gofmt/go vet/go build/go test -race -count=1.
4. Complete independent reviewer round, check ACs, and commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Extracted the runtime helper implementations into `internal/runtime`: `runtime.go` (SafeHTML, FuncMap, arithmetic/ternary, list, spreadAttrs and escaping helpers) and `xml.go` (XML escaping, XML helpers, valid XML attribute names). The package imports only stdlib packages (`encoding/json`, `encoding/xml`, `fmt`, `html`, `html/template`, `reflect`, `sort`, `strings`, `unicode`), with no compiler, parser, AST, or filesystem imports.

Root `runtime.go` now contains only the public `SafeHTML` and `RuntimeFuncMap` entry points delegating to `internal/runtime`; the old `jade_runtime.go` implementation was deleted. `jade_node.go` delegates XML escaping/name checks to `internal/runtime`, and `jade_xml.go` retains only compiler XML-mode logic.

Verification: `gofmt -l .` clean, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` pass. A HEAD-vs-working-tree comparison compiled 122 `testdata/` `.pug`/`.jade` fixtures and found byte-identical emitted source/errors. Independent reviewer round 1: 5/5 ACs PASS, 0 blocking findings.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Moved all runtime helper implementations into stdlib-only `internal/runtime` and reduced the root package to public `SafeHTML`/`RuntimeFuncMap` entry points delegating to it; deleted the old root runtime implementation while preserving public behavior and emitted html/template source. Verification: gofmt clean, go vet, go build, go test -race -count=1 all pass; 122 fixtures emit identical source/errors vs HEAD. Review: 5/5 ACs PASS, 0 blocking findings. Non-blocking note: internal/runtime has no package-local unit tests yet; existing public/fixture tests exercise every helper.
<!-- SECTION:FINAL_SUMMARY:END -->
