---
id: TASK-8
title: Add the optional B Go-expression dialect
status: Done
assignee:
  - '@jorb'
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T22:44:00Z'
labels:
  - compiler
  - expressions
milestone: m-3
dependencies:
  - TASK-1
references:
  - decision-16
type: task
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After dialect A is correct, add an Amber-style Go-expression front end that translates a documented Go expression subset to template funcs. B is explicit and optional; A output is unchanged when B is off.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 B supports arithmetic, comparisons, boolean logic, parentheses, selectors, calls, and a simple ternary using Go semantics.
- [x] #2 Bare identifiers map to the data root or scoped variables only in B mode; A mode behavior is unchanged.
- [x] #3 Unsupported expressions (index/slice, closures, statements) produce explicit diagnostics or documented helper calls.
- [x] #4 Runtime helpers are available through a documented RuntimeFuncMap and covered by execution tests.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add an explicit Dialect type (DialectA default, DialectB) selected through a compiler option and a package-level ParseDialect entry point; propagate it to included/extended trees; keep Parse/Preprocess and all A emission paths byte-identical.
2. Implement a B expression translator over go/parser.ParseExpr: bare identifiers -> .Field or a bound $var, $name preserved, selectors, calls, unary/binary operators to helper funcs, parentheses, a top-level ternary, and bracket index/slice to index/slice; reject closures, statements, composite/pointer/type-assertion literals and other unsupported nodes with source-located diagnostics.
3. Add the documented RuntimeFuncMap with the arithmetic and ternary helpers (Go numeric semantics, no JS coercion) plus execution tests for each helper; emit strict Go boolean operators through template and/or/not.
4. Wire B into the binding pass and the emitter without touching A: skip filterString for already-translated B expressions, translate tag/mixin attributes, code nodes, conditions, each sources and mixin arguments.
5. Add testdata/b fixtures (rendering page with arithmetic/comparison/boolean/ternary/selector/call/index/slice and a B-mode loops/mixins page) plus B-mode diagnostics fixtures/tests; compile -> html/template parse -> execute and compare goldens.
6. Prove A non-regression (existing fixture/emission/diagnostic suites plus an explicit A-output equality test), document the dialect selection and helper surface in README/docs/hex-integration.md, run gofmt/vet/build/test -race, get one independent review, fix findings, finalize and commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Blocked until decision-16 (B expression subset) moves from proposed to accepted.

Groom 2026-12-11: decision-16 accepted with bracket access translated via index/slice helpers; task unblocked.

Implemented slice 1-5: (1) Dialect type with DialectA zero/default and DialectB, WithDialect compiler option, ParseDialect entry point, dialect propagation into included/extended trees; (2) go/parser-based B translator (jade_bexpr.go) for bare identifiers, $vars, selectors, calls/methods, unary/binary operators, parentheses, top-level/parenthesised ternary, index/slice, with source-located diagnostics for closures, composite literals, statements, type assertions, pointers, variadic spreads and three-index slices; (3) documented RuntimeFuncMap (jade_runtime.go) with add/sub/mul/div/mod/neg/pos/ternary and Go numeric semantics (no int/float coercion, integer division/modulo, unsigned negation wraps), plus Go-template and/or/not comparisons; (4) B wired through the binding pass and emitter, bypassing filterString only for translated B expressions; (5) executable fixtures testdata/b/expressions.pug, control.pug and includes/page.pug with .html goldens plus unsupported-* diagnostics fixtures, and jade_bexpr_test.go covering compile -> html/template parse with RuntimeFuncMap -> execute, helper execution/errors, explicit selection and A-default non-regression. Docs: README, docs/dialect-b.md, docs/hex-integration.md and PLAN.md updated. Gates green; A output proved byte-identical for every existing v1/v2/each/frontend/compiler/includes fixture by diffing jade.Parse output from HEAD and the working tree.

Independent review round 1 (fresh general-purpose subagent): 4/4 ACs PASS with 3 blocking findings. Fixed all three: (1) Pug class shorthand and merged/repeated attributes failed B because tagNode.attr merges fragments into `part " " part`; B now keeps all-literal merges as one literal (`div.foo.bar` -> class="foo bar") and translates mixed fragments into `(print part " " part)` (jade_bind.go attrExpr/mergedAttr/splitMergedAttr/quoteAttrLiteral). (2) Quoted client-side attribute literals were parsed as Go strings, so `C:\Users` and `@click="re = /\d+/g"` failed/changed; B now leaves any whole quote-delimited Pug literal untouched on the existing attrLiteral path (decision-15), and merged literal fragments avoid strconv.Quote so backslashes survive. (3) B diagnostics from included/extended files named the root tree and root position; binder expressions now carry the owning tree and call owner.fail, and mixin use-site arguments report at the use site (jade_bind.go expr/exprB signature, jade_parse.go parseMixinUse). Regression coverage added: shorthand/merged/mixed class fixtures, Windows-path and regex client attributes, B extends success, nested index/slice and indexed selector, include/extends diagnostic fixtures with expected file+line, and selector-on-literal rejection. Also addressed non-blocking nits: selector on literal/predeclared value is now a diagnostic, and docs/dialect-b.md documents quoted attribute opacity, backtick `${}` behavior, same-dynamic-type arithmetic, and/or operand behavior, eager ternary branches and conversion calls. Re-ran gofmt/vet/build/test -race and repeated the all-A-fixture byte-identical diff against 24b8ac5.

