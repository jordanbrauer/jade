---
id: TASK-27
title: Extract parser and filesystem loader into internal packages
status: To Do
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:02:00Z'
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
- [ ] #1 The parser lives in `internal/parser` and converts the token stream to an AST without reading files or owning `fs.FS`; include/extends are represented in the AST or resolved through a narrow loader boundary.
- [ ] #2 `internal/loader` owns path resolution and normalization, `.pug`/`.jade` extension preference, raw `.js`/`.css`/`.tpl`/`.md` includes, extends/block composition, include/extends cycle detection, and OS/`fs.FS` access for package-level compilation.
- [ ] #3 Include and extends diagnostics preserve template names, line/column positions, causes such as `fs.ErrNotExist`, and cycle chains; failed compiles return no template source.
- [ ] #4 Existing compiler, include, extends, mixin, and inheritance tests and fixtures pass, and emitted `html/template` source is unchanged.
- [ ] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #6 The old root parser/include-resolution implementation is deleted after extraction; no duplicate parser or loader path remains.
<!-- AC:END -->
