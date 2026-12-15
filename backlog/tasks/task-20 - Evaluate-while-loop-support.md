---
id: TASK-20
title: Evaluate while-loop support
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T03:47:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: spike
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 rejects while because Go templates have no while. Evaluate a bounded helper or Lua-backed implementation and record the decision before implementation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A decision records whether while is implemented via a bounded helper, Lua backend, or stays unsupported
- [x] #2 If implemented, while loops execute with a bounded/terminating guard
- [x] #3 Unbounded or unsafe forms fail with diagnostics
- [x] #4 Executable fixtures cover the chosen behavior
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Verify the current while rejection path (jade_parse.go), diagnostic fixture testdata/unsupported/while.pug, jade_diagnostics_test.go, jade_fixture_test.go and jade_matrix_test.go, and evaluate bounded Go helper vs Lua L2/L3 vs staying unsupported (AC1).
2. Record an accepted decision that v1 keeps `while` unsupported with a source-located diagnostic and Lua L2/L3 owns future while loops, and create the m-7 follow-up implementation task (AC1, AC2, AC3).
3. Point the PLAN §4.4 `while` row and the diagnostic fixture ownership at the m-7 task; update PLAN §10, README, docs/compiler-api.md and docs/decision-map.md so docs and matrix agree (AC3, AC4).
4. Verify with gofmt, go vet, go build and go test -race against the while diagnostic fixture (file/line/column/message, no emitted source), run independent review, finalize TASK-20 and make one commit (AC1-AC4).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Evaluation
- TASK-20 is a spike; no `while` implementation was added. Go `html/template` has no while loop and the single Go-expression language (decision-18) has no mutable state, assignment or statement semantics. A bounded Go helper would need mutable loop state and per-iteration body output through callbacks the template cannot pass; numeric/collection iteration is already covered by `each`/`for`. Arbitrary control flow belongs to Lua L2/L3 (decision-8, TASK-13), where timeouts/capabilities can govern termination.
- Chosen behavior: v1 keeps `while` unsupported with the existing source-located diagnostic in jade_parse.go (`while is not supported; use each ... in ... for iteration`).

Decision and follow-up
- Recorded accepted decision-19: v1 keeps `while` unsupported; Lua L2/L3 owns future while loops. Existing v1 diagnostic fixture remains chosen-behavior evidence.
- Created m-7 TASK-22 "Implement Lua-backed `while` loops (L2/L3)" with ACs for Lua loop-state design, bounded/terminating execution through L2/L3, diagnostics/capability/timeout policy, and executable fixtures plus escaping/performance evidence. TASK-22 references decision-8, decision-19, TASK-13 and TASK-20.

Matrix and docs
- PLAN §4.4 `while` row now links m-7 TASK-22 (Lua L2/L3) and decision-19; updated §4.4 boundary note, Phase 6 and §10 for the m-7 move.
- docs/decision-map.md records accepted decision-19 and updates deferred-gap/numbering notes; docs/compiler-api.md notes `while` is a v1 diagnostic owned by Lua L2/L3; README matrix-coverage wording now allows m-6 or m-7 deferred tasks.
- jade_fixture_test.go assigns testdata/unsupported/while.pug to featureWhile/TASK-22 and documents m-6/m-7 deferred-task links. TestSupportMatrixCoverage now validates the PLAN row against existing m-7 TASK-22 and the fixture owner.

Verification
- gofmt -l . (clean), go vet ./..., go build ./..., go test -race -count=1 ./... all pass.
- Focused: go test -run 'TestParseDiagnostics|TestUnsupportedFixtures|TestSupportMatrixCoverage' -count=1 ./... passes.
- evidence: TestUnsupportedFixtures compiles testdata/unsupported/while.pug, asserts *jade.Error with file=testdata/unsupported/while.pug, line 2, column >= 1, message "while is not supported", rendered file:line prefix, and empty emitted source; TestParseDiagnostics pins pages/home.pug:2:9 with the same message; TestSupportMatrixCoverage ties the PLAN row to TASK-22 in m-7.

Review
- Fresh subagent reviewer: APPROVE, 4/4 ACs PASS, 0 blocking findings. Non-blocking notes left unchanged: pre-existing decision-map wording about proposed-decision task links, and TASK-22 AC #3 says file/line while diagnostics also carry a column.

Left out / follow-up risk
- No while implementation, Lua backend, JavaScript, Go codegen, runtime helper or consumer change. Lua-backed while loops are tracked in m-7 TASK-22 under decision-19.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Evaluated while-loop support and kept v1 unchanged: `while` remains unsupported with a source-located diagnostic, recorded as accepted decision-19, with Lua L2/L3 (m-7 TASK-22) owning any future implementation.

Changed: added decision-19; created m-7 TASK-22 for Lua-backed while loops (bounded guard, diagnostics/capability/timeout, fixtures/evidence); moved the PLAN §4.4 while row and testdata/unsupported/while.pug fixture ownership to m-7 TASK-22; updated PLAN §4.4/Phase 6/§10, README, docs/compiler-api.md, docs/decision-map.md and jade_fixture_test.go.

Why: Go html/template has no mutable loop/statement model and the single Go-expression language has no assignment; a bounded Go helper would be imperative state outside range/if, while arbitrary control flow is staged to Lua L2/L3.

Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; focused diagnostic/matrix tests pass, proving the while fixture reports file, line, column, message and returns no emitted source and links existing m-7 TASK-22. Independent review approved 4/4 ACs with 0 blocking findings.

Risk/follow-up: no while feature, Lua backend, JavaScript or codegen was added; future while work is m-7 TASK-22.
<!-- SECTION:FINAL_SUMMARY:END -->
