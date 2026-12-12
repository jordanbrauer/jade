---
id: TASK-9
title: Publish the standalone compiler API
status: Done
assignee:
  - '@jorb'
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-12T00:15:00Z'
labels:
  - docs
  - api
milestone: m-4
dependencies:
  - TASK-1
references:
  - decision-11
  - decision-13
  - decision-15
  - decision-3
type: task
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The compiler needs a stable, documented public surface for any Go consumer: Parse/Preprocess compatibility, the FS-aware compiler, dialect selection, RuntimeFuncMap/safeHTML, source-located errors, include policy, and the rule that the compiler does not depend on a consumer framework. Consumer-specific adoption stays in the consumer repository.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/compiler-api.md documents Parse, Preprocess, ParseDialect, SafeHTML, RuntimeFuncMap, New(fsys), WithDir, WithDialect, Compile, error behavior, and include policy.
- [x] #2 The documented API is covered by integration tests against stdlib html/template.
- [x] #3 The API doc describes the compiler-only boundary without naming a specific consumer or duplicating its tasks.
- [x] #4 README and PLAN link the API doc; consumer adoption remains in the consumer repository.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Audit docs/compiler-api.md against the documented public surface (Parse, Preprocess, ParseDialect, SafeHTML, RuntimeFuncMap, New, WithDir, WithDialect, Compile, error behavior, include policy); add a verification section naming the API integration test.
2. Add jade_api_test.go exercising every documented entry point through package jade_test and stdlib html/template: Parse/Preprocess execute, ParseDialect A/B + unknown dialect, direct SafeHTML/RuntimeFuncMap, New/WithDir/WithDialect/Compile over an fs.FS including include policy and source-located errors.
3. Rewrite README consumer language generically (no consumer-specific names/paths), keep the API-doc link and the statement that adoption lives in the consumer repository; confirm PLAN links the API doc.
4. Genericize consumer-specific naming in public Go doc comments (compiler.go, template.go).
5. Verify: gofmt -l, go vet ./..., go build ./..., go test -race -count=1 ./...; independent reviewer; update ACs, notes, final summary; one commit including the TASK-9 backlog file.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Groom 2026-12-11: decision-15 accepted; task unblocked.

Groom 2026-12-11: hex-specific integration contract removed. docs/hex-integration.md was renamed to docs/compiler-api.md; TASK-9 now covers the standalone compiler API only. Hex adoption remains tracked in the hex backlog.

Implemented docs/compiler-api.md completion (Dialect constants, nil-FS fallback, no-source-on-error clarified) and a Test coverage section naming jade_api_test.go.
Added jade_api_test.go: public-API contract tests for Parse/Preprocess (incl. OS include), ParseDialect A/B + unknown dialect, SafeHTML/RuntimeFuncMap, New/WithDir/WithDialect/Compile (incl. raw includes and B include tree), and source-located *jade.Error behavior with fs.ErrNotExist and extension policy. Every emitted template is parsed and executed with stdlib html/template.
Removed consumer-specific naming from README and public Go doc comments; README and PLAN link docs/compiler-api.md and state consumer adoption lives in the consumer repository.
Gates: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... green.

Final verification:
- AC1 evidence: docs/compiler-api.md documents Parse, Preprocess, ParseDialect, SafeHTML, RuntimeFuncMap; Option/New(fsys)/WithDir/WithDialect/Compile/Compiler.Preprocess; *jade.Error fields and no-source-on-failure; nil-FS fallback; include resolution/.pug-then-.jade/raw extensions/filters/cycles; DialectA/DialectB and unknown-dialect rejection.
- AC2 evidence: jade_api_test.go (package jade_test) adds 6 black-box contract tests: TestPublicAPIParseAndPreprocess, TestPublicAPIParseDialect, TestPublicAPISafeHTML, TestPublicAPICompiler, TestPublicAPIErrors, TestPublicAPIRuntimeFuncMap. Each positive path parses emitted source with stdlib html/template and executes it; error paths assert no source, *jade.Error fields and fs.ErrNotExist. Existing fixture/matrix/B tests remain the broader executable coverage.
- AC3 evidence: grep -in hex docs/compiler-api.md README.md returns nothing; the API doc uses generic consumer language and no consumer task IDs/ownership table.
- AC4 evidence: README links docs/compiler-api.md at lines 59 and 304 and states consumer adoption lives in the consumer repository; PLAN links the doc in 1.1 and the references list and keeps adoption external.
- Gates: gofmt -l . (empty), go vet ./..., go build ./..., go test -race -count=1 ./... all pass; backlog doctor clean; git diff --check clean.
- Independent review: 4/4 ACs PASS, 0 blocking findings; non-blocking doc/test precision suggestions applied (nil-FS and Compiler.Preprocess coverage, !{} symmetry, Option and unknown-dialect wording).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Published the standalone compiler API contract. docs/compiler-api.md now covers the full public surface (Parse, Preprocess, ParseDialect, SafeHTML, RuntimeFuncMap, Option/New/WithDir/WithDialect/Compile/Compiler.Preprocess), nil-FS fallback, Dialect values, source-located error behavior, include policy, and a test-coverage map. Added jade_api_test.go: six black-box contract tests through package jade_test that compile source or fixtures, parse emitted output with stdlib html/template, execute it, and assert error diagnostics. Removed consumer-specific naming from README and public Go doc comments; README and PLAN link the API doc and consumer adoption remains external. Why: TASK-9 closes m-4 by making the compiler consumable without a framework. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass; independent reviewer reported 4/4 ACs PASS and 0 blocking findings. Risk/follow-up: generated-template line mapping remains future work (decision-13), as documented; consumer adoption is out of scope.
<!-- SECTION:FINAL_SUMMARY:END -->
