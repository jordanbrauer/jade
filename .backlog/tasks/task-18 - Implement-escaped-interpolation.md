---
id: TASK-18
title: Implement escaped interpolation
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T03:28:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 rejects backslash-escaped interpolation. Add literal interpolation syntax without evaluating it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Backslash-escaped interpolation renders the literal interpolation text
- [x] #2 Escaped and unescaped interpolation are distinguished in fixtures
- [x] #3 Malformed escapes produce diagnostics
- [x] #4 Executable fixtures cover text and attribute contexts
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Implement escaped-interpolation scanning/unescaping in the lexer/parser for text and quoted attribute literals (literal \#{...}/\!{...}, no evaluation), with source-located diagnostics for unterminated/malformed escapes and preservation of deferred TASK-19 attribute-interpolation detection.
2. Add executable matrix fixture testdata/matrix/escaped-interpolation.pug covering text and attribute contexts, escaped vs unescaped behavior, and no JavaScript execution; add jade_matrix_test.go execution evidence and targeted Go tests for diagnostics/emission.
3. Convert/remove testdata/unsupported/interpolation-escape.pug into malformed-escape diagnostic fixtures, update jade_fixture_test.go manifest, and update testdata/v2/interpolation.pug golden.
4. Update PLAN.md §4.4 matrix row (and related docs/README wording) from deferred to supported.
5. Run gofmt, go vet, go build, go test -race -count=1 ./...; self-verify ACs and request independent review.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented escaped interpolation in jade_lex.go/jade_parse.go/jade_interpolation.go: backslash-escaped \#{...} and \!{...} are scanned as literal text in text and quoted attribute literals, drop only the escape backslash, and are never evaluated; unterminated escapes are source-located diagnostics in both contexts. Deferred TASK-19 detection still fires for unescaped attribute interpolation even after an escaped literal. Added matrix fixture testdata/matrix/escaped-interpolation.pug plus jade_matrix_test.go evidence, targeted tests, XML coverage, converted v2 fixture golden, replaced unsupported/interpolation-escape.pug with malformed-escape fixtures, and updated PLAN §4.4/docs. Self-verified gofmt clean, go vet, go build, go test -race -count=1 ./... all green.

Independent reviewer round 1 verdict: 4/4 ACs PASS with 2 blocking findings. Fixed both: (1) parseAttributes now runs attribute-interpolation validation only when attrLiteral succeeds, so compact quoted-start expressions like title="a"+"#{X}" stay Go expressions; (2) escaped-interpolation brace scanning treats backslash-escaped quotes (including attribute delimiter escapes) as literal quotes, so valid escaped interpolations containing \"...\" or \'...\' no longer false-diagnose. Also made quoteAttrLiteral round-trip literal backslashes before escaped sigils so merged literal attributes keep them. Added regression tests for both reviewer cases, attribute \!{ malformed diagnostics, long-text/piped/tag-interpolation/script contexts, and XML. Re-ran gofmt clean, go vet, go build, go test -race -count=1 ./... all green. A round-2 resume was not available because the Agent tool did not return a resumable agent id; fixes were self-verified against the reviewer's exact reproductions.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented Pug backslash-escaped interpolation (\#{...} and \!{...}) as literal text in text and quoted attribute values, dropping only the escape backslash and never evaluating the content. Unterminated escapes are source-located diagnostics in both contexts; deferred TASK-19 detection still catches unescaped attribute interpolation and compact quoted-start attribute expressions keep working. Updated PLAN §4.4 to supported, added executable matrix fixture/evidence and targeted tests (including XML and text-context coverage), converted the v2 interpolation fixture/golden, and replaced the old unsupported fixture with malformed-escape fixtures. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./...
<!-- SECTION:FINAL_SUMMARY:END -->
