---
id: TASK-1
title: Initialize the fork repository
status: Done
assignee: []
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-08T22:43:00Z'
labels:
  - hygiene
  - release
milestone: m-0
dependencies: []
type: chore
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The fork still identifies as upstream Joker/jade (module path, Go 1.14, upstream README, codegen command, no backlog). Establish the maintained fork: module path, toolchain, CI, honest README, provenance, Backlog.md, and a compiler-only source tree.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Module path is github.com/jordanbrauer/jade and the package builds with the pinned Go toolchain.
- [x] #2 CI runs gofmt, go vet, go build, and go test on pushes and pull requests.
- [x] #3 README states the fork scope, non-goals, status, and links the backlog and integration contract.
- [x] #4 cmd/jade and the Go-codegen fixtures are retired from the supported build; no x/tools dependency remains.
- [x] #5 PLAN.md and docs/hex-integration.md capture the compiler/view boundary and the hex adoption contract.
- [x] #6 Backlog.md contains milestones, decisions, and seeded compiler tasks with acceptance criteria.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Reconcile PLAN.md with hex doc-10: mark Phase 0 active, add the repo split/backlog boundary, link docs/hex-integration.md, and clarify page vs include/base templates.
2. Add docs/hex-integration.md with the compiler API and ownership boundary; keep hex tasks as references only.
3. Replace the upstream README with the honest fork scope, status, usage, compatibility, and development links.
4. Rename the module to github.com/jordanbrauer/jade, pin Go 1.26.11, update internal imports, and tidy after removing the codegen path.
5. Retire cmd/jade and the root codegen example; keep runtime examples and testdata.
6. Add a minimal CI workflow (gofmt, vet, build, test).
7. Verify build/test/vet/gofmt; record evidence; finalize TASK-1 and commit the initialization.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Reconciled PLAN.md with hex doc-10: compiler/view ownership split, backlog boundary, page-vs-include integration rule, and cross-links.
Added docs/hex-integration.md with the Preprocess/New/Compile/RuntimeFuncMap contract and hex-side responsibilities.
Module is github.com/jordanbrauer/jade with go 1.26.11; all internal imports updated. Retired cmd/jade, the root codegen example, testdata/imp, and the filters fixture; removed golang.org/x/tools. Kept runtime examples under example/v1.0.
Added .github/workflows/ci.yml (gofmt, vet, build, race test) and fixed Go 1.27 vet format-string findings in jade_node.go.
Seeded 6 milestones, 10 decisions, and 10 compiler tasks.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Initialized the maintained jade fork. Renamed the module, pinned Go 1.26.11, added CI, replaced the upstream README, preserved the license/provenance, initialized Backlog.md with milestones/decisions/tasks, and added the hex integration contract. Retired the codegen command and fixtures. Verified gofmt, vet, build, and race tests are green; CI workflow passes actionlint. No hex repository changes.
<!-- SECTION:FINAL_SUMMARY:END -->
