---
id: TASK-5
title: Add an FS-aware compiler for includes and extends
status: Done
assignee:
  - '@jordanbrauer'
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T20:44:00Z'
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
- [x] #1 jade.New(fsys, opts...) exposes a compiler that accepts a template name and source and resolves includes/extends through the FS.
- [x] #2 Relative include paths, .pug (canonical) and .jade (alias) parsing, raw CSS/JS/text includes, missing includes, and include cycles are covered by tests.
- [x] #3 extends/block/append/prepend compose into valid html/template source and execute.
- [x] #4 The package-level Preprocess(name, source) remains compatible for callers without includes.
- [x] #5 The compiler does not require a page/include marker; every .pug file is an ordinary template and the caller chooses what to render.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Split the internal parse-tree constructor from the public API: rename exported New(name) *tree to newTree so jade.New(fsys, opts...) can be the FS-aware compiler; keep Parse/ParseFile/ParseWithFileSystem behaviour (AC1, AC4).
2. Add compiler.go: Compiler, Option, WithDir(root), New(fsys fs.FS, opts ...Option), (*Compiler).Compile and (*Compiler).Preprocess with the hex/view Preprocessor signature; give tree an fs.FS and a resolved template path so includes/extends resolve relative to the including template over the caller FS, not the OS (AC1, AC2, AC5).
3. Move include/extends IO from net/http.FileSystem to io/fs, adapting ParseWithFileSystem with http.FS; keep missing-include causes (fs.ErrNotExist), cycle chain diagnostics, .pug-before-.jade precedence, .js/.css/.tpl/.md raw inlining, and filter rejection on the compiler path (AC2).
4. Add jade_compiler_test.go: execute real testdata include/extends fixtures over fs.FS (os.DirFS + fstest.MapFS overlays), cover nested relative includes, .pug/.jade precedence, raw CSS/JS, missing include, include cycle, extends cycle, filters, WithDir, FS-authoritative resolution, extends/block/append/prepend execution against the existing .html goldens, a standalone layout/partial compile with no page marker, package-level Preprocess equality with Parse, and a Compiler.Preprocess func-value assignment matching view.Preprocessor (AC1-AC5).
5. Update README and docs/hex-integration.md to the landed compiler API, then run gofmt, vet, build, test -race, take an independent review, check every AC with evidence, and make one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Canonical extension is .pug; .jade is a compatibility alias (decision-12). decision-11 removes any page/include marker requirement.

Groom 2026-12-11: decision-17 accepted; task unblocked.

Implementation (self-verified, pre-review):
- compiler.go adds Compiler/Option/WithDir, New(fsys fs.FS, opts...), (*Compiler).Compile and (*Compiler).Preprocess (hex/view Preprocessor shape). The compiler only reads through the supplied fs.FS and is safe for concurrent use.
- The upstream exported New(name string) *tree constructor was internalised as newTree; Parse/ParseFile/ParseWithFileSystem/ParseFileFromFileSystem keep their behaviour. Package-level Preprocess(name, source) is new and equivalent to Parse, so the hex adapter can bind either it or the compiler method.
- tree now carries an fs.FS plus a resolved template path; includes/extends read over io/fs (http.FileSystem adapted through httpFileSystem), resolving relative to the including template, .pug before .jade, raw .js/.css/.tpl/.md, filters rejected.
- New fixtures testdata/includes/raw/page.pug (tpl+md raw includes) and testdata/compiler/inheritance/{layout,page,page-block}.pug + page.html golden (prepend and block prepend).
- jade_compiler_test.go covers: includes/extends execution over fs.FS against existing html goldens; overlay-authoritative resolution (MapFS) and no OS fallback; missing include/cycle/extends-cycle/filter/raw-extension diagnostics with name/line/col/cause; WithDir; no page marker (standalone layout/partial render); package Preprocess==Parse and preprocessor assignability; legacy http.FileSystem API; concurrent compiles.
- README and docs/hex-integration.md updated to the landed API.

