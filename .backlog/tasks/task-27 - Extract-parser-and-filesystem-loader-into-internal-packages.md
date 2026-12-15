---
id: TASK-27
title: Extract parser and filesystem loader into internal packages
status: Done
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:33:00Z'
labels: []
milestone: m-8
dependencies:
  - TASK-26
references:
  - jade_parse.go
  - parse.go
  - compiler.go
  - template.go
  - jade_include_test.go
  - jade_compiler_test.go
  - testdata/includes
  - testdata/v1/includes
priority: high
type: task
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`parse.go` and `jade_parse.go` mix Pug grammar with `fs.FS` include/extends loading, cycle tracking, raw includes, and compiler configuration. Make parsing a pure token-to-AST stage and move filesystem and layout resolution into an internal loader so grammar is testable without I/O and templates remain caller-owned.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The parser lives in `internal/parser` and converts the token stream to an AST without reading files or owning `fs.FS`; include/extends are represented in the AST or resolved through a narrow loader boundary.
- [x] #2 `internal/loader` owns path resolution and normalization, `.pug`/`.jade` extension preference, raw `.js`/`.css`/`.tpl`/`.md` includes, extends/block composition, include/extends cycle detection, and OS/`fs.FS` access for package-level compilation.
- [x] #3 Include and extends diagnostics preserve template names, line/column positions, causes such as `fs.ErrNotExist`, and cycle chains; failed compiles return no template source.
- [x] #4 Existing compiler, include, extends, mixin, and inheritance tests and fixtures pass, and emitted `html/template` source is unchanged.
- [x] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #6 The old root parser/include-resolution implementation is deleted after extraction; no duplicate parser or loader path remains.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Extract the pure token-to-AST grammar from parse.go/jade_parse.go into internal/parser over internal/lexer/syntax/ast, with a narrow resolver boundary for include/extends and no fs/path I/O ownership; move parse-time helpers (filter body dedent, escaped attribute interpolation validation, mixin definition/arity validation, block-presence predicate) with it (AC1, AC6).
2. Add internal/loader owning path resolution/normalization, .pug/.jade extension preference, raw .js/.css/.tpl/.md includes, extends/include composition and cycle detection, shared block/mixin tables, and OS/fs.FS reads; drive internal/parser recursively and return source-located diagnostics (AC2, AC3).
3. Adapt root compiler/template/lowering/binder/XML plumbing to the internal parser/loader, convert internal diagnostics to public *jade.Error at the boundary, delete root parse.go and jade_parse.go plus duplicate include-resolution code, and adapt the root parse-reuse test (AC3, AC4, AC6).
4. Add focused internal parser/loader tests and run gofmt, vet, build, go test -race; compare emitted source and diagnostics byte-for-byte against the d159274 baseline across all testdata .pug/.jade fixtures and existing include/extends/mixin/fixture tests (AC4, AC5).
5. Spawn an independent reviewer, fix findings, check all ACs with evidence, and make exactly one TASK-27 commit (AC1-AC6).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented internal/parser (pure token-to-AST grammar over internal/lexer/syntax/ast, narrow Resolver boundary, parser-owned mixin/filter/interpolation parse helpers, internal Error with source location/cause) and internal/loader (path normalization, .pug/.jade preference, raw .js/.css/.tpl/.md includes, extends/include composition over shared parse tables, cycle detection, OS/fs.FS reads, diagnostics). Deleted root jade_parse.go and parse.go; adapted compiler/template/lowering/filter/interpolation/XML plumbing, converted internal diagnostics to *jade.Error at the boundary, and adapted the root parse-reuse test. Added internal parser/loader tests. Evidence: gofmt -l . clean; go vet ./..., go build ./..., go test -race -count=1 ./... pass; 122 testdata .pug/.jade fixtures Parse+XML Compiler source/errors byte-identical to d159274 baseline (sha256 6e6d0993a5987dd3083dc0e7c85ac13f7d5c0a293e792c82f000a236555bacde); reviewer verdict 6/6 ACs PASS, 0 blocking findings.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Extracted the Pug grammar into internal/parser and filesystem/path/include/extends loading into internal/loader, deleting the old root parser and include-resolution implementation (jade_parse.go, parse.go) and adapting root compile, filter, interpolation, lowering, XML, and diagnostic boundary plumbing with no public API or emitted html/template changes. Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass; all 122 testdata fixtures produce byte-identical Parse and XML Compiler outputs/errors versus the d159274 baseline; new internal parser/loader tests cover the pure resolver boundary, extension preference, raw includes, extends composition, cycle/missing diagnostics, and OS fallback. Independent review passed all 6 ACs with no blocking findings.
<!-- SECTION:FINAL_SUMMARY:END -->
