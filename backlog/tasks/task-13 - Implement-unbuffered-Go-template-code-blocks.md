---
id: TASK-13
title: Implement Lua-backed unbuffered code blocks (L2/L3)
status: To Do
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-12T17:20:00Z'
labels:
  - lua
  - deferred
  - l2
  - l3
milestone: m-7
dependencies: []
references:
  - decision-8
type: feature
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
L2/L3 work, not a v1 Pug gap. Unbuffered - code is arbitrary server-side logic; in this stack it belongs to Lua, not raw Go template actions. Design and implement Lua statement blocks that run in the template environment, with template data and explicitly registered capabilities, while buffered output continues through the normal Pug forms.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A documented decision settles the Lua statement/binding model for - blocks: locals, template data access, registered functions, and output through buffered forms.
- [ ] #2 - blocks execute Lua server-side in the template environment; no JavaScript or arbitrary Go code execution is introduced.
- [ ] #3 Unsupported or unsafe statements fail with file/line diagnostics; execution respects the Lua capability and timeout policy.
- [ ] #4 Executable fixtures cover assignment and control flow, with L2/L3 escaping and performance evidence recorded.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Moved 2026-12-12 from m-6 TASK-13 to m-7. Unbuffered code is Lua-backed L2/L3 work, not a Go-template escape hatch; v1 keeps - disallowed with a source-located diagnostic.
<!-- SECTION:NOTES:END -->