Independent review round 1 (fresh general-purpose subagent): 5/5 ACs PASS, 0 blocking findings. Non-blocking nits addressed after review: (1) the FS-authoritative test was vacuous (the missing include path did not exist on disk either), so it now shadows a real testdata path with a MapFS entry and asserts a missing overlay include fails even though testdata/includes/widget.pug/widget.jade exist on disk — verified by mutating readFile to fall back to ReadFunc, which now fails TestCompilerFilesystemIsAuthoritative; (2) parseInclude now uses path.Ext on the slash-normalised path instead of filepath.Ext; (3) added a New(nil) OS-fallback assertion to TestPreprocessCompatibility and single-definition assertions to the new prepend fixture; (4) README compiler snippet marked illustrative with viewsFS explained; (5) docs raw-extension order aligned with decision-17. Deliberately left: the missing-include diagnostic still wraps only the last extension candidate (pre-existing, cosmetic because non-not-exist errors short-circuit), and the exported New(name)*tree removal has no CHANGELOG note because m-5 owns release docs. Round 2 review was not required (no FAILs or blocking findings) and no second reviewer was spawned; the fixes were re-verified with the full gate set plus the mutation check above.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: compiler.go adds jade.New(fsys fs.FS, opts ...Option) *Compiler with Compile and Preprocess (hex/view Preprocessor shape) plus Option/WithDir. The upstream exported New(name string) *tree constructor became unexported newTree so the compiler owns New; Parse/ParseFile/ParseWithFileSystem/ParseFileFromFileSystem keep their behaviour. parse.go/jade_parse.go/template.go now resolve includes and extends over io/fs (http.FileSystem adapted through httpFileSystem) relative to the including template, with .pug-before-.jade, raw .js/.css/.tpl/.md inlining, and filter rejection; package-level jade.Preprocess(name, source) was added as Parse's equivalent. README and docs/hex-integration.md describe the landed API.

Why: include/extends were only resolvable through an http.FileSystem or the OS, so an embed.FS/theme overlay could not feed sibling templates (decision-3, decision-11, decision-12, decision-17).

Verification: gofmt -l . clean; go vet ./...; go build ./...; go test -race -count=1 ./... all green.
- AC1: TestCompilerIncludesExecute, TestCompilerFilesystemIsAuthoritative and TestCompilerWithDir compile and execute real testdata fixtures over os.DirFS and fstest.MapFS; a MapFS entry shadowing testdata/includes/widget.pug changes the rendered include, and an overlay missing the include fails even though widget.pug/widget.jade exist on disk (mutation check: adding an OS fallback to readFile fails the test).
- AC2: relative nested includes (v2/includes), .pug-before-.jade precedence and .jade alias parsing (only-jade.jade, widget.jade, explicit inc/plain.jade), raw .css/.js (v2/includes/index-a.pug golden) and new .tpl/.md fixtures (testdata/includes/raw), and missing include / include cycle / extends cycle / unsupported extension / filter diagnostics asserting *jade.Error Name+Line+Col, message, and fs.ErrNotExist cause; golden HTML is compared after html/template execution.
- AC3: v2/inheritance page-a/page-b/page-c/sub-page goldens and the new testdata/compiler/inheritance prepend fixtures parse, execute, match goldens and emit exactly one <html>/<head>/<body>; `prepend` and `block prepend` render identically with the prepended script before the base body.
- AC4: TestPreprocessCompatibility asserts package Preprocess output equals Parse, parses/executes, resolves OS include paths through ReadFunc, and both function shapes assign to a local hex/view Preprocessor type; New(nil) matches package Preprocess. TestLegacyFileSystemAPI keeps ParseWithFileSystem/ParseFileFromFileSystem working.
- AC5: TestCompilerHasNoPageMarker compiles and renders layout.pug and inc/foot.pug standalone and the same layout via page-a.pug with no marker or compiler option.

Risks: the exported New(name string) *tree constructor is gone (now unexported newTree); the documented Parse entry points are preserved and covered, but a hypothetical external caller of the unexported *tree type breaks — flag for release docs (m-5). decision-13 runtime html/template error -> Pug line mapping remains unimplemented (no line map exists), unchanged here. No hex import, no codegen, no TASK-4/Pug-gap work.
<!-- SECTION:FINAL_SUMMARY:END -->
