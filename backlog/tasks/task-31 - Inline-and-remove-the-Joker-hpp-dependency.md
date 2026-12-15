---
id: TASK-31
title: Inline and remove the Joker/hpp dependency
status: To Do
assignee: []
created_date: '2026-12-15T19:46:00Z'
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
- [ ] #1 `github.com/Joker/hpp` is absent from `go.mod` and `go.sum`, no source imports it, and `go mod tidy` leaves only dependencies actually used by the module and its tests.
- [ ] #2 The `example/v1.0` programs still build and produce their expected pretty-printed example output using local code rather than the removed module.
- [ ] #3 Any inlined formatter code is minimal, documented, and preserves the upstream BSD-3-Clause license attribution.
- [ ] #4 `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass.
<!-- AC:END -->
