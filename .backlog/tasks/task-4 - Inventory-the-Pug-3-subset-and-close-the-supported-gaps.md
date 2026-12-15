---
id: TASK-4
title: Align the v1 Pug support matrix and trusted-output coverage
status: Done
assignee: []
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-12T17:21:00Z'
labels:
  - compiler
  - docs
milestone: m-3
dependencies:
  - TASK-1
references:
  - decision-12
  - decision-14
  - decision-17
  - TASK-11
  - TASK-12
  - TASK-13
  - TASK-14
  - TASK-15
  - TASK-16
  - TASK-17
  - TASK-18
  - TASK-19
  - TASK-20
type: task
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
PLAN defines an honest Pug subset. TASK-2 added executable fixtures and diagnostics; this task aligns the support matrix with actual v1 behavior, covers decision-14 explicit unescaped output, and links every deliberately deferred Pug construct to its m-6 task. Deferred features are not implemented here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A documented support matrix lists supported, restricted, and deferred/rejected Pug constructs and matches actual v1 compiler behavior.
- [x] #2 The decision-14 trusted-output path is implemented and tested: #{} and = stay escaped; !{} and != use the documented safeHTML helper; text and attribute contexts are covered; the mixed =/!= attribute-flag bug is fixed or explicitly diagnosed.
- [x] #3 Every supported row has an execution test; every deferred or rejected construct has a source-located diagnostic test and is linked to its m-6 task.
- [x] #4 No JavaScript execution or Go code generation is introduced, and deferred feature work is not implemented in this task.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add SafeHTML/safeHTML to the runtime helper surface and emit !{} and != text through it; keep #{} and = escaped; diagnose attribute-value interpolation as deferred to TASK-19.
2. Fix parseAttributes so each attribute keeps its own =/!= flag (both orderings), and emit unescaped attribute values through safeHTML in dialects A and B; assert emitted markers and rendered HTML.
3. Add testdata/matrix fixtures plus per-row execution tests for every supported/restricted matrix row, and a coverage test that parses the PLAN.md §4.4 matrix so rows cannot drift.
4. Add testdata/unsupported/attr-interpolation.pug and tag every deferred/rejected diagnostic fixture with its feature and m-6 task; assert the task files exist and each matrix deferred row is covered.
5. Align PLAN §4.3/§4.4/§4.5, README, docs/hex-integration.md, docs/dialect-b.md and docs/decision-map.md with the actual v1 behavior; document safeHTML and the restricted attribute/script contexts.
6. Verify gofmt, go vet ./..., go build ./..., go test -race -count=1 ./...; then independent review and one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
v1 scope: align the support matrix with actual compiler behavior; cover decision-14 safeHTML/unescaped-output and the mixed =/!= attribute-flag bug; link every deferred construct to its m-6 task. Deferred Pug gaps are m-6 TASK-11..TASK-20. decision-13 runtime html/template error mapping remains a TASK-7 coverage gap.

Implemented the decision-14 trusted-output path: SafeHTML/safeHTML is in jade.RuntimeFuncMap(), !{} and != emit {{ safeHTML (...) }} in A and B, # {}/= stay escaped. Text, script/style, attribute and quoted-literal contexts are covered by testdata/matrix/trusted.pug plus A/B tests. Fixed the mixed =/!= attribute-flag bug in parseAttributes (each attribute keeps its own flag; regression fixture testdata/matrix/mixed-attrs.pug asserts emitted markers in all four orderings). Attribute-value interpolation in quoted values is now a source-located TASK-19 diagnostic (testdata/unsupported/attr-interpolation.pug), with backtick values left opaque. testdata/v1/dynamicscript.pug now uses #{.UsersJSON} with template.JS because safeHTML is an HTML-text marker and html/template JS-escapes it in a script context. Aligned the PLAN §4.4 matrix (yes/restricted/deferred/rejected), corrected the conditional-boolean-attribute claim to literal-only presence and dynamic string rendering, and added jade_matrix_test.go, which parses the PLAN matrix and enforces execution evidence per supported row and a diagnostic fixture plus m-6 task file per deferred/rejected row. Updated README, docs/hex-integration.md, docs/dialect-b.md and docs/decision-map.md. Gates: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass.

Independent review round 1 found two blocking issues: merged/duplicate attributes with != emitted an invalid single-command safeHTML expression and dropped the duplicate != flag, and a bare boolean after a quoted attribute value produced invalid template source. Both are fixed. tagNode.attr now ORs AttrUesc on merge and unescapedAttrExpr emits safeHTML (print ...) for merged A values; mixed-attrs.pug covers both merge orders, class merge, and A+B tests assert emitted markers and rendered HTML. parseAttributes now flushes a completed quoted value when the next token is a bare attribute name (isBareAttrName), without splitting expression tails such as Count > 2 ? "many" : "few"; supported.pug uses input(type='checkbox' checked) and all B fixtures still pass. Round-2 review: ACs 4/4 PASS, 0 blocking findings. Its non-blocking items N1-N4 were also addressed: a mixin-argument interpolation test pins that TASK-19 diagnostics apply to attributes only; the PLAN literal-attribute note now states the exact separator rule; GolangMode merged unescaped attributes are commented as a diagnosed case; and the mixed fixture path is shared so the orphan check cannot be bypassed. Post-fix gates: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./....

Groom 2026-12-12: TASK-13 moved from m-6 to m-7 as Lua-backed L2/L3 work; the matrix test now accepts m-6 or m-7 deferred task links.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented and documented the decision-14 trusted-output boundary and aligned the v1 Pug support matrix with actual compiler behaviour. SafeHTML (exposed in jade.RuntimeFuncMap as safeHTML) now backs !{} and != in both dialects while #{} and = stay contextually escaped; text, attribute, script/style and quoted-literal contexts are covered by tests. Fixed the mixed =/!= attribute-flag bug (per-attribute flags, duplicate-attribute OR, merged safeHTML print expression) and fixed space-separated bare boolean attributes after quoted values. Attribute-value interpolation is now a source-located TASK-19 diagnostic; backtick values stay literal.

Reworked PLAN §4.4 into a yes/restricted/deferred/rejected matrix with explicit m-6 task links, corrected the conditional-boolean and shorthand claims, and added jade_matrix_test.go: it parses the PLAN matrix, executes evidence for every supported/restricted row, and requires a source-located diagnostic fixture plus an existing m-6 task file for every deferred/rejected row. README, docs/hex-integration.md, docs/dialect-b.md and docs/decision-map.md document safeHTML, the restricted contexts and the matrix test. No deferred feature was implemented; no JavaScript execution or Go codegen was added.

Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./.... Review round 1 found two blocking attribute-emission issues, both fixed; round 2 returned 4/4 AC PASS with zero blocking findings, and its non-blocking test/doc items were addressed before commit.

Risks/follow-ups: the TASK-19 diagnostic makes #{}/!{} inside quoted attribute values an error (a backtick value remains the literal escape hatch), which narrows decision-15 opacity for that narrow case; script-context !{} no longer preserves template.JS (typed script data must use #{}, as pinned in tests); the legacy public Config(GolangMode: true) path still diagnoses merged unescaped attributes; decision-13 runtime template error mapping remains the TASK-7 gap.
<!-- SECTION:FINAL_SUMMARY:END -->
