---
id: TASK-28
title: Extract the lexical binding pass into internal/bind
status: Done
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:40:00Z'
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
- [x] #1 `internal/bind` owns scope chains, name collision and allocation, each/for/case/mixin bindings, attribute interpolation and merged-attribute binding, and invokes `internal/expr` through a narrow lookup contract.
- [x] #2 Binding operates on the internal AST only and contains no parser state, filesystem access, or template emission.
- [x] #3 White-box coverage from `jade_bind_test.go` is preserved by moving or adapting tests to the owning package or to public compiler-reuse behavior; root public contract tests remain `package jade_test`.
- [x] #4 Existing scope, each, case, mixin rest/block, attribute-interpolation, and fixture tests pass, and emitted `html/template` source is unchanged.
- [x] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #6 The old root binder implementation is deleted after extraction; no duplicate binding code or compatibility shim remains.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move the lexical binding pass (scope chains, allocation, each/for/case/mixin bindings, attribute interpolation and merged-attribute binding) from root jade_bind.go/jade_interpolation.go into internal/bind over internal/ast and internal/expr.Scope, returning source-located bind.Error diagnostics.
2. Replace the root binder with a thin bridge that resets/guards the bound flag, invokes internal/bind.Bind, and converts bind.Error to public *jade.Error; delete jade_bind.go and jade_interpolation.go.
3. Move white-box binding coverage to internal/bind and keep root compiler-reuse coverage in package jade_test; verify all scope/each/case/mixin/attribute/fixture tests pass.
4. Verify byte-identical HTML/XML fixture emission and diagnostics versus pre-change baseline; run gofmt, go vet, go build, and go test -race -count=1 ./... .
5. Run one fresh reviewer subagent against the ACs, fix findings, finalize TASK-28, and make exactly one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Moved the lexical binding pass and attribute-value interpolation scanner into internal/bind: Bind(root, blocks) walks internal/ast nodes, owns scope chains, collision-free allocation, each/for/case/mixin bindings, attribute interpolation/merged-attribute binding, and calls internal/expr.Translate through the narrow expr.Scope contract. Binding diagnostics are *bind.Error; the root tree bridge converts them to public *jade.Error. Deleted root jade_bind.go and jade_interpolation.go; template.go/tree.go retain only the minimal bind bridge.

Tests: added white-box internal/bind/bind_test.go covering scope allocation, each/for, case vars/collisions, mixin params/rest/caller-block scope, attributes/spread diagnostics, block order and diagnostics; adapted root jade_bind_test.go to package jade_test public compiler-reuse coverage. Evidence: all gates green; all 122 testdata .pug/.jade fixtures byte-identical to pre-change baseline in HTML Parse and XML Compiler modes (489 lines, sha256 c6b7860f...); independent reviewer 6/6 ACs pass, 0 blocking findings.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: extracted the lexical binding pass into internal/bind over internal/ast and internal/expr, moved attribute-interpolation scanning there, deleted root jade_bind.go/jade_interpolation.go, added internal/bind white-box tests and adapted root binding reuse test to package jade_test, and kept a minimal error-converting bridge in tree.go/template.go. Why: milestone m-8 package-boundary refactor separating scope/binding from parsing/loading/emission with no public API or emitted-source change. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; fixture HTML/XML source and diagnostics byte-identical to baseline; reviewer verdict 6/6 ACs pass, 0 blocking findings. Risks/follow-ups: TASK-29 will move remaining root orchestration into internal/compile; legacy globals remain until TASK-30.
<!-- SECTION:FINAL_SUMMARY:END -->
