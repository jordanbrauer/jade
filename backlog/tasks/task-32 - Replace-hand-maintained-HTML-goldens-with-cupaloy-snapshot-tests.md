---
id: TASK-32
title: Replace hand-maintained HTML goldens with cupaloy snapshot tests
status: To Do
assignee: []
created_date: '2026-12-15T19:46:00Z'
labels: []
milestone: m-9
dependencies: []
references:
  - jade_fixture_test.go
  - jade_compiler_test.go
  - jade_each_test.go
  - jade_expression_test.go
  - jade_frontend_test.go
  - jade_api_test.go
  - testdata
  - README.md
priority: medium
type: task
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The test suite hand-maintains rendered-output files as `.html` goldens under `testdata/`, updated through a custom `-update` flag and ad hoc `os.WriteFile` code in multiple tests. Adopt `github.com/bradleyjkemp/cupaloy` for output snapshots and make regeneration one documented programmatic step, without weakening executable `html/template` parsing/execution checks or exact emitted-source assertions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cupaloy is a test dependency and the fixture, compiler, API, each, expression, and frontend suites compare rendered outputs through cupaloy snapshots stored in standard snapshot files/directories.
- [ ] #2 Existing hand-maintained `.html` golden files under `testdata/` that encode expected rendered output are removed; no test reads a testdata `.html` golden as expected output; every previously golden-covered fixture and variant remains covered.
- [ ] #3 The custom `-update` flag and manual `os.WriteFile` golden regeneration code are deleted; regeneration uses cupaloy update mode (for example, `UPDATE_SNAPSHOTS=true go test ./...`, documented exactly), and normal runs fail on missing or stale snapshots without writing files.
- [ ] #4 Snapshot naming and ordering are deterministic and collision-free across subtests and packages; exact emitted-source assertions, `html/template` parse/execute checks, semantic attribute checks, and diagnostics tests remain intact.
- [ ] #5 README/development docs and test comments document snapshot locations and the regeneration command; `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass; CI does not enable update mode.
<!-- AC:END -->
