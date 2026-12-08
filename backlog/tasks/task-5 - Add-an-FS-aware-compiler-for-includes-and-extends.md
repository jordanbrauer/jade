---
id: TASK-5
title: Add an FS-aware compiler for includes and extends
status: To Do
assignee: []
created_date: '2026-12-08T22:42:00Z'
labels:
  - compiler
  - fs
milestone: m-2
dependencies:
  - TASK-1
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
- [ ] #2 Relative include paths, .jade/.pug parsing, raw CSS/JS/text includes, missing includes, and include cycles are covered by tests.
- [ ] #3 extends/block/append/prepend compose into valid html/template source and execute.
- [ ] #4 The package-level Preprocess(name, source) remains compatible for callers without includes.
- [ ] #5 A documented convention distinguishes page templates from include/base files so hex/view does not load duplicate definitions.
<!-- AC:END -->