Independent review round 2 (fresh general-purpose subagent; round-1 reviewer id was not exposed by the Agent tool, so a new reviewer was used): 4/4 ACs PASS, round-1 findings F1/F2/F3 FIXED, no new blocking findings. Non-blocking items addressed after round 2: merged attribute fragments are now kept structurally on tagNode.AttrFrags instead of being re-split from the joined string, so `div.foo(class=Greeting + " " + User.Name)` compiles and expression-only class merges (`div(class=Greeting class=User.Name)`) are covered by the expressions fixture; float32 arithmetic now computes in float32 to match Go rounding; the unsigned-negation test uses uint64 for portability; docs note that inside each the root is `$.Root` and that a standalone nil is a runtime error. Post-review re-ran gofmt/vet/build/test -race and repeated the all-A-fixture byte-identical diff against 24b8ac5. Remaining non-blocking follow-ups deliberately not fixed in this ticket: mixin parameter *defaults* copied from a declaration are still bound/translated in the caller scope (pre-existing mixin-default semantics, A unchanged; B can mis-resolve a default that names a loop variable), mixin argument expressions containing spaces are truncated by the pre-existing lexer (A does the same at 24b8ac5; lexer scope, TASK-4), and B `&&`/`||` are template and/or (operand-returning, documented) rather than strict typed Go bools.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: added an explicitly selectable dialect B without changing dialect A. New `Dialect` type (DialectA zero/default, DialectB), `ParseDialect`, `WithDialect`, and dialect propagation into included/extended trees. New go/parser-based B translator (jade_bexpr.go) maps bare identifiers to `.Field` or bound `$var`s, preserves `$name`, translates `+ - * / %`, comparisons, `&& || !`, unary `+ -`, parentheses, selectors, function/method calls, a top-level/parenthesised ternary, and index/slice to `index`/`slice`. Closures, statements, composites, pointers, type assertions, selector-on-literal, variadic spreads and three-index slices are source-located diagnostics that name the owning include/extends file. New `RuntimeFuncMap` (add/sub/mul/div/mod/neg/pos/ternary) implements Go numeric semantics (same dynamic type, integer division/modulo, divide-by-zero errors, unsigned negation wraps, float32 arithmetic in float32); comparisons/boolean logic use the html/template built-ins. B quoted attributes stay opaque Pug literals (decision-15), and class shorthand/duplicate attributes keep their parsed fragments so literal, mixed and expression-only merges all translate. Added testdata/b fixtures (expressions, control, include, extends; unsupported diagnostics) and jade_bexpr_test.go covering compile -> html/template parse with RuntimeFuncMap -> execute, every helper and its error path, explicit selection, includes/extends and diagnostic file/line. Docs: new docs/dialect-b.md plus README, docs/hex-integration.md and PLAN.md updates.

Why: decision-16 makes B an explicit Go-expression subset and PLAN Phase 3 requires arithmetic, comparisons, boolean logic and a ternary to render correctly while A stays the default.

Verification: gofmt clean; go vet ./...; go build ./...; go test -race -count=1 ./... pass. TestDialectBFixtures executes four B fixtures to goldens; TestDialectBDiagnostics covers seven unsupported cases including included/extended files; TestRuntimeFuncMapExecution covers all eight helpers and their type/divide/ternary errors; TestDialectADefaultUnchanged proves explicit selection. A non-regression was verified independently by diffing jade.Parse output and diagnostics for all 82 pre-existing v1/v2/each/frontend/compiler/includes/unsupported fixtures against a worktree of 24b8ac5: byte-identical.

Review: round 1 found 3 blocking findings (class/merged attributes, quoted client attributes parsed as Go, included/extended diagnostic location); all fixed with regression fixtures. Round 2 returned 4/4 ACs PASS and no new blocking findings.

Risks/follow-ups: mixin parameter defaults copied from a declaration are still bound in the caller scope (pre-existing mixin-default semantics; B can mis-resolve a default that names a loop variable); mixin argument expressions containing spaces are truncated by the pre-existing lexer (A does the same at 24b8ac5; TASK-4 lexer scope); B `&&`/`||` are template and/or (operand-returning and truthiness-based, documented) rather than strict typed Go bools; a ternary nested inside another operator is a diagnostic, not supported.
<!-- SECTION:FINAL_SUMMARY:END -->
