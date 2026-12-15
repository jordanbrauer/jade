---
id: TASK-19
title: Implement attribute-value interpolation
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T03:44:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 leaves interpolation inside quoted attributes unsupported. Add server-side interpolation in attribute values with correct contextual escaping.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Quoted attribute values containing interpolation compile and execute
- [x] #2 Interpolated values are escaped for the attribute context
- [x] #3 Unclosed or malformed interpolation produces diagnostics
- [x] #4 Executable fixtures cover URL, class, and data attributes
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Parse quoted attribute values for unescaped #{...} and !{...} segments in jade_interpolation.go with source offsets; keep escaped \#{...} literal and diagnose unclosed/empty/malformed interpolation at the sigil.
2. Track attribute fragment source positions in parseAttributes/tagNode and translate interpolation expressions in the binding pass with loop/mixin scope, preserving existing opaque quoted literals and mixin-argument behavior.
3. Emit interpolated attributes through html/template inline segments: escaped content via direct template actions and literal segments HTML-escaped, !{} via safeHTML under html/template attribute-context restrictions; support XML mode via xmlAttr and spread base args; keep existing non-interpolated emission shapes unchanged.
4. Add executable testdata/matrix/attr-interpolation.pug (URL, class, data, escaped vs trusted, loop binding, injection/no-JS proof) and matrix evidence; add malformed diagnostic fixtures under testdata/unsupported; replace the deferred test and add jade_attr_interpolation_test.go.
5. Update PLAN §4.3/§4.4 matrix row, docs/compiler-api.md, README and decision-map; remove testdata/unsupported/attr-interpolation.pug.
6. Self-verify gofmt, vet, build, go test -race -count=1 ./...; independent reviewer; finalize TASK-19 and make one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented quoted attribute-value interpolation: parseQuotedAttrInterpolation scans unescaped #{...} (escaped) and !{...} (trusted) segments with delimiter/escape handling; binder translates expressions in loop/mixin scope with fragment source positions; emitter emits literal segments HTML-escaped and direct context-escaped actions for #{}, safeHTML for !{} (still restricted by html/template attribute context), XML via xmlAttr, spread via spreadAttrs (trusted spread attrs now apply URL/JS/CSS/srcset filters). Added testdata/matrix/attr-interpolation.pug evidence, malformed fixtures, jade_attr_interpolation_test.go, and updated PLAN/docs/README/decision-map. Gates green.

Independent review round 1 found three blocking issues: delimiter-escaped Go strings containing braces were mis-scanned; printExpr inserted spaces between adjacent non-string segments in XML/spread/!= paths; mixed !{} plus siblings with &attributes collapsed escaping for the whole value. Fixed by scanning delimiter escapes as a logical Go-expression stream, switching printExpr to printf with one %v per segment, and adding per-segment spreadAttrs mode "interp" (plus context-aware URL query escaping and typed value parity). Round 2 passed all 4 ACs but found spread parity still only applied per-segment when a !{} segment was present; fixed so every bound interpolated base attribute uses per-segment spread rendering and added URL query/onclick/template.URL/template.JS/template.HTML spread parity tests. Followed two-review-round cap; final gates green: gofmt -l ., go vet ./..., go build ./..., go test -race -count=1 ./....
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented server-side interpolation in quoted attribute values using the single Go-expression language. Unescaped #{...} segments emit direct html/template actions so literal text is HTML-escaped and dynamic values receive attribute-context escaping (URL filtering/normalization, JS/CSS/srcset/plain escaping); !{...} segments go through safeHTML but remain restricted by html/template attribute context (unsafe URLs still become #ZgotmplZ, tags stripped/normalized). Ordinary quoted HTMX/Alpine/Tailwind values stay opaque, \#{...} stays literal, and mixin arguments keep their existing literal handling. Unclosed/empty/malformed interpolation is a source-located *jade.Error with no emitted source. XML output routes interpolated attributes through xmlAttr (always XML-escaped), and &attributes preserves per-segment literal/escaped/trusted rendering with URL query/typed-value parity.

Changed jade_interpolation.go, jade_parse.go, jade_bind.go, jade_node.go, jade_runtime.go; added jade_attr_interpolation_test.go, testdata/matrix/attr-interpolation.pug and malformed diagnostic fixtures; removed testdata/unsupported/attr-interpolation.pug; updated PLAN §4.3/§4.4, docs/compiler-api.md, README.md and docs/decision-map.md.

Verification: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass; matrix execution covers URL/class/data, escaped vs trusted, loop/mixin scope, XML, spread parity, diagnostics and no-JavaScript proof. Reviewer verdict: round 1 blocking findings fixed; round 2 4/4 ACs PASS with one spread-parity blocking finding fixed and covered by regression tests (two-review-round cap reached).

Risks/follow-ups: trusted base/spread attributes now consistently apply URL/JS/CSS/srcset contextual filters (a behavior improvement over pre-existing spread handling); interpolation is scoped to quoted tag attributes, not mixin arguments; spread path emulates html/template attribute-context escaping in the runtime helper.
<!-- SECTION:FINAL_SUMMARY:END -->
