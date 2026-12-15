---
id: TASK-15
title: Implement attribute spread with &attributes
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T02:56:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred Pug 3 gap from TASK-4. The v1 compiler rejects &attributes. Add map attribute spreading and class/id merge semantics.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 &attributes(map) emits each entry as an attribute
- [x] #2 class and id merges follow Pug semantics
- [x] #3 Escaping and boolean attributes behave correctly
- [x] #4 Executable fixtures cover spread and diagnostics for non-map values
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Lex and parse `&attributes(expr)` on tags into a typed spread entry with source positions; reject malformed/empty spreads and spread on mixin calls with source-located diagnostics (AC #1, #4).
2. Bind spread expressions through the single Go-expression translator in the active scope; reject statically non-map literals at compile time (AC #1, #4).
3. Add the `spreadAttrs` runtime helper: map reflection, deterministic key order, class merge and explicit last-wins id conflict/removal, boolean true/false/nil semantics, HTML attribute escaping and URL scheme filtering (AC #1, #2, #3).
4. Emit spread tags with merged class/id passed through `spreadAttrs` while preserving existing attribute emission when no spread is present (AC #1, #2).
5. Add executable fixture testdata/matrix/attr-spread.pug plus jade_attr_spread_test.go for spread, class/id merges, escaping/booleans, runtime non-map errors and static diagnostics; delete/convert testdata/unsupported/attr-spread.pug (AC #1-#4).
6. Update PLAN §4.4 row to supported, docs/compiler-api.md (attributes, RuntimeFuncMap), README, and matrix evidence; remove deferred diagnostic manifest entry (AC #1-#4).
7. Verify: gofmt -l ., go vet ./..., go build ./..., go test -race -count=1 ./...; independent reviewer; finalize TASK-15 and one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented Pug &attributes(expr) on tags through lexer/parser/binder/emitter with attrSpread AST storage and CopyTag support; source-located diagnostics cover malformed/empty spreads, mixin-call spread and statically non-map literals/scalar expressions. Added RuntimeFuncMap helper spreadAttrs: string-keyed map reflection, deterministic ordering, class space-merge, id/duplicate last-write-wins (spread overrides tag, later spread wins, false/nil removes id), true boolean name="name", false/nil omission, html/template-parity attribute escaping/classification (plain HTML escaping, URL filter+normalization, on* JS/JSON quoting, style CSS filter, srcset per-candidate filter, trusted template.URL/CSS/JS/Srcset), and execution errors for dynamic non-map/non-string-key/invalid-name/unsupported types. Tags with spreads route base attributes through spreadAttrs preserving static literal, raw != and dynamic != trusted-HTML modes. Evidence: testdata/matrix/attr-spread.pug executed by TestSupportMatrixExecution with no-JS assertions; PLAN §4.4 row changed to yes and TestSupportMatrixCoverage passes; jade_attr_spread_test.go covers map types, class/id merges, escaping/boolean behavior, html/template parity (onclick incl non-string fmt.Stringer, data-href, xlink:href, srcset, style, URL normalization, dynamic/static != base attrs), each/mixin scope, runtime errors and compile diagnostics; testdata/unsupported/attr-spread.pug removed and replaced by attr-spread-non-map.pug; PLAN, docs/compiler-api.md and README updated. Review: round 1 blockers (base class false, attr-type parity) fixed with regression tests; round 2 blockers (non-string Stringer on* escaping, base != raw/trusted-HTML propagation) also fixed with new parity tests. Gates: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass. Review cap reached before a third re-review; round-2 blockers are covered by new tests and full gates. Risks/notes: CSS/srcset/URL escaping is a conservative mirror of html/template internals rather than its unexported escapers; trusted template.URL skips normalization; tag class/id values are ordered before spread values even if a spread is written before later attributes.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: implemented Pug &attributes(expr) attribute spread on tags with a typed attrSpread AST, lexer/parser/binder/emitter support, the spreadAttrs RuntimeFuncMap helper (map spread, class/id merge rules, boolean/escaping/URL/CSS/JS/srcset attribute-context behavior), compile-time and runtime diagnostics for non-map values, a PLAN §4.4 supported row, docs/README updates, and executable matrix/diagnostic fixtures. Why: close the deferred Pug 3 attribute-spread gap on the single Go-expression, html/template-emitting compiler without JavaScript or codegen. Verification: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... green; matrix fixture executes, unsupported fixtures assert file/line/column diagnostics and no emitted source. Risks: conservative local mirror of html/template CSS/srcset/URL escaping, trusted template.URL normalization skipped, and tag attributes are treated before spreads in class/id merge order.
<!-- SECTION:FINAL_SUMMARY:END -->
