---
id: TASK-10
title: Add compatibility matrix, provenance notes, and release workflow
status: Done
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-15T22:02:00Z'
labels:
  - docs
  - release
milestone: m-5
dependencies:
  - TASK-1
type: task
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The standalone compiler library needs a tested public compatibility statement and a repeatable release path: supported/rejected Pug subset, license/provenance, version tags, and release notes. README scope is established in TASK-1; this task completes the post-compiler documentation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A compatibility matrix matches the supported/rejected Pug 3 rows covered by tests.
- [x] #2 LICENSE and provenance/NOTICE are preserved and documented.
- [x] #3 A release workflow produces a tagged semantic-version module release with notes that consumers can install from the Go module proxy.
- [x] #4 The compatibility matrix is linked from README and PLAN.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move the tested v1 support matrix from PLAN.md §4.4 to a public docs/compatibility.md, keeping all supported/restricted/deferred/rejected rows verbatim; update jade_matrix_test.go to parse the canonical doc and assert README/PLAN link it.
2. Update PLAN.md §4.4 and README.md to link docs/compatibility.md; keep the matrix parser and link check green.
3. Add NOTICE with upstream Joker/jade fork provenance, preserved BSD-3-Clause LICENSE.md, and the inlined Joker/hpp formatter attribution (with its local LICENSE path); update README provenance/license section to link LICENSE.md and NOTICE.
4. Add standalone docs/releasing.md (semver tag + push -> Go module proxy, optional GitHub release) and .github/workflows/release.yml for tag-triggered validation/gates and idempotent GitHub release notes including proxy install command.
5. Verify gofmt, vet, build, race tests, actionlint, matrix/link tests, and doc/workflow scope; independent review; finalize ACs and one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented TASK-10 docs/release scope:
- Moved the v1 Pug 3 support matrix verbatim from PLAN.md §4.4 to docs/compatibility.md and updated jade_matrix_test.go to parse the new canonical doc; added TestCompatibilityMatrixLinks asserting README.md and PLAN.md link docs/compatibility.md. Updated PLAN §4.4, PLAN references, README "Supported subset and limitations"/"More design detail", docs/compiler-api.md cross-references, and stale test comments.
- Preserved LICENSE.md and example/v1.0/internal/pretty/LICENSE unchanged. Added NOTICE documenting the Joker/jade fork baseline (2a11849, BSD-3-Clause) and the inlined Joker/hpp v1.0.0 formatter attribution; README provenance/license section links LICENSE.md and NOTICE.
- Added docs/releasing.md with standalone semantic-version tag + push -> Go module proxy instructions, proxy verification commands, and optional GitHub Release steps. Added .github/workflows/release.yml triggered by v*.*.* tags to validate semver and module major path, run gofmt/vet/build/test -race, and idempotently create a GitHub Release with generated notes plus go get install command. Workflow does not create/push tags.
Evidence: gofmt -l . clean; go vet ./...; go build ./...; go test -race -count=1 ./... (all packages ok); actionlint .github/workflows/ci.yml .github/workflows/release.yml clean; TestSupportMatrixExecution (40 fixtures) + TestSupportMatrixCoverage + TestCompatibilityMatrixLinks pass; git diff vs 73e442b confirms LICENSE files unchanged; added/changed docs and workflow contain no mentions of other repos or integration tasks.
Review: fresh subagent verdict 4/4 ACs PASS, 0 blocking findings. Applied two non-blocking consistency notes (jade_fixture_test.go comment; rejected legend wording) and re-ran gates.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Moved the tested Pug 3 compatibility matrix into docs/compatibility.md (rows unchanged) and made jade_matrix_test.go parse it; README and PLAN now link it. Preserved LICENSE.md and the inlined formatter LICENSE, added NOTICE documenting upstream Joker/jade provenance and the Joker/hpp formatter attribution, and updated README provenance. Added docs/releasing.md and a tag-triggered .github/workflows/release.yml that validates semver/module major, runs the gates, and creates an idempotent GitHub Release with proxy install notes. Why: gives consumers a tested compatibility statement, accurate provenance, and a repeatable release path discoverable through the Go module proxy. Verification: gofmt -l . clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass; actionlint passes; matrix and link tests pass; reviewer 4/4 ACs PASS, 0 blocking findings. Risks/follow-ups: release workflow must be triggered by pushing a v*.*.* tag (no tag was created here); v2+ requires a /vN module path update; matrices beyond v1 and the pre-existing deferred Lua/unbuffered-code work remain tracked by the linked tasks.
<!-- SECTION:FINAL_SUMMARY:END -->
