---
id: TASK-14
title: Implement rest mixin parameters
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T02:39:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects rest mixin parameters. Add variadic mixin arguments and binding.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A mixin with ...rest receives zero or more trailing arguments
- [x] #2 Rest parameter values are template data and bind correctly in the mixin body
- [x] #3 Too few or too many arguments produce diagnostics
- [x] #4 Executable fixtures cover rest arguments
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Parser/AST: accept a trailing rest parameter in mixin declarations, reject malformed rest declarations with source-located diagnostics, and validate call-site arity (too few required fixed arguments, too many arguments without a rest parameter) at each mixin use.
2. Binding/emission: bind fixed arguments as before and build the rest parameter as a template-data list via a `list` runtime helper, translating all arguments with the single Go-expression language in caller scope; remove the legacy broken rest emission path.
3. Matrix/fixtures: change PLAN §4.4 rest mixin parameters to yes, add testdata/matrix/mixin-rest.pug with zero/one/many/mixed fixed+rest cases and no-JavaScript assertions in jade_matrix_test.go, remove testdata/unsupported/mixin-rest.pug and its manifest row.
4. Tests: add jade_mixin_rest_test.go covering rest binding as template data, nested/list/index use with fixed params and blocks, arity and malformed-rest diagnostics with file/line/column, and no JavaScript; update RuntimeFuncMap API coverage for `list`.
5. Docs: document rest mixin parameters, arity diagnostics, and the `list` helper in docs/compiler-api.md, PLAN §4.3/§4.4 and docs/decision-map.md.
6. Verify gofmt, go vet, go build and go test -race -count=1 ./...; run an independent reviewer subagent, fix findings, check ACs with evidence, and commit TASK-14 with its backlog file.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented rest mixin parameters on top of e284942. Parser accepts a trailing ...rest declaration and diagnoses malformed rest declarations plus too-few/too-many call arity at the call site. Binder/emitter bind fixed arguments as before and build the rest parameter as a template-data list through the new RuntimeFuncMap 'list' helper, translating every argument in caller scope with the single Go-expression language. Added testdata/matrix/mixin-rest.pug plus jade_mixin_rest_test.go, removed testdata/unsupported/mixin-rest.pug and its manifest row, updated jade_matrix_test.go evidence, PLAN §4.3/§4.4/§10, docs/compiler-api.md and docs/decision-map.md. Gates green before review: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./....

Independent review round 1: AC #1-#4 PASS, 1 blocking finding (rest args were raw-concatenated into synthetic list(...), breaking parenthesized ternary arguments and quoting the wrapper in diagnostics). Fixed by storing raw rest argument sources in mixinNode.RestArgs and translating each individually in caller scope before building (list ...); added ternary and unsupported-argument regression coverage. Round 2 review: AC #1-#4 PASS, round-1 finding FIXED, 0 blocking findings. Non-blocking notes left as follow-up: pre-existing unparenthesized compound mixin-call arguments split by lexAttr (parenthesize them), and an extra nested rest-mixin test could directly guard RestArgs copying. Gates re-run green after fixes: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./....
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: implemented rest mixin parameters (...rest) in jade_parse.go, jade_bind.go, jade_node.go and jade_runtime.go. Declarations accept one trailing named rest parameter; fixed parameters and defaults bind as before. Call-site arity now reports source-located diagnostics for too few required fixed arguments, extra arguments without a rest parameter, and malformed rest declarations. Trailing rest argument sources are kept separately, translated individually in caller scope with the single Go-expression language, and bound as a template-data list via the new RuntimeFuncMap 'list' helper (empty slice for zero args). Updated PLAN §4.3/§4.4/§10, docs/compiler-api.md and docs/decision-map.md; added testdata/matrix/mixin-rest.pug with executable matrix evidence in jade_matrix_test.go and jade_mixin_rest_test.go; removed testdata/unsupported/mixin-rest.pug and its manifest row. Why: closes the deferred m-6 rest mixin parameter gap without adding JavaScript or another expression language. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./...; matrix and rest tests execute emitted html/template source with RuntimeFuncMap and assert rendered HTML, diagnostics, and no JavaScript. Review: round 1 found 1 blocking issue (fixed); round 2 verdict 4/4 ACs PASS, round-1 finding FIXED, 0 blocking findings. Risks/follow-ups: pre-existing lexer splits unparenthesized compound mixin-call arguments (parenthesize them); a nested rest-mixin test would add direct CopyMixin.RestArgs coverage but was left as a non-blocking note.
<!-- SECTION:FINAL_SUMMARY:END -->
