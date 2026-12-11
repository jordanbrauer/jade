---
id: TASK-5
title: Add an FS-aware compiler for includes and extends
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T20:15:00Z'
labels:
  - compiler
  - fs
milestone: m-2
dependencies:
  - TASK-1
references:
  - decision-11
  - decision-3
  - decision-12
  - decision-17
type: task
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The current Preprocess(name, source) adapter cannot resolve sibling includes or extends from an embed.FS/theme overlay. Add a compiler constructor that accepts fs.FS, resolves paths relative to the including template, inlines or composes blocks at compile time, and keeps the package-level Preprocess API working.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 jade.New(fsys, opts...) exposes a compiler that accepts a template name and source and resolves includes/extends through the FS.
- [ ] #2 Relative include paths, .pug (canonical) and .jade (alias) parsing, raw CSS/JS/text includes, missing includes, and include cycles are covered by tests.
- [ ] #3 extends/block/append/prepend compose into valid html/template source and execute.
- [ ] #4 The package-level Preprocess(name, source) remains compatible for callers without includes.
- [ ] #5 The compiler does not require a page/include marker; every .pug file is an ordinary template and the caller chooses what to render.
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Canonical extension is .pug; .jade is a compatibility alias (decision-12). decision-11 removes any page/include marker requirement.

Groom 2026-12-11: decision-17 accepted; task unblocked.
<!-- SECTION:NOTES:END -->
