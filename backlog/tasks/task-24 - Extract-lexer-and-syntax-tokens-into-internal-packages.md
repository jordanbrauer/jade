---
id: TASK-24
title: Extract lexer and syntax tokens into internal packages
status: To Do
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:02:00Z'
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
- [ ] #1 Lexer, token kinds, source positions, and the generated stringer live under internal syntax/lexer package(s) with no dependency on public `jade`, emitter, runtime, or `fs`.
- [ ] #2 The default tab size remains 4 for package-level/public compilation, with tab size supplied to the lexer explicitly rather than read from package globals inside internal code.
- [ ] #3 Existing diagnostics, interpolation, attribute, include, and fixture tests pass, and emitted `html/template` source is unchanged.
- [ ] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #5 The old root lexer/token files are deleted after extraction; no duplicate syntax code or compatibility shim remains.
<!-- AC:END -->
