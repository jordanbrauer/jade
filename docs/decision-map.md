# Fork decision map

**Status:** grooming input. This document does not change any decision status;
it reconciles names and surfaces the questions the owner needs to settle.

Backlog decision IDs and the `PLAN.md` D-row IDs are **independent namespaces**.
Fork decision-11 is not PLAN D11. Use this table when cross-referencing.

## Map

| Fork decision | Topic | Status | PLAN relation | Affected tasks |
|---|---|---|---|---|
| decision-1 | Approach A: Pug -> `html/template` text, no JS/codegen | accepted | D1 | TASK-2…TASK-9 |
| decision-2 | Go template expressions in A; optional B translator | accepted | D2, D13 | TASK-8 |
| decision-3 | Keep `Preprocess`; add FS-aware compiler | accepted | D7, §5.4 | TASK-5, TASK-9 |
| decision-4 | Honest Pug subset; source diagnostics; no full Pug/JS | accepted | D6 | TASK-4, TASK-7 |
| decision-5 | Compiler vs `hex/view` ownership | accepted | D17 | all, TASK-9 |
| decision-6 | Module rename; package stays `jade` | accepted | D8 | Phase 0 |
| decision-7 | Retire `cmd/jade`/Go codegen | accepted | §1, Phase 0 | Phase 0 |
| decision-8 | Lua staging: L1 hex/view first, L2/L3 later | **proposed** | D10 | none in fork |
| decision-9 | Fork and diverge; upstream best-effort | **proposed** | D11 | none direct |
| decision-10 | Templates trusted; untrusted themes blocked on sandboxing | **proposed** | D12 | none direct |
| decision-11 | Views are untyped; no page/include marker | accepted | §5.4 (new) | TASK-5, TASK-9 |
| decision-12 | `.pug` canonical; `.jade` compatibility alias | accepted | §1 (new) | TASK-2, TASK-5, docs |
| decision-13 | Source diagnostics; map template errors back to Pug | accepted | D6/§5.5 (new) | TASK-7 (coverage gap) |
| decision-14 | Explicit unescaped-output escape hatch | accepted | D3/§4.3 (new) | TASK-4 (coverage gap) |
| decision-15 | Preserve HTMX/Alpine/Tailwind attributes verbatim | **proposed** | D15 says accepted direction | TASK-6 (gated), TASK-9 (gated) |
| decision-16 | B is explicit Go-expression subset; A default | **proposed** | D2/D13 | TASK-8 (gated) |
| decision-17 | Include/filter policy: raw extensions, filters, cycles | **proposed** | §5.4 (new) | TASK-4 (gated), TASK-5 (gated) |

## Open decisions for grooming

These are the current non-accepted records:

1. **decision-8** — Lua staging and whether any fork-side work is needed.
2. **decision-9** — fork/diverge and upstream cherry-pick policy.
3. **decision-10** — trusted templates and third-party theme/sandbox posture.
4. **decision-15** — attribute preservation. PLAN D15 already records the
   direction as accepted; the fork record is still proposed and TASK-6 and
   TASK-9 are therefore gated.
5. **decision-16** — B dialect scope, exact expression subset, helper map.
6. **decision-17** — include/filter policy, filter set, raw extension set;
   TASK-4 and TASK-5 are gated.

## Known reconciliation items

- **Status mismatch:** PLAN D15 says accepted; fork decision-15 says proposed.
  Do not silently change either. Grooming must choose the status.
- **Accepted decisions lacking task coverage:** decision-13's runtime
  generated-template error mapping is not covered by TASK-7's current ACs;
  decision-14's unescaped-output/trusted-value path is not explicit in TASK-4.
  Grooming should add ACs/tasks or scope the decisions down.
- **Canonical extension:** decision-12 makes `.pug` canonical. README, PLAN,
  integration docs and task ACs must use `.pug` first and `.jade` as an alias;
  upstream `.jade` fixtures remain compatibility coverage.
- **Numbering:** PLAN D-rows stop at D17; fork decisions now also run to 17.
  This map is the authoritative cross-reference until the owner renumbers.
- **Decision bodies:** the records now contain Context/Decision/Consequences;
  proposed records explicitly list open questions, not settled choices.
- **Task gating:** TASK-4, TASK-5, TASK-6, TASK-8 and TASK-9 reference
  proposed decisions and should not be picked up until those decisions are
  accepted (the ship/drive skills enforce this by task reference).
- **Reference alignment:** TASK-2 now references decision-12; TASK-5
  references decisions 3, 11, 12 and 17; TASK-9 references decisions 3, 11, 13
  and 15. Keep task refs as the gating source of truth and update this map
  from them.
