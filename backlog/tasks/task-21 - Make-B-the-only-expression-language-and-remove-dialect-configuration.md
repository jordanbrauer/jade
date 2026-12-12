---
id: TASK-21
title: Make B the only expression language and remove dialect configuration
status: Done
assignee: []
created_date: '2026-12-12T17:28:00Z'
updated_date: '2026-12-12T17:40:00Z'
labels:
  - compiler
  - expressions
  - api
milestone: m-4
dependencies:
  - TASK-9
references:
  - decision-18
type: enhancement
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The fork is a rewrite, not a compatibility project. A was a scaffold and an optional B dialect is unnecessary product/API surface. Make the B-style Go-expression model the only expression language, remove the Dialect/A/B configuration, migrate fixtures/docs to the single syntax, and keep RuntimeFuncMap/safeHTML.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Dialect, DialectA, DialectB, ParseDialect and WithDialect are removed; Parse, Preprocess, New and Compile use the B expression model unconditionally.
- [x] #2 All compiler fixtures/tests use the single expression syntax and pass; A/B non-regression tests are removed or replaced with single-language coverage.
- [x] #3 Single-language coverage includes operators, selectors, calls, index/slice, ternary, interpolation, attributes, each, case, mixins, includes/extends, safeHTML and diagnostics.
- [x] #4 README, PLAN, compiler API docs, support matrix and decision map describe one expression language; docs/dialect-b.md is removed or merged into the compiler API.
- [x] #5 No dialect configuration or consumer selection remains; RuntimeFuncMap remains documented. No JavaScript execution or Go codegen is added.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Remove the dialect API: delete jade_dialect.go; drop Dialect/DialectA/DialectB/ParseDialect/WithDialect and the tree/compiler plumbing so Parse, Preprocess, New and Compile run the Go-expression model unconditionally (AC1, AC5).
2. Rename the translator off A/B jargon (jade_bexpr.go -> jade_expression.go) and collapse node emission to the one expression path; delete the A-only identifier rewriter and the A-only `block` operand diagnostics that only existed to guard A emission (AC1, AC5).
3. Migrate fixtures to the single syntax: testdata/b -> testdata/expressions, plus testdata/v1, v2, each, matrix, frontend, compiler, includes and unsupported rewritten from `.Field`/printf/eq actions to bare identifiers and Go operators (AC2, AC3).
4. Migrate tests: drop dialect helpers and TestDialect* non-regression tests, rewrite inline Pug sources, and keep/expand single-language coverage for operators, selectors, calls, index/slice, ternary, interpolation, attributes, each, case, mixins, includes/extends, safeHTML and diagnostics (AC2, AC3).
5. Docs: merge docs/dialect-b.md into docs/compiler-api.md and delete it; update README, PLAN (4.3/4.4/5.2/5.6/Phase 3/8/11/12), support matrix and docs/decision-map.md so one expression language is described (AC4).
6. Verify with gofmt, go vet ./..., go build ./..., go test -race -count=1 ./... (executable html/template parse+execute for every positive fixture), regenerate goldens only where rendering intentionally changed, then independent review, AC checklist, notes/final summary, Done and one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
What changed
- Removed the dialect API and model: deleted jade_dialect.go and dropped Dialect/DialectA/DialectB/ParseDialect/WithDialect, the tree/compiler dialect fields, and the validity checks. Parse, Preprocess, ParseFile, ParseWithFileSystem, New and Compile all run the Go-expression translator unconditionally.
- Collapsed emission to one expression path: renamed jade_bexpr.go -> jade_expression.go and its internals (translateExpression, expressionParse, binaryOps, normalizeQuotes, arith*/ternaryValue/negValue/posValue, isConstant); deleted the A-only identifier rewriter, filterString/filterPlus/filterJsEsc, ternaryExpr, unescapedAttrExpr and TestStrFilter; tag/code/mixin/case emission no longer branches on a mode.
- Diagnostics now read `unsupported expression "<src>": <cause>`; a bare `block` operand is an ordinary data identifier per decision-18, so the A-only "block is a statement placeholder" diagnostics and testdata/unsupported/mixin-block-expression.pug were removed; statement forms (`block` placeholder, `if/unless block` presence fold, `else if block`, named blocks) are unchanged.
- Fixtures migrated to the single syntax: testdata/b -> testdata/expressions; v1, v2, each, matrix, frontend, compiler, includes and unsupported sources rewritten from `.Field`/printf/eq/not/gt actions to bare identifiers and Go operators; example/v1.0/actions updated. No golden .html needed regeneration: rendering is byte-identical.
- Tests: removed dialect helpers, TestDialectADefaultUnchanged, TestDialectUnknown and the A/B non-regression framing; renamed TestDialectB* to expression tests; migrated inline sources; added TestPublicAPIExpressionModel (Parse == Preprocess == Compile == Compiler.Preprocess), TestMixinBlockBlockOperandIsData (including `!= block` and `#{block}`) and kept full coverage for operators, selectors, calls, index/slice, ternary, interpolation, attributes, each, case, mixins, includes/extends, safeHTML and diagnostics.
- Docs: merged docs/dialect-b.md into docs/compiler-api.md `## Expressions` and deleted it; rewrote README, PLAN (§4.1-4.4, §5.2/5.5/5.6, Phase 3, §7/8/11/12), the support matrix row and docs/decision-map.md; marked decision-2 and decision-16 superseded by decision-18; updated the two agent-skill PLAN references.

