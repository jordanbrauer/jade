---
id: TASK-26
title: Split the syntax tree from template emission
status: To Do
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:02:00Z'
labels: []
milestone: m-8
dependencies:
  - TASK-24
references:
  - node.go
  - jade_node.go
  - config.go
  - jade_xml.go
  - jade_mixin_block_test.go
  - jade_fixture_test.go
  - jade_xml_test.go
priority: high
type: task
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`node.go` and `jade_node.go` combine AST data, parse-time block resolution, and `WriteIn` template emission, while `config.go` holds mutable emitter format globals. Separate a pure internal AST from the emitter so later parser and binder packages can depend on syntax without dragging in output mechanics.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Pure AST data lives in `internal/ast` and imports no emitter, runtime, `html/template`, `io.Writer`, or `fs`; nodes describe syntax, expressions, attributes, and positions only.
- [ ] #2 HTML/XML template emission and format tokens live in `internal/emit`, taking explicit format and output-mode configuration rather than reading package globals.
- [ ] #3 Mixin, block, and block-presence resolution currently performed while parsing/emitting moves to an explicit lowering or binding stage; the emitter does not rewrite syntax.
- [ ] #4 Exact emitted `html/template` source is unchanged for existing API and fixture tests; XML mode and diagnostics still behave as before.
- [ ] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [ ] #6 The old root AST/emitter implementation is deleted after the split; no `WriteIn`-style emission methods or compatibility shim remain on AST types.
<!-- AC:END -->
