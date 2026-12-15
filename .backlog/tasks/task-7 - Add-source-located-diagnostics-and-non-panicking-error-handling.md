---
id: TASK-7
title: Add source-located diagnostics and non-panicking error handling
status: Done
assignee:
  - '@jorb'
created_date: '2026-12-08T22:42:00Z'
updated_date: '2026-12-11T00:42:00Z'
labels:
  - compiler
  - diagnostics
milestone: m-1
dependencies:
  - TASK-1
references:
  - decision-13
type: task
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Unsupported constructs and malformed input must fail with file, line, and where practical column. The compiler should return errors rather than panic or emit error comments into output.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Malformed indentation, unsupported constructs, missing includes, and include cycles return errors with file:line.
- [x] #2 The compiler never panics on arbitrary input (fuzz coverage).
- [x] #3 No error text is emitted into the rendered template output.
- [x] #4 Diagnostics tests assert the file, line, and message.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a typed source-located diagnostic (name, line, column, message, cause) in errors.go; generalize TASK-2's tree.errorfAt to take the offending token, compute the column from the source text, and keep the template name; convert any panic (including runtime errors) into a diagnostic in tree.recover so Parse never panics.
2. Cover malformed input: reject inconsistent/mixed indentation in the lexer (dedent must return to an enclosing level), reject empty buffered code/interpolation and malformed each/if/include heads, and fix the lexAttr backtick loop that hangs on an unterminated attribute.
3. Cover FS failures: rewrite include/extends resolution to use errors.Is(fs.ErrNotExist) and report file:line at the include statement, detect include and extends cycles with the resolved path chain, and preserve sub-template diagnostics instead of wrapping them with the working directory.
4. Stop emitting error text: remove the "{{ Error ... }}" fallbacks and the log.Fatalln path; make emission failures source-located diagnostics through a single recovered emit boundary, and return no source when compilation fails.
5. Tests: extend testdata/unsupported with indentation, cycle, malformed each and empty-code fixtures; assert file:line:message in TestUnsupportedFixtures; add programmatic diagnostics tests; add FuzzParse (no panic, no output on error, no error text) and run it locally.
6. Verify: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./..., short local fuzz run; then update README diagnostics notes, ticket notes and final summary.
7. Confirm decision-13 scope: compile-time diagnostics only per the ACs; record the generated-template runtime mapping gap in the ticket notes rather than expanding scope.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Decision-13 also requires mapping html/template runtime errors back to Pug lines; current ACs cover compile-time diagnostics only. Grooming candidate.

Implementation slices: (1) typed *jade.Error{Name,Line,Col,Msg,Err} plus token-based errorfAt/lineCol, and recover() now converts every panic (runtime errors included) into a source-located diagnostic; (2) lexer indentation validation (dedent must return to an enclosing level, no mixed tabs/spaces), empty keyword heads, empty buffered code/interpolation and malformed each rejected at parse time; (3) fs-aware include resolution via errors.Is(fs.ErrNotExist), include/extends cycle detection over a resolved-path stack, sub-template diagnostics preserved instead of wrapped in cwd; (4) removed all {{ Error ... }} fallbacks and the log.Fatalln path, emission failures are diagnostics via a recovered emit boundary and failed compiles return no source; (5) 9 new unsupported fixtures (indent dedent/mixed, malformed each, empty code/interpolation, include cycle pair, extends cycle pair), TestParseDiagnostics with exact file:line:column:message, FuzzParse with two committed regression seeds.

AC evidence: (1) TestUnsupportedFixtures (22 fixtures) and TestParseDiagnostics (12 cases) assert file+line+column+message for malformed indentation, unsupported constructs, missing includes and include/extends cycles; TestIncludeExtensionPrecedence pins .pug-before-.jade resolution; TestMissingIncludeCause pins errors.Is(err, fs.ErrNotExist) for include/extends with and without an extension. (2) FuzzParse: 23 seeds + the two committed regression inputs; 45s/6.5M-exec and 30s/4.2M-exec local runs found no panic, hang or internal error; the lexer goroutine now recovers into an error token, tree.recover converts runtime panics into diagnostics, and a lexAttr eof spin plus a peek/backup width bug and an ifAttrArgString backwards slice were fixed on the way. (3) {{ Error ... }} fallbacks and log.Fatalln removed; emission failures are diagnostics via tree.emit, failed compiles return no source, and both the fixture harness and FuzzParse assert no compiler error text in output. (4) Diagnostics tests assert the typed *jade.Error Name, Line, Col and Msg (not just substrings) and the rendered file:line:column prefix. Gates: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./....
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: added a typed, source-located `*jade.Error{Name,Line,Col,Msg,Err}` and routed every parser, lexer, include and emission failure through it; `tree.recover` and the lexer goroutine now turn panics into diagnostics and failed compiles return no template source.

Why: TASK-7 closes m-1 by making unsupported constructs, malformed input and FS failures fail loudly with file:line instead of silently emitting wrong HTML, panicking, hanging, or writing `{{ Error ... }}` placeholders into the rendered template.

Verification: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./...; 22 unsupported fixtures and 12 programmatic diagnostics assert file+line+column+message; 49 executable v1/v2/each fixtures still compile, parse under html/template and render; FuzzParse with two committed regression seeds ran 6.5M+ executions locally with no panic, hang or internal error; TestIncludeExtensionPrecedence and TestMissingIncludeCause pin decision-12 resolution order and fs.ErrNotExist causes.

Risks/follow-ups: decision-13's generated html/template runtime-error -> Pug-line mapping is NOT implemented (no line map exists); the ACs cover compile-time diagnostics only, and the gap is recorded here and in docs/hex-integration.md for grooming. Left for later tickets: absolute include paths are still joined onto the parent directory (TASK-5 resolution work), legacy `Config(ReplaseTokens{GolangMode: true})` still emits fmt artifacts and `each` does not accept a tab separator (TASK-8/dialect B), and CRLF sources keep a stray carriage return in emitted text.
<!-- SECTION:FINAL_SUMMARY:END -->
