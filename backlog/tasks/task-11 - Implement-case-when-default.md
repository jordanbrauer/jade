---
id: TASK-11
title: Implement case/when/default
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-12T00:32:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects case with a diagnostic; add the construct after the compiler is stable. Decide equality-chain vs switch helper, support default and nested cases, and keep diagnostics source-located.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 case expr with when value/default compiles and executes for string, int, and bool values
- [x] #2 Multiple when branches and a default branch render correctly
- [x] #3 Unsupported case shapes fail with file/line diagnostics
- [x] #4 Executable fixtures cover nested case and no JavaScript execution
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Parse `case expr` / `when value` / `default` into a dedicated caseNode (branches + optional default) instead of the upstream comment-only nodes; reject malformed shapes (stray when/default, empty case, no when branch, when after default, missing when value, multiple when values) with *jade.Error file/line/column and no emitted source.
2. Emit an equality chain over one captured value: `{{ $__caseN := <case expr> }}{{ if eq $__caseN (<when>) }}...{{ else if eq $__caseN (<when>) }}...{{ else }}...{{ end }}`. Go template has no switch; evaluate the case expression once, use the built-in `eq` (no runtime helper), no JS fallthrough/coercion. Reuse the existing CondCase/CodeCaseWhen/CodeCaseDef format slots in config.go.
3. Bind the case expression and every when value through the existing binding pass for both dialects (A: Go template actions + filterString; B: translateB), so loop/mixin variables and B expressions work and nested case inherits scope.
4. Add executable fixture evidence: testdata/matrix/case.pug (string/int/bool, multiple when, default, no-match, nested case) wired into jade_matrix_test.go supportMatrixEvidence + matrixData; delete testdata/unsupported/case.pug and its manifest entry.
5. Add jade_case_test.go for A and B dialects, nested case, evaluate-once, no JavaScript execution (no `<script>`/`when`/`switch` in output), Copy/mixin interaction, and explicit diagnostics; replace the old unsupported-case case in jade_diagnostics_test.go.
6. Docs: PLAN.md §4.4 row deferred -> yes with semantics notes; document case semantics in docs/compiler-api.md (and docs/dialect-b.md for when values).
7. Verify: gofmt -l, go vet ./..., go build ./..., go test -race -count=1 ./...; independent reviewer; one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented on top of 0f8642e. Parser: dedicated caseNode (jade_parse.go parseCase/parseCaseBody, jade_node.go caseNode) replaces the upstream comment-only `{{/* switch */}}` emission. Emission: one captured value plus an eq chain (`{{ $__caseN := expr }}{{ if eq $__caseN (value) }}...{{ else if ... }}{{ else }}{{ end }}`), reusing the existing CondCase/CodeCaseWhen/CodeCaseDef format slots; built-in eq means no runtime helper and Go equality (no JS fallthrough/coercion). Binding: case expressions and when values go through the existing binding pass for both dialects, so each/mixin variables and B expressions work; nested case inherits scope. Diagnostics (all *jade.Error with file/line/column and no source): when/default outside a case, case with no when, non-branch body, missing when value, multiple when values, when after default, duplicate default. Evidence: testdata/matrix/case.pug executed by TestSupportMatrixExecution (string/int/bool, several when, default, nested, default-less); jade_case_test.go (A and B, no fallthrough, evaluate-once, loop vars, mixin copy, no-JS emitted shape, Go-equality errors, no RuntimeFuncMap needed); malformed shapes in jade_diagnostics_test.go. Removed testdata/unsupported/case.pug and its manifest row; PLAN.md §4.4 row deferred -> yes; case semantics documented in docs/compiler-api.md and docs/dialect-b.md. Gates: gofmt clean, go vet, go build, go test -race -count=1 ./... all pass.

