---
id: TASK-17
title: Support XML doctype and XML output
status: Done
assignee: []
created_date: '2026-12-11T23:36:00Z'
updated_date: '2026-12-15T03:18:00Z'
labels:
  - deferred
  - pug
milestone: m-6
dependencies: []
type: feature
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deferred from TASK-4. v1 rejects doctype xml because html/template escapes processing instructions. Add an explicit XML output path or document a safe alternative before implementing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doctype xml emits a valid XML declaration
- [x] #2 XML content is escaped correctly for text and attribute contexts
- [x] #3 Unsupported XML constructs fail with diagnostics
- [x] #4 Executable fixtures cover XML output
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add an explicit XML output mode to the compiler (OutputMode/WithOutputMode, default HTML) orthogonal to the single expression language; propagate the mode to included/extended trees.
2. Emit `doctype xml` as a raw XML declaration in XML mode and reject it with a source-located diagnostic in HTML mode (and reject extra doctype xml arguments).
3. Add XML escaping helpers (xmlText/xmlAttr in RuntimeFuncMap) using encoding/xml rules; emit XML-mode static text, quoted attribute literals, dynamic `=/#{}` text and dynamic attributes through them; keep `!=/!{}`/safeHTML raw escape hatch and emit raw XML lines as trusted raw XML.
4. Add source-located diagnostics for XML-incompatible constructs: Pug script/style elements, nested tags in title/textarea, filters, and &attributes.
5. Update PLAN.md §4.4/§4.5 and docs/compiler-api.md; add testdata/matrix/xml.pug plus jade_matrix_test.go evidence and jade_xml_test.go with encoding/xml validation, escaping assertions and no-JS proof; convert/remove testdata/unsupported/doctype-xml.pug and add XML-mode diagnostic fixtures.
6. Verify gofmt, go vet ./..., go build ./..., go test -race -count=1 ./..., then run independent review, check ACs, finalize, and make one commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented explicit XML output mode: OutputMode/WithOutputMode (default HTML), propagated to included/extended trees; doctype xml emits raw <?xml version="1.0" encoding="utf-8"?> PI in XML mode and is a source-located diagnostic in HTML mode or with arguments; xmlText/xmlAttr RuntimeFuncMap helpers use encoding/xml escaping for static/dynamic text and attributes; raw lines/raw includes are trusted raw XML; buffered comments preserve XML comments with -- validation; source-located diagnostics reject script/style elements, title/textarea RCDATA-incompatible content (nested tags, raw markup/comments, trusted raw), filters, &attributes, and invalid XML element/attribute names; updated PLAN §4.4/§4.5, docs/compiler-api.md, README, docs/decision-map.md; added matrix/xml.pug and jade_matrix_test.go XML evidence plus jade_xml_test.go encoding/xml validation/composition/no-JS tests; removed testdata/unsupported/doctype-xml.pug and added XML diagnostic fixtures.

Evidence: gofmt clean, go vet ./..., go build ./..., go test -race -count=1 ./... all pass. Independent review round 1: AC1 PASS, AC2 PASS, AC3 FAIL (2 blocking findings: nested title/textarea tags via extends block bypassed diagnostics; element-name validation accepted _ok/non-ASCII that html/template escapes), AC4 PASS. Fixed both findings (blockNode traversal in RCDATA check with source-tree-located diagnostics; ASCII-letter-first element name validation) plus non-blocking notes (title/textarea raw/trusted diagnostics, decision-map update, tab/newline escaping assertions). Round-2 re-review could not be resumed because the Agent tool returned no resumable agent id; fixes were self-verified with targeted XML/matrix/unsupported tests and the full gate suite.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed: added explicit XML output mode (jade.OutputMode, jade.WithOutputMode, default OutputHTML) orthogonal to the single Go expression language; XML mode emits doctype xml as a raw XML declaration, escapes static/dynamic text and attributes with encoding/xml through xmlText/xmlAttr helpers returning trusted xml/template values, emits raw lines/includes as trusted raw XML, preserves buffered comments as XML comments, and diagnostics reject HTML-mode/argumented doctype xml, script/style elements, RCDATA-incompatible title/textarea content, filters, &attributes, and invalid XML names. Updated PLAN §4.4/§4.5, docs/compiler-api.md, docs/decision-map.md, README; added testdata/matrix/xml.pug with jade_matrix_test.go evidence and jade_xml_test.go validation/composition/no-JS tests; removed testdata/unsupported/doctype-xml.pug and added XML diagnostic fixtures.

Why: html/template is HTML-contextual and escapes processing instructions/HTML-filters attributes, so XML needs an explicit, documented mode with encoding/xml escaping and honest diagnostics rather than silent wrong XML.

Verification: gofmt -l . clean; go vet ./...; go build ./...; go test -race -count=1 ./...; matrix and unsupported fixture suites including matrix/xml.pug; encoding/xml validation of rendered XML and no-JavaScript assertions; independent review round 1 3/4 ACs PASS (AC3 blocking findings fixed and self-verified; round 2 unavailable due no resumable Agent id).

Risks: XML mode intentionally bypasses html/template HTML URL/CSS/JS filters via URL-independent XML escaping; xmlAttr always XML-escapes values, xmlText passes template.HTML raw as trusted output, and raw lines/raw includes/!= are trusted raw XML whose well-formedness is the author responsibility. Non-HTML XML element names html/template cannot tokenize require raw XML lines.
<!-- SECTION:FINAL_SUMMARY:END -->
