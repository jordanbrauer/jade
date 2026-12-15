---
id: TASK-32
title: Replace hand-maintained HTML goldens with cupaloy snapshot tests
status: Done
assignee: []
created_date: '2026-12-15T19:46:00Z'
updated_date: '2026-12-15T21:10:00Z'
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
- [x] #1 Cupaloy is a test dependency and the fixture, compiler, API, each, expression, and frontend suites compare rendered outputs through cupaloy snapshots stored in standard snapshot files/directories.
- [x] #2 Existing hand-maintained `.html` golden files under `testdata/` that encode expected rendered output are removed; no test reads a testdata `.html` golden as expected output; every previously golden-covered fixture and variant remains covered.
- [x] #3 The custom `-update` flag and manual `os.WriteFile` golden regeneration code are deleted; regeneration uses cupaloy update mode (for example, `UPDATE_SNAPSHOTS=true go test ./...`, documented exactly), and normal runs fail on missing or stale snapshots without writing files.
- [x] #4 Snapshot naming and ordering are deterministic and collision-free across subtests and packages; exact emitted-source assertions, `html/template` parse/execute checks, semantic attribute checks, and diagnostics tests remain intact.
- [x] #5 README/development docs and test comments document snapshot locations and the regeneration command; `gofmt -l .`, `go vet ./...`, `go build ./...`, and `go test -race -count=1 ./...` pass; CI does not enable update mode.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add cupaloy v2 test dependency and a shared snapshot helper in package jade_test storing snapshots under .snapshots/ with deterministic per-test paths, missing-snapshot preflight in normal mode, and cupaloy UPDATE_SNAPSHOTS mode.
2. Migrate rendered-output comparisons in jade_fixture_test.go, jade_compiler_test.go, jade_api_test.go, jade_each_test.go, jade_expression_test.go, and jade_frontend_test.go from testdata .html goldens to cupaloy snapshots, keeping html/template parse/execute, exact emitted-source, semantic attribute, and diagnostics assertions.
3. Remove all hand-maintained rendered-output .html goldens under testdata/ (keep .pug/.jade and raw .js/.css/.tpl/.md fixtures); remove the -update flag and manual os.WriteFile regeneration.
4. Document snapshot location and regeneration command (UPDATE_SNAPSHOTS=true go test ./...) in README and test comments; verify CI does not enable update mode.
5. Generate snapshots, run normal and update-mode behavior checks (missing/stale no-write failure), run gofmt/vet/build/race tests, then independent review, AC checklist, notes/final summary, Done, and one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented: added cupaloy v2.8.0 test dependency and jade_snapshot_test.go storing rendered HTML snapshots under .snapshots/ with deterministic per-test/subtest paths; migrated fixture, compiler, API, each, expression and frontend rendered-output checks to assertRenderedSnapshot; removed -update flag, manual os.WriteFile regeneration, readGolden, and all 55 testdata .html goldens (kept .pug/.jade and raw .js/.css/.tpl/.md fixtures). README and test comments document .snapshots/ and UPDATE_SNAPSHOTS=true go test ./...; CI unchanged with no update mode. Generated 86 snapshots and verified each previously golden-covered output matches its old golden. Behavior checks: normal run fails on missing snapshot without creating it, fails on stale snapshot without rewriting it, update mode creates/rewrites and exits 0, normal run passes afterward, and -count=2 leaves snapshots unchanged. Gates green: gofmt -l ., go vet ./..., go build ./..., go test -race -count=1 ./... .

Independent review (fresh general-purpose subagent): 5/5 ACs PASS, 0 blocking findings. Reviewer independently ran gofmt, go vet, go build, go test -race -count=1 ./..., verified 55/55 removed goldens match snapshots, verified missing/stale no-write and update-mode regeneration behavior, and verified -race -count=2 leaves snapshots unchanged.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Replaced all hand-maintained testdata rendered-output HTML goldens with cupaloy v2.8.0 snapshots under .snapshots/ (86 deterministic per-test/subtest files) and added jade_snapshot_test.go to enforce missing/stale no-write failure in normal mode and single-step update via UPDATE_SNAPSHOTS=true go test ./... . Migrated fixture, compiler, API, each, expression, and frontend rendered-output checks while keeping html/template parse/execute checks, exact emitted-source assertions, semantic attribute checks, and diagnostics intact. Removed the custom -update flag, manual golden writes, and all 55 .html goldens under testdata/ while preserving .pug/.jade and raw .js/.css/.tpl/.md fixtures. Updated README and test comments; CI remains without update mode. Verified gofmt clean, go vet, go build, go test -race -count=1 ./..., normal/update snapshot behavior checks, and 55/55 golden-to-snapshot byte comparisons. Risk: snapshot regeneration rewrites .snapshots/ and intentionally trusts reviewed rendered output; review diffs before committing snapshot churn.
<!-- SECTION:FINAL_SUMMARY:END -->
