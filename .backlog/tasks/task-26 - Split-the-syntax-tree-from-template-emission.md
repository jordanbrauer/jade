---
id: TASK-26
title: Split the syntax tree from template emission
status: Done
assignee: []
created_date: '2026-12-15T18:58:00Z'
updated_date: '2026-12-15T19:26:00Z'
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
- [x] #1 Pure AST data lives in `internal/ast` and imports no emitter, runtime, `html/template`, `io.Writer`, or `fs`; nodes describe syntax, expressions, attributes, and positions only.
- [x] #2 HTML/XML template emission and format tokens live in `internal/emit`, taking explicit format and output-mode configuration rather than reading package globals.
- [x] #3 Mixin, block, and block-presence resolution currently performed while parsing/emitting moves to an explicit lowering or binding stage; the emitter does not rewrite syntax.
- [x] #4 Exact emitted `html/template` source is unchanged for existing API and fixture tests; XML mode and diagnostics still behave as before.
- [x] #5 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
- [x] #6 The old root AST/emitter implementation is deleted after the split; no `WriteIn`-style emission methods or compatibility shim remain on AST types.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move pure AST data/types, copy/attribute helpers, and node type stringer into internal/ast with no emitter/runtime/template/io/fs imports (AC1, AC6).
2. Move format tokens, output mode config, and HTML/XML emission into internal/emit taking explicit Config rather than globals; delete root AST/emitter implementation (AC2, AC6).
3. Add explicit root lowering stage for mixin/block/block-presence resolution, boolean attribute normalization, and XML validation before binding/emission (AC3).
4. Adapt parser, binder, XML helpers, compiler config plumbing, and public/tests to internal/ast and internal/emit while preserving public API and exact emitted source/diagnostics (AC4).
5. Run gofmt/vet/build/test -race, compare emitted source and errors against pre-change fixture baseline across testdata, run independent reviewer, check ACs, commit (AC4, AC5).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented internal/ast pure syntax nodes, internal/emit explicit format/output-mode emitter, and root lower.go explicit lowering for mixin call/block/block-presence/boolean-attr/XML validation. Adapted parser/binder/runtime config plumbing; deleted root node.go, jade_node.go, node_string.go. All gates pass; 122 fixture Parse+XML outputs byte-identical to 7ef8398.

Review round 1 found three blocking behavior regressions, all fixed: source-ordered mixin definition validation (including overwritten duplicates), post-bind boolean attribute normalization for duplicate attrs, and post-bind XML validation to preserve binding diagnostic precedence. Added jade_lower_test.go regression coverage; re-ran gates and 122-fixture baseline (identical).

Review round 2 found three additional blocking ordering/XML regressions; all fixed and self-verified against 7ef8398 repros: mixin rest/block-presence validation and call arity/default/rest checks restored to parse time, block bodies lowered in parse order after Root, named block resolution moved to post-bind finalize, and XML validation no longer inspects un-emitted mixin caller blocks. Added regression tests for all round 1/2 cases in jade_lower_test.go. Final gates: gofmt clean, go vet, go build, go test -race -count=1 all pass; 122 testdata Parse+XML outputs remain byte-identical to 7ef8398 baseline; internal/ast imports only internal/syntax, regexp, strconv, strings, unicode/utf8; old node.go/jade_node.go/node_string.go removed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Moved the pure syntax tree (types, attributes, mixin/block nodes, positions, copy helpers, NodeType stringer) into internal/ast with no emitter/runtime/template/io/fs imports; moved format tokens, output-mode config, and HTML/XML emission into internal/emit with explicit Config and deleted the old root AST/emitter files (node.go, jade_node.go, node_string.go). Added explicit root lowering/finalization for mixin call expansion, block and block-presence resolution, boolean attribute normalization, and XML validation, and adapted parser, binder, XML helpers, and config plumbing while keeping the public API unchanged. Verification: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... pass; Parse and XML Compiler source/errors are byte-identical to 7ef8398 across all 122 testdata .pug/.jade fixtures; regression tests cover duplicate boolean attrs, duplicate/invalid mixin definitions, diagnostic source ordering, and un-emitted XML mixin blocks. Review: independent reviewer rounds 1 and 2 found blocking behavior regressions, all fixed and verified against 7ef8398 differential repros before commit; no third review round per the two-round cap.
<!-- SECTION:FINAL_SUMMARY:END -->