Evidence
- gofmt -l . clean; go vet ./...; go build ./...; go test -race -count=1 ./... green.
- Every positive fixture is compiled, parsed with stdlib html/template and executed against its golden (TestUpstreamFixtures, TestEachFixtures, TestExpressionFixtures, TestSupportMatrixExecution, TestFrontendAttributeInterop, TestCompilerInheritanceComposes).
- Diagnostics assert file, line, column and message (TestExpressionDiagnostics, TestParseDiagnostics, TestUnsupportedFixtures, TestCompilerDiagnostics).
- RuntimeFuncMap/safeHTML unchanged and documented; no JavaScript execution or Go codegen added; go.mod/go.sum unchanged.

Review
- Round 1: APPROVE, 5/5 ACs PASS, 0 blocking findings; non-blocking notes addressed (lex hint, docs case pointer, B-jargon renames, block-operand coverage).
- Round 2: APPROVE, 5/5 ACs PASS, 0 blocking findings, all follow-up fixes verified.

Risk / left out
- A-only raw actions and `.Field` expressions are gone by design; consumers must use the single expression model (decision-18).
- No m-6/m-7 feature implemented. Legacy Config/ReplaseTokens (including GolangMode) is untouched pre-existing API, not dialect selection.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Made the Go-expression model the only expression language and removed the dialect API.

Changed: deleted jade_dialect.go and all Dialect/DialectA/DialectB/ParseDialect/WithDialect plumbing so Parse, Preprocess, ParseFile, ParseWithFileSystem, New and Compile always translate expressions; collapsed node emission to the one translator (jade_bexpr.go -> jade_expression.go) and deleted the A-only rewriter/helpers; migrated all fixtures (testdata/b -> testdata/expressions, plus v1, v2, each, matrix, frontend, compiler, includes, unsupported) and tests to bare identifiers and Go operators; replaced the A-only block-operand diagnostics with positive single-language coverage; merged docs/dialect-b.md into docs/compiler-api.md and rewrote README/PLAN/support matrix/decision map; marked decision-2/16 superseded by decision-18.

Why: A/B selection was a development scaffold that leaked into the public API and doubled every expression path, fixture and doc (decision-18).

Verification: gofmt clean, go vet, go build, go test -race -count=1 ./... green; every positive fixture compiles, parses as stdlib html/template and executes against its golden (rendering unchanged); diagnostics assert file/line/message; RuntimeFuncMap/safeHTML retained and documented; no JavaScript execution or Go codegen. Independent review: 2 rounds, APPROVE both, 5/5 ACs PASS, 0 blocking findings.
<!-- SECTION:FINAL_SUMMARY:END -->
