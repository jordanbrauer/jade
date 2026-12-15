---
id: TASK-30
title: >-
  Delete legacy globals and config, finish package naming, and enforce import
  boundaries
status: Done
assignee: []
created_date: '2026-12-15T18:59:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels: []
milestone: m-8
dependencies:
  - TASK-29
references:
  - config.go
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
- [x] #1 Undocumented upstream compatibility symbols (`Config`, `ReplaseTokens`, `UseGoFilter`, `TabSize`, `ReadFunc`) are deleted rather than shimmed; docs and tests that reference them are updated or removed.
- [x] #2 Emitter format tokens and HTML/XML output mode are explicit, immutable per-compile configuration; no global mutable emission templates or legacy globals remain inside the compiler.
- [x] #3 Source files follow package ownership and naming: no `jade_` prefixes inside internal packages, and generated stringers live with the types they stringify.
- [x] #4 An automated check or test enforces the key import boundaries (for example, `internal/ast` has no emitter/runtime/fs/public-jade dependency and package imports follow the documented graph).
- [x] #5 README, PLAN, or docs reflect removed compatibility surfaces and package architecture; `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass with emitted output unchanged.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Capture pre-change emitted-output baseline across all testdata fixtures (Parse HTML and Compiler XML modes).
2. Delete config.go and the undocumented legacy exports (Config, ReplaseTokens, UseGoFilter, TabSize, ReadFunc); replace facade reads with explicit per-compile defaults (tab size 4, os.ReadFile in loader, emit.DefaultFormat and output mode) and remove GolangMode plus legacy/unused format slots from internal/emit.
3. Update tests and docs that mention ReadFunc/ReplaseTokens/legacy config; verify internal package naming and stringer placement; add automated import-boundary architecture test.
4. Document the package architecture and removed compatibility surfaces in README/PLAN/docs.
5. Run gofmt/go vet/go build/go test -race -count=1, compare fixture output to baseline, complete independent review, finalize ticket, and commit once.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented: deleted config.go and the legacy exports Config/ReplaseTokens/UseGoFilter/TabSize/ReadFunc; facade now builds explicit per-compile config via compile.DefaultConfig (tab size 4, emit.DefaultFormat + OutputMode), ParseFile uses os.ReadFile, loader keeps its internal OS read seam. Removed GolangMode and legacy/unused emit format slots (TagArgAdd, CodeMixBlock, MixinVarRest, MixinVarBlock*). Added architecture_test.go enforcing the documented package import graph (including internal/ast forbidden emitter/runtime/fs/public-jade), no jade_ prefixes inside internal packages, and generated stringers colocated with their types. Updated README/PLAN/docs/compiler-api.md and test comments. Verification so far: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; 366 fixture records (Parse, Compiler HTML, Compiler XML across all testdata .pug/.jade) byte-identical to pre-change baseline JSON sha256 41d3da5fcee3a7cac83b5c61a9d4236287b6d39e88d89adf8627213d369a3934.

Independent reviewer (fresh general-purpose subagent): 5/5 ACs PASS, 0 blocking findings. Non-blocking notes addressed: clarified README/PLAN wording about global configuration/emission state and refreshed package doc comment. Final gates after all edits: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; 366 fixture records byte-identical to baseline sha256 41d3da5fcee3a7cac83b5c61a9d4236287b6d39e88d89adf8627213d369a3934; go doc confirms removed public exports and intact documented facade.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Deleted config.go and the undocumented upstream compatibility exports (Config, ReplaseTokens, UseGoFilter, TabSize, ReadFunc) instead of shimming them; replaced global reads with explicit per-compile configuration (tab size 4, emit.DefaultFormat, HTML/XML output mode, loader OS reads) and removed GolangMode plus legacy/unused format slots. Added architecture_test.go enforcing the documented internal package import graph (including internal/ast boundary restrictions), no jade_ prefixes inside internal packages, and generated stringers colocated with their types; updated README/PLAN/docs and test comments for the removed surfaces and package layout. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; all 122 testdata .pug/.jade fixtures produce byte-identical Parse, Compiler HTML and Compiler XML output/errors versus pre-change HEAD d7fa2c4 (366 records, sha256 41d3da5fcee3a7cac83b5c61a9d4236287b6d39e88d89adf8627213d369a3934); public API contract tests pass and go doc . shows removed legacy exports gone with documented facade intact. Reviewer verdict: 5/5 ACs PASS, 0 blocking findings.
<!-- SECTION:FINAL_SUMMARY:END -->
