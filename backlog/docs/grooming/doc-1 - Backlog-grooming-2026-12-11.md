---
id: doc-1
title: Backlog grooming 2026-12-11
type: other
created_date: '2026-12-11T20:15:00Z'
updated_date: '2026-12-15T03:05:00Z'
---
# Backlog grooming 2026-12-11

**Scope:** decision-focused grooming for the compiler decisions blocking the next
milestone. m-1 (parser parity) is complete. No production code was changed.

## Summary

- 3 decisions accepted: decision-15, decision-16, decision-17.
- 0 tasks created, closed, or re-scoped.
- 0 production-code changes.
- m-2 TASK-5, m-3 TASK-4/TASK-6/TASK-8, and m-4 TASK-9 are no longer gated by a
  proposed decision.

## Findings and actions

| ID | Type | Evidence | Action |
|---|---|---|---|
| decision-15 | Status hygiene | PLAN D15 said accepted; fork decision-15 was proposed; TASK-6/TASK-9 referenced it. | Accepted. TASK-6 and TASK-9 unblocked. |
| decision-16 | Under-specified | TASK-8 ACs defined a concrete B subset, but the decision said exact syntax remained open. | Accepted with TASK-8's subset plus bracket access translated via `index`/`slice` helpers. TASK-8 unblocked. |
| decision-17 | Under-specified | TASK-2/TASK-7 already implement a concrete policy, but the decision left raw extensions and filters open. | Accepted current v1 policy: `.pug`/`.jade` parsed; `.js`/`.css`/`.tpl`/`.md` raw; no filters; missing includes and cycles are errors. TASK-5 and TASK-4 unblocked. |
| TASK-4 | Known coverage gap | decision-14 (explicit unescaped output) is accepted, but TASK-4 still describes unescaped interpolation as unsupported. | Not changed in this run; documented as the next decision-coverage gap. |
| TASK-7 | Known coverage gap | decision-13 requires generated-template runtime error mapping; TASK-7 ACs cover compile-time diagnostics only. | Not changed; remains recorded in TASK-7 notes and docs/hex-integration.md. |
| decision-8/9/10 | Still proposed | Lua staging, fork/diverge, and theme trust posture remain proposed. | Left proposed; no fork compiler task currently depends on them. |

## Applied this run

- decision-15 accepted; body updated with the accepted status.
- decision-16 accepted; body updated with bare identifiers, operator translation,
  and bracket access via `index`/`slice` helpers.
- decision-17 accepted; body updated with the settled raw-extension list and
  no-filters v1 policy.
- `PLAN.md`: D13 and D15 marked accepted; B bracket access documented; include
  and filter rows corrected; stale B open questions removed and remaining data-file
  questions renumbered.
- `docs/decision-map.md`: statuses updated; open-decision and task-gating sections
  reconciled.
- Dated grooming notes added to TASK-4, TASK-5, TASK-6, TASK-8, and TASK-9.

## Proposed / awaiting approval

None. All three decisions were explicitly confirmed by the owner.

## Needs your call / carry-forward

1. decision-14's unescaped-output/trusted-value path is still not represented in
   TASK-4's acceptance criteria.
2. decision-13's generated `html/template` runtime-error mapping is still not
   represented in TASK-7's acceptance criteria.
3. TASK-4's support matrix still lists `case`, mixin blocks, and unbuffered code
   as supported even though TASK-2 now diagnoses them; TASK-4 owns reconciling
   that.
4. decision-8, decision-9, and decision-10 remain proposed but do not gate any
   compiler task.

## Tooling note

Backlog 1.55.3 exposes decision status edits through the CLI but not decision
body edits. Status/frontmatter was changed with `backlog decision edit`; the
Context/Decision/Consequences bodies were updated in the decision files so the
accepted records match the settled policy.

## Deferred Pug gaps (second pass)

**Scope:** owner approved the recommended TASK-4 split after decisions 15-17.

- **Deferred, not implemented in v1:** case/when/default, mixin blocks, unbuffered Go-template code, rest mixin parameters, attribute spread, filters, XML doctype/output, escaped interpolation, attribute-value interpolation, and while-loop evaluation.
- **New milestone:** m-6 Pug 3 deferred gaps.
- **New tasks:** TASK-11 through TASK-20, one per deferred construct, all assigned to m-6.
- **TASK-4 rescoped:** now owns the v1 support matrix, decision-14 safeHTML/unescaped-output coverage, the mixed =/!= attribute-flag bug, and links to the m-6 tasks. It no longer tries to implement the deferred gaps.
- **decision-14 clarified:** #{} and = stay escaped; !{} and != use the documented safeHTML helper; text is the primary path, attributes remain context-escaped; unbuffered - code is deferred to TASK-13.
- **PLAN support matrix:** deferred constructs now say deferred with their m-6 task IDs; supported rows remain supported.
- **Decision map:** decision-14 no longer marked as a coverage gap; decision-13 runtime mapping remains the only accepted-decision coverage gap.

### Needs your call

1. decision-13 generated html/template runtime-error mapping is still not covered by TASK-7 ACs.
2. TASK-4's implementation of safeHTML/attribute restrictions and the mixed =/!= bug is the last m-3 work.

## Standalone API cleanup

- Renamed docs/hex-integration.md to docs/compiler-api.md.
- Rewrote the document as a consumer-agnostic compiler API contract: entry points, FS include/extends behavior, dialect selection, RuntimeFuncMap/safeHTML, diagnostics, trusted-output and frontend-attribute rules, and template-set semantics.
- Removed hex-specific ownership/adoption/checklist content; hex adoption remains tracked in the hex backlog.
- Rescoped TASK-9 to “Publish the standalone compiler API”.
- Renamed m-4 from “Hex integration” to “Compiler API”; updated README, PLAN, docs/dialect-b.md and the agent skills to the new doc/milestone names.
- Updated README wording so the compiler is described as a standalone library, not a hex-specific contract.

## TASK-13 moved to Lua L2/L3

- Created m-7 “Lua template backend (L2/L3)”.
- Moved TASK-13 from m-6 to m-7 and rescoped it from a Go-template action escape hatch to Lua-backed unbuffered code blocks.
- v1 keeps unbuffered - disallowed with a source-located diagnostic; buffered =/#{} remain the supported output path.
- Updated PLAN, decision-14, the decision map, TASK-4 notes, and the matrix test so deferred task links may target m-6 or m-7 and must match the task's actual milestone.

## TASK-16 filter amendment

- TASK-16 shipped the built-in `:markdown` server-side filter (goldmark) and a per-Compiler filter registry.
- decision-17 body amended: v1 supports `:markdown` plus registered filters; `:go` remains retired; unknown filters are diagnostic.
