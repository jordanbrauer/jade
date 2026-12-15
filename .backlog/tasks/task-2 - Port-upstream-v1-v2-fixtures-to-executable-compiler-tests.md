---
id: TASK-2
title: Port upstream v1/v2 fixtures to executable compiler tests
status: Done
assignee: []
created_date: '2026-12-08T22:41:00Z'
updated_date: '2026-12-11T00:09:00Z'
labels:
  - tests
  - compiler
milestone: m-1
dependencies:
  - TASK-1
references:
  - decision-12
type: task
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The upstream testdata/v1 and testdata/v2 suites contain useful Pug coverage, but many expected .tpl files encode the broken each/ref output and the tests compare text only. Build the harness that proves emitted source parses and executes, then port the fixtures onto it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every ported fixture is compiled, parsed with html/template, and executed with fixture data; output is asserted, not just emitted text.
- [x] #2 Upstream fixtures that encode broken output are corrected or explicitly marked unsupported with a diagnostic.
- [x] #3 Tests cover nested loops, loops inside conditionals, mixins with arguments, and include/extends cases.
- [x] #4 A single documented command runs the fixture suite.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add an executable upstream fixture harness (compile with jade.Parse, parse with html/template, execute with fixture data, compare expected rendered .html) over testdata/v1 and testdata/v2, with partial fixtures exercised through include wrappers and their include/extends entry points, .jade alias fixtures alongside canonical .pug, and data variants for conditional branches.
2. Port the v1/v2 sources to dialect A (.Field/$var, Go template funcs) and regenerate executable .html goldens; replace the legacy text-only .tpl harness so no golden asserts broken output.
3. Correct JS-era fixtures that have A equivalents (conditionals, iteration, interpolation, attributes, code, mixins with args, includes/extends); add explicit diagnostics for constructs the subset rejects (while, case, mixin blocks, &attributes, filters, unbuffered code, rest mixin params, doctype xml, escaped interpolation) and unsupported fixture tests that assert message, exact line and empty output.
4. Fix the mixin-copy bug that drops nested mixin arguments (needed by the v1 mixins fixture), then cover nested loops, loops inside conditionals, mixin arguments, and include/extends in the executable suite.
5. Document one fixture command, verify gofmt/vet/build/test -race, get independent review, and fix review findings before the single ticket commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Canonical extension is .pug (decision-12); upstream .jade fixtures remain compatibility coverage.

Implemented the executable upstream fixture suite in jade_fixture_test.go (package jade_test): the upstreamFixtures manifest covers every testdata/v1 and testdata/v2 .pug/.jade file with fixture data; each entry compiles with jade.Parse, rejects commented range declarations and compiler error fallbacks, parses with html/template, executes with fixture data and compares exact rendered HTML to the neighbouring .html golden. Partial fixtures (v1/pet.pug, v2/inheritance/pet.pug) are executed through real include wrappers and their entry templates. conditionals.pug has .else-if and .else data variants. TestFixturesCoverage walks v1, v2 and unsupported and fails on unmanifested files; TestUnsupportedFixtures asserts diagnostic message, exact line and empty output.

Ported v1/v2 sources to canonical .pug and dialect A (.Field/$var and Go template funcs). Kept .jade alias fixtures (v1/each.jade, v2/tags.jade). Replaced the legacy text-only .tpl goldens and the old examination/TestJadeParse harness with rendered .html goldens, and removed the retired v2 codegen .go goldens. Upstream JS-era constructs outside A (unbuffered JS code, while, case, mixin blocks, &attributes, filters, rest mixin params, doctype xml, escaped interpolation) are now rejected with diagnostics and covered by testdata/unsupported; corrected fixtures use data fields, printf/eq/gt, trusted template.HTML/template.JS where needed, and include/extends. Fixed mixinNode.CopyMixin to copy attributes and block so a nested mixin call keeps its arguments (v1/mixins +pets(user.Pets)); added tree.errorfAt so the new diagnostics report the offending token line.

Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./...; go test -run Fixtures ./... runs TestEachFixtures, TestUpstreamFixtures, TestFixturesCoverage and TestUnsupportedFixtures. AC3 evidence: nested loops in testdata/v2/code.pug and testdata/each/nested.pug; loops inside conditionals in testdata/each/conditional*.pug and v1/code.pug; mixin arguments in v1/mixins.pug, v2/mixins.pug and testdata/each/mixin-reuse.pug; include/extends in v1/includes.pug, v1/extend.pug, v2/includes/* and v2/inheritance/page-*.pug.

Independent review round 1 (fresh general-purpose subagent): 3/4 ACs PASS, 2 blocking findings. (1) testdata/v1/rss.html enshrined an escaped XML declaration and a void channel link: fixed with a trusted .XMLDecl value and raw <link> text, and doctype xml now has an explicit diagnostic plus unsupported fixture. (2) testdata/v2/interpolation.html asserted a retained backslash for \#{...}: removed that line and added an escaped-interpolation diagnostic plus unsupported fixture, keeping the nested-string literal form. Non-blocking review items also addressed: exact diagnostic lines, conditionals else-if/else variants, unsupported-manifest coverage walk, exact partial output, and removal of dead filterGo/parseCase. Round-2 re-review was not possible because the Agent tool did not return a resumable agent id; the fixes were self-verified with the full gates and targeted fixture/golden checks.

Risks/follow-ups: PLAN.md support matrix still lists case, mixin blocks and unbuffered code as supported; they now fail with explicit diagnostics pending TASK-4, while TASK-7 owns the remaining diagnostics framework and file:line mapping. Attribute-value interpolation (#{...} inside a quoted attribute), rest mixin args, filters, doctype xml and escaped interpolation are rejected rather than silently dropped. Upstream .tpl text goldens were replaced by executable .html goldens; exact emission remains pinned by TestEachEmission. The v2 iteration map fixture uses a single entry so the golden is deterministic.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: added jade_fixture_test.go, an executable manifest that compiles every testdata/v1 and testdata/v2 fixture, parses the emitted source with html/template, executes it with fixture data and compares exact rendered HTML to .html goldens; partials run through real include wrappers, conditionals has else-if/else data variants, coverage walks v1/v2/unsupported, and unsupported fixtures assert message + exact line + no emitted source. Ported the upstream fixtures to canonical .pug and dialect A, kept .jade alias coverage, replaced the stale text-only .tpl harness/goldens and removed retired v2 codegen .go goldens, and documented `go test -run Fixtures ./...`. Fixed mixinNode.CopyMixin so nested mixin calls keep their arguments, and added explicit diagnostics for constructs the subset rejects (while, case, mixin blocks, &attributes, filters, unbuffered code, rest args, doctype xml, escaped interpolation).
Why: upstream .tpl goldens encoded invalid html/template (including the each bug) and only compared text; the fork needs executable proof before hex adoption.
Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./...; go test -run Fixtures ./... (each, upstream, coverage and unsupported suites); AC3 covered by nested-loop, conditional-loop, mixin-arg and include/extends fixtures. Independent review round 1: 3/4 ACs pass, 2 blocking findings (rss broken XML golden, escaped-interpolation golden) fixed and re-verified; non-blocking findings addressed. Round-2 re-review unavailable because the Agent tool returned no resumable id.
Risks/follow-ups: case, mixin blocks, unbuffered code, filters, rest mixin args, doctype xml and escaped interpolation now fail with diagnostics until TASK-4 implements them; TASK-7 owns the full source-located diagnostics/error-mapping work. Attribute-value interpolation remains unsupported and fixtures use data fields instead.
<!-- SECTION:FINAL_SUMMARY:END -->
