---
name: groom-backlog
description: Groom this compiler repository's backlog against its own sources of truth — tasks, milestones, decisions, PLAN and integration docs checked against code, fixtures and git history; finds stale, duplicate, already-implemented, decision-gated, under-specified and untracked work. Interactive and report-first; each finding is confirmed before anything changes, and every run writes a report doc. Top-level only — never load this from a subagent.
---

# Groom the backlog (jade)

You are reconciling the Backlog state (`backlog/`) with the compiler
repository. You do **not** implement compiler work, change production code, or
change ticket scope. You find discrepancies, evidence them, and ask the owner
what to do — one finding at a time.

## Recursion guard

Top-level only. If you are a subagent (spawned by `Agent`/`SubagentWorkflow`),
stop — do not run this skill or edit the board. Implementers follow
`ship-backlog-task`; the owner drives `drive-backlog-run`.

## Delegation (optional, breadth only)

Investigating is parallel; deciding is not. Fan out **only for a full-board
sweep** (no milestone scope): the board plus PLAN/history is more context than
one pass should hold.

- One `Explore` (or read-only `general-purpose`) subagent per audit lane:
  *task auditor* (per-milestone refs, `git log --grep="TASK-N"`, ACs/status),
  *docs auditor* (PLAN vs code/testdata, README links, integration contract),
  *decision auditor* (proposed/accepted decisions vs tickets depending on
  them), *problem auditor* (`TODO/FIXME`, unsupported constructs, test gaps,
  CI/tooling gaps).
- Each returns **structured findings only** — type, subject, evidence
  command/path/commit, suggested action; no prose, no edits. Contract in every
  prompt: read-only; never edit the board; never load or run `groom-backlog` or
  `drive-backlog-run`; do not create tickets or commits.
- Keep it single-agent for a milestone scope (few tickets — fan-out overhead
  exceeds the work).
- **Re-verify every returned finding yourself** (run the cited command once)
  before it enters the Q&A. A hallucinated finding wastes the owner's time; drop
  or downgrade anything that does not reproduce.
- The interactive questions, all writes, and the report doc remain strictly
  top-level.

## Sources of truth to reconcile against

- `PLAN.md` — compiler scope, locked decisions, Pug subset, A/B design, phases,
  risks, open questions.
- `docs/hex-integration.md` — compiler/view boundary, public API contract.
- `README.md` — public status, scope, usage, backlog links.
- `backlog/docs/` — design and grooming records.
- `backlog/decisions/` — accepted vs proposed decisions.
- Code reality: package tree, exported API, `go.mod`, CI workflow,
  `testdata/` fixtures, examples.
- History: `git log --all --grep="TASK-N"`, `git log -S`, `git show` for claimed
  implementations.
- Board itself: `backlog task list --plain`, `backlog milestone list --plain`,
  `backlog decision list --plain`, `backlog doctor`.
- Upstream: Joker/jade at `2a11849`; the fork's provenance and retired
  codegen path.

## Finding taxonomy (cite evidence for every one)

1. **Stale reference** — a path, symbol, fixture, command or doc a ticket names
   no longer exists. Check `refs`, description, notes; `test -e <path>`;
   `grep -rn`. Known jade traps: the old module path `github.com/Joker/jade`
   (only upstream references should remain), the retired `cmd/jade` codegen
   path, `golang.org/x/tools`, removed codegen fixtures, upstream `.tpl`
   fixtures that encode broken output, and PLAN claims that no longer match
   Phase 0.
2. **Already implemented** — `git log --all --grep="TASK-N"` has a commit, or
   the described API/behaviour exists, while the task is To Do. Code "seeming
   to exist" is not enough — need a commit or a live symbol/behaviour.
3. **Duplicate / overlap** — two tickets with the same scope, a ticket
   duplicated by a decision, or `backlog doctor` findings (duplicate IDs,
   dependency cycles).
4. **Decision-gated** — depends on a `proposed` decision; or cites a decision
   whose open questions are unanswered.
5. **Under-specified** — no ACs where the milestone implies done-ness, no refs,
   "TBD/decide later", a bug ticket without a reproduction, silently widened
   scope.
6. **Doc drift** — PLAN vs actual compiler/test layout, README vs API, backlog
   links to removed docs or hex tasks, phase status inconsistent with git
   history.
7. **Untracked known problem** — `grep -rn 'TODO\|FIXME'` in source; decision
   open items; `PLAN.md` "Open questions"/"Risks"; known unsupported
   constructs with no task; test gaps.
8. **Milestone hygiene** — completed milestone with non-Done tasks; tasks with
   no milestone; an "icebox" milestone acting as a dumping ground; open tasks
   blocked on owner-only actions.
9. **Status hygiene** — `In Progress` untouched; `Done` with unchecked ACs;
   notes contradicting status.

## Interactive protocol — nothing changes silently

Work through findings **one at a time** (worst evidence first). For each,
present: the finding, its evidence (command output/paths/commit), and a
question with these actions:

- **apply bookkeeping** — fix refs/paths/milestone/labels on the ticket, add a
  dated note.
- **propose ticket** — draft a new task/decision (title, description,
  milestone, refs); the owner accepts or rejects before you create it.
- **propose closure** — close as duplicate/already-implemented/won't-do; every
  closure requires explicit approval, with the evidence in the closing note.
- **needs-call** — the owner must decide something you cannot (scope, priority,
  whether a deferred idea is dead). Apply the `needs-call` label and note it in
  the report.
- **skip** — record it as seen and unchanged; do not re-raise identical
  findings in later runs unless the evidence changed.

Never close, create, or re-scope anything without that explicit answer. Never
run `backlog doctor --fix`, never edit production code, never rewrite ACs.

## Report doc (every run)

Write a record even when nothing changed:

```bash
backlog doc create "Backlog grooming YYYY-MM-DD" -p grooming
```

Contents: scope (all vs a milestone), summary counts, the findings table (ID,
type, evidence, action taken/proposed), "Applied this run", "Proposed (awaiting
approval)", and **"Needs your call"** — the cross-grooming list of `needs-call`
items. Idempotency: the report's date/ID is the run marker; on a re-run, skip a
finding already recorded with the same evidence, and re-raise it only if the
evidence changed.

## Apply mode (only after confirmations)

- One commit, backlog/docs only: `Groom backlog: <summary>`.
- Includes: approved bookkeeping edits, approved closures/creations, the report
  doc, dated `Groom YYYY-MM-DD:` notes.
- Excludes: production code, `testdata/` changes, generated artifacts, AC/scope
  rewrites, anything the owner answered "needs-call" on.
- If the working tree is dirty from outside the run, stop and ask before
  touching anything.
