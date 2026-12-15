---
id: TASK-29
title: Thin the public package into a facade over internal/compile
status: Done
assignee:
  - '@jorb'
created_date: '2026-12-15T18:59:00Z'
updated_date: '2026-12-15T19:43:00Z'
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
- [x] #1 Root `package jade` contains public API and types only (`Compiler`, options, `Parse`/`Preprocess` and legacy FS helpers, `Filter`/`FilterInput`, `OutputMode`, `Error`, `SafeHTML`, `RuntimeFuncMap`) and delegates compilation to `internal/compile`.
- [x] #2 `internal/compile` orchestrates load/parse, bind, compile-time filter execution, and emit; public filter types are adapted at the boundary without internal packages importing `package jade`.
- [x] #3 Public diagnostics remain `*jade.Error` with `Name`, `Line`, `Col`, `Msg`, and `Err`, `errors.As`/`Unwrap` support, and no source returned on failure; internal diagnostics are converted at the public boundary.
- [x] #4 Root contract tests remain external `package jade_test` except focused package-internal unit tests, and pass unchanged, including exact emitted source and executable fixtures.
- [x] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #6 The old flat compilation orchestration is deleted; the root facade contains only public API delegation and no duplicate implementation or compatibility layer.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move flat compilation orchestration (tree/load/bind bridge, lowering/finalization, XML validation, filter registry/markdown and boundary filter adaptation, path resolution) into internal/compile with explicit per-compile Config and internal diagnostics.
2. Update internal/compile orchestration to load/parse, run bind, execute filters via adapted lookup, lower/finalize and emit, returning internal compile errors with source name/line/col/message/cause.
3. Thin root package jade to public API/types and delegation: Compiler/options, Parse/Preprocess/legacy FS helpers, Filter/FilterInput, OutputMode, Error, SafeHTML, RuntimeFuncMap; convert internal diagnostics to *jade.Error at the boundary and keep legacy globals/config working for TASK-30.
4. Delete old root orchestration files (tree.go, lower.go and XML/filter internals moved to internal/compile) without shims or duplicates; keep existing external jade_test contract tests unchanged.
5. Verify with gofmt, vet, build, go test -race -count=1 ./..., differential emitted source/errors across all 122 testdata fixtures in HTML Parse and XML Compiler modes, and focused internal/compile tests.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented internal/compile orchestration (compile.Config, Compile/CompileFile, tree load/bind/diagnostics/recover, lowering/finalization, XML validation, filter registry/markdown lookup, path resolution, HTTPFileSystem adapter) and thinned root package jade to public API/types plus boundary delegation. Moved tree.go/lower.go into internal/compile, deleted root XML validation and flat loader/filter/compile helpers, adapted public Filter types at the facade, and converted internal *compile.Error diagnostics to public *jade.Error while preserving Name/Line/Col/Msg/Err/Unwrap. Added focused internal/compile pipeline and diagnostic tests; root external package jade_test tests remain unchanged. Kept legacy config.go symbols unchanged for TASK-30.
Evidence: gofmt -l . clean; go vet ./..., go build ./..., go test -race -count=1 ./... pass; all 122 testdata .pug/.jade fixtures produce byte-identical Parse and XML Compiler source/errors versus e5731f2 baseline (sha256 f8830fd9d716f0deb4c2af96540e4cc223b61b0cec8e31b6ddde10c23cc17e16); independent reviewer verdict 6/6 ACs PASS, 0 blocking findings, plus independent 3906-case differential check identical.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: moved the remaining flat compilation orchestration (tree load/bind bridge, lowering/finalization, XML validation, filter registry/markdown execution seam, path resolution, and legacy HTTP FS adapter) into internal/compile with explicit per-compile Config; root package jade now exposes only the documented public API/types and delegates compilation to internal/compile while adapting public filters and converting internal diagnostics to *jade.Error. Why: milestone m-8 package-boundary refactor keeping the public contract and emitted html/template source unchanged. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass; all 122 testdata fixtures byte-identical in HTML Parse and XML Compiler modes versus pre-change baseline; reviewer passed all 6 ACs with 0 blocking findings. Risks/follow-ups: legacy config.go globals (Config/ReplaseTokens/UseGoFilter/TabSize/ReadFunc) remain unchanged for TASK-30 to delete.
<!-- SECTION:FINAL_SUMMARY:END -->
