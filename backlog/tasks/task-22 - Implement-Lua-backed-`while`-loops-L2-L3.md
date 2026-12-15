---
id: TASK-22
title: Implement Lua-backed `while` loops (L2/L3)
status: To Do
assignee: []
created_date: '2026-12-15T03:45:00Z'
labels:
  - lua
  - deferred
  - l2
  - l3
milestone: m-7
dependencies: []
references:
  - decision-8
  - decision-19
  - TASK-20
  - TASK-13
type: feature
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TASK-20 evaluated `while` support and decision-19 keeps it unsupported in v1: the single Go-expression language has no mutable loop or statement model, and a bounded Go helper would add imperative state outside html/template range/if structure. Lua L2/L3 owns any future while-loop implementation, alongside TASK-13 Lua statement blocks, with an explicit bounded/termination guard and Lua capability/timeout policy. v1 keeps the source-located diagnostic.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A documented Lua while-loop design settles loop state, template data access, and interaction with TASK-13 Lua statements under the L2/L3 model.
- [ ] #2 while expressions execute server-side through the Lua L2/L3 path with a bounded/terminating guard; no JavaScript or Go-template helper is introduced.
- [ ] #3 Unbounded or unsafe while forms fail with file/line diagnostics and execution respects the Lua capability and timeout policy.
- [ ] #4 Executable fixtures cover bounded while loops and output through buffered forms plus diagnostics, with L2/L3 escaping and performance evidence recorded.
<!-- AC:END -->
