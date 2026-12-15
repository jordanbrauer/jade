---
id: TASK-31
title: Inline and remove the Joker/hpp dependency
status: Done
assignee: []
created_date: '2026-12-15T19:46:00Z'
updated_date: '2026-12-15T21:05:00Z'
labels: []
milestone: m-9
dependencies: []
references:
  - go.mod
  - go.sum
  - example/v1.0
  - LICENSE.md
priority: medium
type: chore
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
`github.com/Joker/hpp` is only imported by the v1.0 example programs to pretty-print emitted template output, yet it is a direct module dependency and an external package for an HTML formatter the repository does not need. Inline or replace the needed behavior locally and remove the dependency from the module.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `github.com/Joker/hpp` is absent from `go.mod` and `go.sum`, no source imports it, and `go mod tidy` leaves only dependencies actually used by the module and its tests.
- [x] #2 The `example/v1.0` programs still build and produce their expected pretty-printed example output using local code rather than the removed module.
- [x] #3 Any inlined formatter code is minimal, documented, and preserves the upstream BSD-3-Clause license attribution.
- [x] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a local, attributed pretty-printer under example/v1.0/internal/pretty adapted from github.com/Joker/hpp v1.0.0, exposing only the PrPrint behavior the examples use.
2. Switch example/v1.0 programs to the local formatter and preserve their pretty-printed output.
3. Add formatter/example output tests, run go mod tidy to drop github.com/Joker/hpp from go.mod/go.sum, and record attribution.
4. Verify gofmt, go vet, go build, and go test -race -count=1 ./..., then compare example outputs against the pre-change baseline.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented local pretty-printer under example/v1.0/internal/pretty (adapted from hpp v1.0.0, BSD-3-Clause LICENSE + header attribution); updated all example/v1.0 programs to use it; added exact-output tests for all four example fixtures; ran go mod tidy removing github.com/Joker/hpp from go.mod/go.sum; gates green and example outputs identical to pre-change baselines.

Review: fresh general-purpose reviewer passed all 4 ACs with 0 blocking findings. Reviewer independently confirmed hpp absent from go.mod/go.sum, go mod tidy no-op, all example fixtures match upstream hpp output in a temp module, gates green, and [LICENSE](example/v1.0/internal/pretty/LICENSE) byte-identical to upstream BSD-3-Clause.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Replaced `github.com/Joker/hpp` with a local formatter at `example/v1.0/internal/pretty` adapted from hpp v1.0.0, preserving the upstream BSD-3-Clause LICENSE and adding a provenance header. Updated all four `example/v1.0` programs to use `pretty.PrPrint`; added exact-output tests covering the root, actions, include, and extends fixtures. Removed hpp from `go.mod`/`go.sum` via `go mod tidy` (only goldmark and x/net remain, both used by compiler/tests). Verified with gofmt clean, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, identical pre/post example output, and independent review: 4/4 ACs pass, 0 blocking findings.
<!-- SECTION:FINAL_SUMMARY:END -->
