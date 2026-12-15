---
id: TASK-16
title: Implement server-side filters
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T03:04:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred by decision-17 and TASK-4. v1 rejects all filters. Add a documented server-side filter registry; implement :markdown first, keep :go retired, and keep filters in Go rather than JavaScript.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 :markdown renders Markdown to HTML through a server-side filter
- [x] #2 The filter registry is documented and extensible; unknown filters fail with file/line diagnostics
- [x] #3 :go remains unsupported and no Go code generation is introduced
- [x] #4 Executable fixtures cover markdown and filter errors
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a per-Compiler/server-side filter registry with public Filter/FilterInput types and WithFilter option, wiring the built-in :markdown filter (goldmark, compile-time Go, trusted HTML) with no mutable global state.
2. Extend lexer/parser/AST/binding/emission for filter blocks: capture args/body, dedent content, invoke the registered filter at compile time, emit trusted HTML via safeHTML, diagnose unknown filters with file/line/col, and keep :go retired with no codegen.
3. Add executable fixtures/tests: convert testdata/unsupported/filter-markdown.pug to a matrix markdown fixture, add unknown-filter diagnostic fixture, add registry/isolation/error/no-JavaScript tests, and update matrix/unsupported manifests and diagnostics tests.
4. Update PLAN §4.4 matrix, docs/compiler-api.md, README and related docs for the filter registry and :markdown behavior while removing stale filter-rejection claims.
5. Verify gofmt, go vet ./..., go build ./..., go test -race -count=1 ./..., run independent review, finalize TASK-16 and commit once.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented the server-side filter registry and built-in :markdown filter. Added Filter/FilterInput, per-Compiler WithFilter/WithFilters options (copied into the compiler, no mutable globals, shared through includes/extends), a filterNode emitted through safeHTML, filter-body dedenting, source-located unknown-filter/filter-error/panic diagnostics, and preserved the retired :go diagnostic even if registered.
Dependency justification: added github.com/yuin/goldmark v1.8.7, a pure-Go CommonMark parser/renderer with no transitive dependencies, run in its default safe mode (raw HTML omitted) at compile time. Chosen over a hand-written parser for spec coverage and over cgo/heavy renderers for a small dependency footprint; no hex import.
Fixtures/tests: converted testdata/unsupported/filter-markdown.pug to testdata/matrix/filter-markdown.pug, added testdata/unsupported/filter-unknown.pug and jade_filter_test.go (default markdown via Parse/Preprocess/Compiler, registry isolation/args/subfilters/includes, filter error/panic location, retired :go, no-JS/no-template-reevaluation), and updated matrix/unsupported manifests plus PLAN §4.4/§4.5, docs/compiler-api.md, README and docs/decision-map.md.
Self-verify: gofmt -l . clean; go vet ./... clean; go build ./... clean; go test -race -count=1 ./... passes.
Independent review: ACs 4/4 PASS, 0 blocking findings. Non-blocking notes addressed: docs/decision-map now lists TASK-16 as shipping filters and narrows decision-17 in prose, deferred range corrected to TASK-17..TASK-20; TestCompilerDiagnostics comment now says unsupported filters; TestNodeTypeString covers nodeFilter/NodeFilter. One residual note left unchanged intentionally: the accepted decision-17 record body predates TASK-16 and still describes v1 filter rejection; Backlog CLI supports status edits only and AGENTS.md forbids direct decision-file edits, so the narrowing is documented in PLAN/README/compiler-api/decision-map and this task record.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Implemented the documented, per-Compiler server-side filter registry and built-in :markdown filter. Filter/FilterInput plus WithFilter/WithFilters let callers register Go filters at compile time (including args/subfilters, includes/extends propagation, isolated registries, and copied maps, with no mutable global state). :markdown renders CommonMark to trusted HTML with pure-Go github.com/yuin/goldmark v1.8.7 in safe mode; output is emitted through safeHTML/template.HTML as markup without re-parsing as template source or executing JavaScript. Unknown filters, filter errors/panics, and :markdown arguments are source-located *jade.Error diagnostics with no emitted source; :go stays retired with Go codegen even if registered.
Evidence: testdata/matrix/filter-markdown.pug (matrix row restricted, executed via html/template with raw-script omission and literal template actions), testdata/unsupported/filter-unknown.pug (file/line diagnostic), testdata/unsupported/go-filter.pug rejected, and jade_filter_test.go covering default markdown on Parse/Preprocess/Compiler, registry extension/isolation/args/subfilters/includes, error/panic locations, retired :go, and no-JS/no-reevaluation. Updated PLAN §4.4/§4.5, docs/compiler-api.md, README, docs/decision-map.md and the matrix/unsupported manifests.
Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; independent review 4/4 ACs PASS, 0 blocking findings. Dependency: goldmark v1.8.7, pure Go, no transitive deps, no hex import.
Risks/follow-ups: decision-17 record body still states v1 rejects filters (narrowed in docs/decision-map; needs owner/Backlog support to amend); goldmark safe mode omits raw HTML in Markdown; custom filter functions run during Compile and may be called concurrently if a Compiler is shared.
<!-- SECTION:FINAL_SUMMARY:END -->
