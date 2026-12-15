---
id: TASK-25
title: Extract expression translation into internal/expr
status: Done
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:36:00Z'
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
- [x] #1 Expression parsing and rewriting live in `internal/expr` and depend on a narrow scope-lookup contract, not binder internals, parser internals, emitter internals, or the public package.
- [x] #2 Supported operators, selectors, calls, bracket index/slice, simple ternary, quote normalization, static non-map diagnostics, and unsupported JavaScript diagnostics are preserved.
- [x] #3 Existing expression, attribute-interpolation, each-scope, case, mixin-rest, and runtime tests pass, and emitted `html/template` source is unchanged.
- [x] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #5 The old root expression implementation is deleted after extraction; no duplicate translator or compatibility shim remains.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a baseline harness that compiles every testdata fixture in HTML and XML modes and records emitted source/error hashes from current HEAD.
2. Create internal/expr with the expression parser/rewriter behind a narrow Scope lookup interface, exporting Translate and the static non-map spread classification used by the binder; add focused internal/expr tests.
3. Update root binder callers to use internal/expr, expose the root scope lookup method, and delete jade_expression.go so no duplicate translator or shim remains.
4. Re-run the fixture baseline comparison, expression/attribute-interpolation/each/case/mixin-rest/runtime tests, and the full gofmt/vet/build/race gates; check public API contract.
5. Finalize acceptance criteria, run an independent reviewer, address findings, and make one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Extracted expression translation into internal/expr behind the Scope lookup interface. Root binder now calls expr.Translate and expr.StaticSpreadNonMapKind; jade_expression.go and the expression-only scanner helpers in jade_bind.go are deleted. Added focused internal/expr tests. Baseline emission over all 122 fixtures in HTML and XML modes matches pre-change HEAD (sha256 0f3c93cceb3459340ff58e0d13b44cdd843be5f4fc7fc73ff9b8a71e8484ad29); required gates pass.

Independent review: 5/5 ACs pass, 0 blocking findings. Reviewer verified internal/expr imports only stdlib, normalized diff of old expression translator, independent 122-fixture HTML+XML baseline hash match (0f3c93cceb3459340ff58e0d13b44cdd843be5f4fc7fc73ff9b8a71e8484ad29), and all required gates.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Moved the Go-expression parser/rewriter into internal/expr behind a narrow Scope.Resolve lookup contract, exporting Translate and StaticSpreadNonMapKind; adapted root binder callers and deleted jade_expression.go plus expression-only scanner helpers. Behavior, diagnostics, public API and emitted html/template source are unchanged; focused internal/expr tests added. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; all 122 testdata fixtures produce byte-identical HTML and XML compiler output/errors versus 249e37b (sha256 0f3c93cceb3459340ff58e0d13b44cdd843be5f4fc7fc73ff9b8a71e8484ad29). Review: 5/5 ACs pass, 0 blocking findings.
<!-- SECTION:FINAL_SUMMARY:END -->
