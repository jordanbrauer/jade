---
id: TASK-3
title: Fix each/range scope and reference emission
status: Done
assignee:
  - '@jorb'
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-10T23:56:00Z'
labels:
  - compiler
  - bug
milestone: m-1
dependencies:
  - TASK-1
type: task
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Joker/jade emits loop variables in comments, producing invalid html/template ({{/* name, user */}}{{ range users }}). The binding pass must declare unique template variables for each/range, rewrite references in loop bodies, and handle nested loops and mixins without corrupting strings or field names.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each val in items emits a valid range with a bound variable and works when executed.
- [x] #2 each val, key in items binds both variables with the correct order and scopes them to the loop body.
- [x] #3 Nested loops and loops inside if/else use unique variables and render correctly.
- [x] #4 References inside string literals, comments, and field names are not rewritten.
- [x] #5 Regression tests execute the rendered templates, not only golden text.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a scope/binding pass (jade_bind.go) that runs once before emission: a scope chain of declared template variables, a string/comment/selector-aware expression rewriter, and unique variable allocation for nested loops.
2. Bind each/range nodes in parseFor-created condNodes: parse `val in expr` and `val, key in expr`, bind the range expression in the enclosing scope, declare `$val`/`$key` (Go order: key, val) and rewrite loop-body references; use Go range/else for `each ... else`.
3. Extend the same pass to mixin parameters so mixin bodies reference `$param` instead of bare identifiers, without touching string literals, comments, or selector field names.
4. Update config emission (cond__for, cond__for_kv, code__for_else) and condNode.WriteIn; regenerate affected .tpl goldens.
5. Add executable fixtures under testdata/each/ (.pug + expected .html for basic, key/value order, nested/shadowed, loops in if/else, strings/comments/field names) and a test that compiles, parses with html/template, executes with fixture data, and asserts HTML.
6. Verify gofmt, go vet, go build, go test -race; then independent review.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented the scope/binding pass (jade_bind.go) wired into tree.WriteIn: each/range nodes now declare $val / $key (Go order: range $key, $val := expr), loop bodies, if/unless conditions, buffered/interpolated code and attribute expressions are rewritten, and nested loops that reuse a Pug name get unique template variables ($val, $val1). Mixin parameters use the same mechanism (including rest params); CopyTag and the mixin binder now copy attribute slices so one use cannot alias the declaration or another use. each...else now emits Go range/else instead of the invalid 'if gt len' wrapper. Emission change: cond__for/cond__for_kv replace the commented-out declaration; ReplaseTokens gained CondForKV and lost CondForIf. Regenerated 9 .tpl goldens (v1 code/each/extend/mixins/rss, v2 code/iteration/mixins, v2/inheritance/page-a) and added executable fixtures under testdata/each/ plus jade_each_test.go (compile, html/template parse, execute, compare HTML; exact-emission and reference-rewriting tests).

Independent review round 1 (fresh general-purpose subagent): 4/5 ACs PASS, 1 blocking finding. Finding: the variable allocator compared Pug names, not allocated template names, so 'each val in .Groups / each val in val / each val1 in $.Items / span= val' emitted two $val1 declarations and silently rendered the inner values. Fixed in (scope).unique/allocated: candidates are now rejected when "$"+cand is already bound in the scope chain. Regression coverage: testdata/each/nested.pug 'ul.deep' (depth-3 shadowing, emitted $val, $val1, $val11) renders group values, and reproduces the wrong output when the old name-only check is restored. Also addressed review nits: tree.Parse resets the bound flag (jade_bind.go bind is once per parse; TestBindAfterReparse), TestEachFixtures now rejects only the exact pre-fix commented range pattern instead of any {{/*, and conditional-else.pug covers a loop in an else branch. Review round 1 non-blocking items deliberately left: block bodies written inside a loop are bound in the root scope (block/extends composition is TASK-5), rest-parameter declaration values still use upstream's %#v of raw argument sources (pre-existing, mixin rest args), case inside each still emits an unmatched end (pre-existing, separate construct), and only .pug executable fixtures exist (.jade alias coverage is TASK-2). Config API change (CondFor 3 placeholders -> 2, CondForIf removed, CondForKV added) is recorded for TASK-9 to document. Per the owner instruction only one fresh reviewer was spawned, so the round-1 fix was verified with the failing-first depth-3 fixture plus the full gates instead of a second reviewer.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: added a scope/binding pass (jade_bind.go) that runs once from tree.WriteIn before emission. It keeps a lexical scope chain, allocates collision-free `$` template variables and rewrites references in each/range bodies, if/unless conditions, buffered and interpolated code, attribute expressions and mixin bodies, while leaving string literals, comments and selector field names untouched. each/range nodes now emit `{{ range $val := expr }}` / `{{ range $key, $val := expr }}` and `each ... else` uses Go range/else; the old commented-out declaration and the invalid `if gt len` wrapper are gone. CopyTag copies its attribute slices and the mixin binder works on copies, so a mixin use cannot alias its declaration or another use; tree.Parse resets the bound flag. Regenerated 9 .tpl goldens and added 8 executable .pug/.html fixtures under testdata/each/ plus jade_each_test.go and jade_bind_test.go.

Why: upstream emitted loop variables inside a template comment, so any template containing each produced html/template source that could not parse or execute (PLAN.md §3).

Verification: gofmt clean, go vet ./..., go build ./..., go test -race ./... all pass; every testdata/each fixture is compiled, parsed with html/template, executed with fixture data and compared against expected HTML; TestEachEmission pins exact range declarations for single, key/value, nested-shadowed and each-else; TestEachReferenceRewriting pins string/comment/selector preservation. Independent review: 4/5 ACs pass, 1 blocking finding (name allocator) fixed and covered by a depth-3 shadowing fixture that renders wrong output under the pre-fix allocator.

Risks/follow-ups: block bodies written inside a loop are bound in the root scope (extends/block composition is TASK-5); mixin rest-argument declaration values still use upstream's `%#v` of raw argument sources (pre-existing); `case` inside `each` still emits an unmatched `{{ end }}` (pre-existing, separate construct); `.jade` alias and full v1/v2 executable fixture harness are TASK-2; `ReplaseTokens.CondFor` now takes two placeholders, `CondForIf` was removed and `CondForKV` added — TASK-9 should document the published compiler API surface.
<!-- SECTION:FINAL_SUMMARY:END -->
