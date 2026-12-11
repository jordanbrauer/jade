---
id: TASK-6
title: Preserve HTMX, Alpine, and Tailwind attributes and values
status: Done
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T22:24:00Z'
labels:
  - compiler
  - frontend
milestone: m-3
dependencies:
  - TASK-1
references:
  - decision-15
type: task
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The default hex stack relies on HTMX, Alpine, and Tailwind attribute syntax. The compiler must preserve opaque client-side expressions and arbitrary values verbatim; this is a hard prerequisite for hex adoption.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A fixture page with hx-*, x-*, @click, :class, x-on:, hx-on::, and Tailwind arbitrary values compiles, parses, and renders with every attribute name and value intact.
- [x] #2 Quoted attribute values containing quotes, braces, brackets, parentheses, and colons parse as one value.
- [x] #3 Client-side JavaScript is never evaluated or rewritten.
- [x] #4 The fixture is part of the default test suite.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Lexer: make quoted attribute values escape-aware so a value containing \" or \' stays one token while brackets, braces, parens and colons are already consumed inside quotes.
2. Emitter: emit a single quoted literal attribute value through a literal path that only decodes a backslash-escaped delimiter and then HTML-escapes it, so Alpine/HTMX/Tailwind values are never run through the Go-expression string filter (no quote-style rewriting, no injected backslashes); keep backtick and Go-expression attribute paths unchanged.
3. Add testdata/frontend/interop.pug plus its rendered golden interop.html covering hx-*, x-*, @click, :class, x-on:, hx-on::, Tailwind arbitrary values, punctuation-quoted values and one Go expression attribute.
4. Add jade_frontend_test.go: compile the fixture through jade.New(fsys).Compile, parse and execute it with html/template, compare the rendered HTML to the golden, and parse the rendered HTML with x/net/html to assert every attribute name and decoded value verbatim; assert client expressions are not evaluated or rewritten.
5. Document the attribute preservation contract in docs/hex-integration.md.
6. Verify: gofmt, go vet, go build, go test -race -count=1, independent review, then finalize and one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Blocked until decision-15 (attribute preservation) moves from proposed to accepted; PLAN D15 records the same direction.

Groom 2026-12-11: decision-15 accepted; task unblocked.

Implemented: lexer quoted attribute values now honour backslash-escaped delimiters as one token (toClosingQuote); quoted single/double-quoted attribute values take a literal emission path that only decodes an escaped delimiter before HTML entity encoding, so filterString no longer injects backslashes or rewrites quotes. Fixture testdata/frontend/interop.pug + interop.html and jade_frontend_test.go assert every attribute name/decoded value via x/net/html, and that the emitted source holds only the two deliberate dialect-A actions. Docs: decision-15 contract recorded in docs/hex-integration.md. Found but out of scope: parseAttributes assigns the `!=`/unescaped flag to the preceding attribute when a list mixes `=` and `!=` (e.g. div(escaped="<code>" unescaped!="<code>")), pre-existing; noted for a follow-up ticket.

Verification evidence: (AC1) go test -run TestFrontendAttributeInterop -v . — jade.New(os.DirFS(testdata)).Compile(frontend/interop.pug) parses and executes with html/template, matches testdata/frontend/interop.html, and compares every id-ed element attribute-by-attribute after x/net/html entity decoding against the table written from the fixture source. (AC2) go test -run TestQuotedAttributeValuesStayOneValue -v . — 10/10 subtests cover quotes, escaped quotes before a space, braces, brackets, parens, colons, hx-on:: and nested double quotes, each asserting exactly two attributes (id + value) so a split value fails. (AC3) the same tests require the emitted source to hold exactly two template actions (the deliberate .URL/.Class attributes), no backslash escapes and no ternary( translation, and the DOM values keep `count += 1`, `open ? 'a' : 'b'`, `$event`, `console.log('saved')` literal. (AC4) no build tag or skip; go test -race -count=1 ./... runs both tests. Mutation check: reverting jade_lex.go+jade_node.go makes both tests fail (injected backslashes, unterminated attribute list); the reviewer reproduced this independently at 821aa87.

Independent review (fresh subagent, round 1): AC table 4/4 PASS, 0 blocking findings; reviewer ran gofmt/vet/build/test -race plus the targeted tests, diffed backtick, Go-expression, boolean and != paths against 821aa87 (identical), and confirmed go.sum is unchanged and the x/net promotion is test-only. Non-blocking findings addressed: docs now state the trailing-backslash rule, that only the delimiter quote is decoded, and no longer overstate backtick interpolation. Not addressed in this ticket: pre-existing parseAttributes bug that assigns the != flag to the preceding attribute in a mixed list, and pre-existing backtick ${...} interpolation that html/template rejects; both reproduce at 821aa87 and need follow-up tickets.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: quoted attribute lexing (jade_lex.go toClosingQuote) and emission (jade_node.go attrLiteral/isQuoteQuoted/WriteIn) so HTMX/Alpine/Tailwind names and single- or double-quoted values reach the rendered DOM exactly; the only translations are undoing an escaped delimiter and HTML entity encoding, and values are no longer run through the Go-expression string filter (which injected backslashes and rewrote quote styles). Added the decision-15 fixture testdata/frontend/interop.pug + interop.html and jade_frontend_test.go (jade.New(fsys).Compile -> html/template parse+execute -> golden -> per-element attribute comparison with x/net/html, plus a punctuation table asserting one value per attribute). Documented the contract in docs/hex-integration.md; promoted golang.org/x/net to a direct test dependency (same version, go.sum unchanged).

Why: decision-15 makes verbatim HTMX/Alpine/Tailwind attributes a hard prerequisite for hex adoption; before this change hx-vals/x-data JSON built from a single-quoted Pug value reached the browser with injected backslashes, and escaped quotes stayed backslashed.

Verification: gofmt clean; go vet ./...; go build ./...; go test -race -count=1 ./...; targeted TestFrontendAttributeInterop and TestQuotedAttributeValuesStayOneValue pass and fail when the fix is reverted; 25s FuzzParse run clean; reviewer: 4/4 ACs PASS, 0 blocking findings.

Risks: a quoted attribute value ending in a lone backslash is now a compile-time diagnostic (documented); pre-existing and out of scope: parseAttributes assigns the != flag to the preceding attribute in mixed lists, and backtick ${...} interpolation emits a template action html/template rejects.
<!-- SECTION:FINAL_SUMMARY:END -->
