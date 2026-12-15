---
id: TASK-24
title: Extract lexer and syntax tokens into internal packages
status: Done
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:11:00Z'
labels: []
milestone: m-8
dependencies: []
references:
  - lex.go
  - jade_lex.go
  - config_string.go
  - jade_diagnostics_test.go
  - jade_escaped_interpolation_test.go
  - jade_attr_interpolation_test.go
  - jade_compiler_test.go
priority: medium
type: task
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`lex.go`, `jade_lex.go`, and the generated item stringer keep Pug lexical scanning in the root package alongside unrelated API and emitter code. Establish an internal syntax/lexer boundary so parser and AST can share token and position definitions without depending on public or emission code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Lexer, token kinds, source positions, and the generated stringer live under internal syntax/lexer package(s) with no dependency on public `jade`, emitter, runtime, or `fs`.
- [x] #2 The default tab size remains 4 for package-level/public compilation, with tab size supplied to the lexer explicitly rather than read from package globals inside internal code.
- [x] #3 Existing diagnostics, interpolation, attribute, include, and fixture tests pass, and emitted `html/template` source is unchanged.
- [x] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #5 The old root lexer/token files are deleted after extraction; no duplicate syntax code or compatibility shim remains.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Extract token kinds, token struct, source position type, and the generated token stringer into internal/syntax with no public/emitter/runtime/fs dependencies.
2. Move lex.go and jade_lex.go into internal/lexer as an explicit-tab-size scanner (New(name, input, tabSize)), keep root TabSize=4 and pass it from the root parser bridge.
3. Update root parser, AST, binder, and interpolation callers to reference internal/syntax and internal/lexer directly; delete root lex.go, jade_lex.go, and the old token stringer, retaining only the root nodeType stringer.
4. Verify import boundaries, unchanged public API and emitted html/template source against the pre-change fixture baseline, and run gofmt, go vet, go build, go test -race -count=1.
5. Run an independent reviewer subagent, check ACs with evidence, and make one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Extracted token kinds, Token/Pos types, and the generated token stringer into internal/syntax; moved the scanner into internal/lexer with explicit tabSize supplied by New(name, input, tabSize). Root TabSize default stays 4 and the parser passes it explicitly; root parser/AST/binder/interpolation callers now reference internal/syntax and internal/lexer directly. Deleted the root lexer/token files and split nodeType's stringer into node_string.go. Added internal syntax/lexer tests for the token stringer and explicit tab sizes plus a public default-tab-size test. Gates: gofmt clean, go vet, go build, go test -race -count=1 all pass; fixture HTML/XML/Parse baseline hashes across 122 fixtures are byte-identical to the pre-change baseline.

Independent reviewer round 1: 5/5 ACs PASS, 0 blocking findings. Reviewer ran all gates, verified import boundaries, and independently compared 244 fixture outputs (Parse/XML Compiler) against 99a3c6a with SHA-256 matches plus identical public API.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Moved lexical token kinds, Token/Pos source positions, Token.String, and the generated token stringer into stdlib-only internal/syntax, and moved the scanner into internal/lexer with explicit tab size passed by the root parser (public TabSize remains 4). Updated root parser, AST, binder, and interpolation callers to use the internal packages directly, deleted root lex.go, jade_lex.go, and the old token stringer, and kept only the root nodeType stringer. Added internal stringer/tab-size tests and a public default-tab-size test. Verification: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; 244 fixture outputs are byte-identical to HEAD. Reviewer verdict: 5/5 ACs pass, 0 blocking findings.
<!-- SECTION:FINAL_SUMMARY:END -->
