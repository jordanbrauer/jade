# Fork decision map

**Status:** grooming input. This document does not change any decision status;
it reconciles names and surfaces the questions the owner needs to settle. It is
updated when the backlog records a decision that supersedes an earlier one.

Backlog decision IDs and the `PLAN.md` D-row IDs are **independent namespaces**.
Fork decision-11 is not PLAN D11. Use this table when cross-referencing.

## Map

| Fork decision | Topic | Status | PLAN relation | Affected tasks |
|---|---|---|---|---|
| decision-1 | Approach A: Pug -> `html/template` text, no JS/codegen | accepted | D1 | TASK-2…TASK-9 |
| decision-2 | Go template expressions in A; optional B translator | superseded by decision-18 | D2, D13 | TASK-8 |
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
| decision-14 | Explicit unescaped-output escape hatch | accepted | D3/§4.3 | TASK-4 |
| decision-15 | Preserve HTMX/Alpine/Tailwind attributes verbatim | accepted | D15 | TASK-6, TASK-9 |
| decision-16 | B is explicit Go-expression subset; A default | superseded by decision-18 | D2/D13 | TASK-8, TASK-21 |
| decision-17 | Include/filter policy: raw extensions, filters, cycles | accepted | §5.4 (new) | TASK-4, TASK-5, TASK-16 |
| decision-18 | One expression language: Go expressions; remove A and dialect configuration | accepted | D2/D13 (supersedes decision-2, decision-16) | TASK-21 |
| decision-19 | v1 keeps `while` unsupported; Lua L2/L3 owns future while loops | accepted | §4.4, §8 | TASK-20, TASK-22 |

## Open decisions for grooming

These are the current non-accepted records:

1. **decision-8** — Lua staging and whether any fork-side work is needed.
2. **decision-9** — fork/diverge and upstream cherry-pick policy.
3. **decision-10** — trusted templates and third-party theme/sandbox posture.

No fork compiler task is currently gated by a proposed decision.

## Known reconciliation items

- **Accepted decisions lacking task coverage:** decision-13's runtime
  generated-template error mapping is not covered by TASK-7's current ACs.
  Grooming should add an AC/task or scope the decision down. decision-14 is
  covered by TASK-4 and TASK-19: `safeHTML` is in `RuntimeFuncMap`, `!{}`/`!=`
  are tested in text, attribute, and script contexts, and attribute-value
  interpolation supports escaped `#{}` and attribute-context-restricted `!{}`.
- **One expression language:** decision-18 supersedes decision-2 and
  decision-16. There is no `Dialect`, `ParseDialect` or `WithDialect`; `Parse`,
  `Preprocess`, `New` and `Compile` always translate the documented Go
  expression subset, and fixtures/docs use that one syntax.
- **Deferred Pug gaps:** TASK-20 evaluated `while` and closed with decision-19:
  v1 keeps `while` unsupported with the source-located diagnostic, and m-7
  TASK-22 owns Lua L2/L3 while loops alongside m-7 TASK-13 for unbuffered `-`
  code. TASK-11 (`case`/`when`/`default`), TASK-12 (mixin blocks), TASK-14 (rest
  mixin parameters), TASK-15 (attribute spread), TASK-16 (server-side filter
  registry and `:markdown`), TASK-17 (explicit XML output mode and `doctype
  xml`), TASK-18 (escaped interpolation) and TASK-19 (attribute-value
  interpolation) shipped; their matrix rows are `yes`/`restricted` with
  execution evidence. TASK-16 narrows decision-17's v1
  filter restriction for `:markdown`, while unknown filters and `:go` remain
  rejected/diagnosed. TASK-4 owns the v1 matrix and decision-14 coverage; the
  matrix is machine-checked by `jade_matrix_test.go`, and every
  deferred/rejected row has a source-located diagnostic fixture tied to its
  deferred task (m-6, or m-7 for Lua L2/L3).
- **Canonical extension:** decision-12 makes `.pug` canonical. README, PLAN,
  integration docs and task ACs must use `.pug` first and `.jade` as an alias;
  upstream `.jade` fixtures remain compatibility coverage.
- **Numbering:** PLAN D-rows stop at D17; fork decisions now also run to 19.
  This map is the authoritative cross-reference until the owner renumbers.
- **Decision bodies:** the records contain Context/Decision/Consequences;
  proposed records explicitly list open questions, not settled choices.
- **Task gating:** no fork task references a proposed decision after the
  2026-12-11 grooming. decision-8/9/10 remain proposed but have no task
  dependency. TASK-4 now covers decision-14; only decision-13's runtime
  mapping gap remains.
- **Reference alignment:** TASK-2 references decision-12; TASK-5 references
  decisions 3, 11, 12 and 17; TASK-9 references decisions 3, 11, 13 and 15.
  Keep task refs as the gating source of truth and update this map from them.