Review round 1 (fresh subagent): 4/4 ACs PASS, 0 blocking findings, 9 non-blocking. Fixed in round 2: (a) parseCase now propagates lexer itemError tokens instead of masking them as a case-body shape error, and diagnoses a comment between branches explicitly (tests: case-body-indentation, case-comment-between-branches); (b) the case template variable is now allocated by the binding pass (binder.caseSeq) instead of at emission, so names are unique across inlined include files and emission is idempotent (test: TestCaseInIncludeIsUnique); (c) testdata/matrix/case.pug now renders a taken default branch so AC2 default *selection* is proven by fixture execution; (d) config_string.go table restored to uint8; (e) docs/decision-map.md "deferred gaps" range now starts at TASK-12; (f) config.go comment states the CondCase/CodeCaseWhen operand order for Config overrides. Deliberate deviation recorded: non-comparable / type-mismatched case values cannot be a compile-time diagnostic (the compiler has no type environment for caller data), so they are html/template execution errors ("incompatible types for comparison") pinned by TestCaseComparisonIsGoEquality and documented in docs/compiler-api.md; AC3 covers the shapes the compiler can decide (missing when/default, malformed heads, non-branch bodies, stray/duplicate/unreachable branches, multiple when values). Also documented that a malformed dialect A expression (`when 1 2`) is rejected by html/template at parse time, consistent with every other A expression.

Round-2 review (fresh subagent): 4/4 ACs PASS, 0 blocking findings, all nine round-1 findings verified fixed. Post-review polish addressing round-2 non-blocking items: (a) the when head now stops at a colon outside quotes/brackets (new lexer toStopColon), so documented string cases such as `when '10:30'` and `when '/a?b=1:2'` compile instead of failing with a misleading "unexpected character" diagnostic, while `when 1: p one` still opens an inline body (tests: string-with-colon, inline-branch-body); (b) nextCaseVar consults the scope so an author-declared `__case<N>` loop/mixin variable is not silently shadowed (test: TestCaseVariableDoesNotShadowAuthorVariables); (c) case inside extends/block covered (test: TestCaseInExtendedBlock); (d) branch-level itemError now has a dedicated diagnostic test; (e) when/default not direct children of a case now say so; (f) the case-comment diagnostic names the whole case body; (g) PLAN.md §10 open questions and docs/compiler-api.md malformed-shape list updated. Final gates after these changes: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented Pug `case expr` / `when value` / `default` as a server-side switch. Why: it was the last deferred iteration construct blocking the v1 matrix from being an honest Pug subset; decision-4 keeps it template semantics with source-located diagnostics, not JavaScript.

Changed: new caseNode/caseBranch AST (jade_node.go) and parseCase/parseCaseBody (jade_parse.go) replace the upstream comment-only emission; the binding pass (jade_bind.go) resolves the case expression and every when value for dialects A and B and allocates one reserved `$__case<N>` template variable per case, unique across includes/extends/mixins; emission is `{{ $__caseN := expr }}{{ if eq $__caseN (v) }}...{{ else if ... }}{{ else }}...{{ end }}` (config.go CondCase/CodeCaseWhen/CodeCaseDef), so the expression is evaluated once, comparisons are Go `eq` (no coercion), only the first match renders (no fallthrough) and no runtime helper is needed. The when-head lexer now ignores colons inside quotes/brackets. Malformed shapes are file/line/column diagnostics with no emitted source: when/default not a direct child of a case, case with no when, non-branch body, comment at branch level, missing when value, multiple when values, duplicate default, when after default, and lexer errors inside a case body.

Docs/fixtures: PLAN.md §4.4 row deferred -> yes (and §10 task range), docs/compiler-api.md case semantics (evaluation once, Go equality, optional default, no fallthrough, reserved names, runtime-only non-comparable errors), docs/dialect-b.md case section, docs/decision-map.md deferred range. testdata/matrix/case.pug executes string/int/bool, several when, a taken default, a default-less case, nested case and a colon value; testdata/unsupported/case.pug and its manifest row are gone; jade_case_test.go adds 15 executable/diagnostic tests; jade_diagnostics_test.go gains 13 case diagnostics.

Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass; TestSupportMatrixExecution/case and TestSupportMatrixCoverage prove the matrix row and the m-6 links; two independent reviewer rounds (fresh subagents) returned 4/4 AC PASS with 0 blocking findings.

Risks: a case value that is not comparable with a when value is an html/template execution error ("incompatible types for comparison") rather than a compile diagnostic, because the compiler has no type environment for caller data (documented, pinned by TestCaseComparisonIsGoEquality); a malformed dialect A expression in a case head is rejected by html/template at parse time, like every other A expression; decision-13 runtime-error mapping to Pug lines remains the pre-existing TASK-7 gap.
<!-- SECTION:FINAL_SUMMARY:END -->
