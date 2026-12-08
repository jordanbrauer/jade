---
name: ship-backlog-task
description: Run one jade Backlog task from pickup through one reviewed commit. Use when asked to take the next compiler task, continue the backlog, or implement a specific TASK-N ticket; covers selection, repo research, planning, implementation, verification against executable html/template fixtures, an independent subagent review, and the per-ticket commit.
---

# Ship one backlog task (jade)

You are executing **exactly one** ticket from `backlog/`. One ticket = one
commit. Do not pick up a second ticket in the same run.

This workflow overrides any general “do not commit unless asked” rule: the
project owner asked for one commit per reviewed ticket.

You may be running as a **subagent** (spawned by a driver). If so: never load or
follow `.agents/skills/drive-backlog-run` — you are an implementer, not an
orchestrator, and you must not spawn further implementers. You may spawn exactly
one reviewer (step 5), resumed for a second round.

Read before doing anything else:

- `AGENTS.md` — Backlog workflow rules
- `PLAN.md` — compiler scope, Pug subset, A/B expression design, risks
- `docs/hex-integration.md` — compiler/view ownership and API contract
- `backlog task view TASK-N --plain` — the whole ticket, including dependencies
- the fork decision the ticket names (`backlog decision list --plain`)
- the source, tests and `testdata/` fixtures for the area you touch

Environment notes:

- Go module: `github.com/jordanbrauer/jade`; toolchain pinned in `go.mod`
  (currently Go 1.26.11).
- There is no `justfile`, no `hex` binary, and no framework dependency. Do not
  import `github.com/jordanbrauer/hex`.
- The compiler emits `html/template` source. Tests must compile a Pug fixture,
  parse the result with stdlib `html/template`, and execute it. Golden text
  alone is not sufficient.
- Fixtures are real `.jade`/`.pug` files under `testdata/`; do not inline large
  template fixtures as Go strings.
- Prefer black-box tests through the public compiler API. Internal parser tests
  may live in `package jade` when they need internals, but never add test-only
  exported methods, mutable globals, or production seams just for tests.
- CI runs gofmt, vet, build and race tests. `actionlint` validates the workflow
  when it is available locally.

## 1. Pick the task

```bash
git status --short          # must be clean; if not, stop and report
backlog task list --plain
backlog task view TASK-N --plain
```

Selection rules:

- If the user named a ticket, that is the ticket — still verify dependencies
  are `Done`.
- Otherwise take the earliest active milestone in order: `m-1` Parser parity,
  `m-2` HTML renderer, `m-3` Pug 3 gaps, `m-4` Hex integration, `m-5` Docs and
  release. `m-0` is fork hygiene and should already be complete.
- Within a milestone, prefer chores/tooling that unblock work, then priority,
  then the lowest ordinal.
- Never start a ticket with an unmet dependency. Never start work gated on a
  `proposed` decision. Do not start release work (`m-5`) unless the owner asked.
- If nothing is eligible, report the blockers and stop.

## 2. Research, then confirm doable

Read the ticket's description, ACs, references, and every file it names. Survey
the current compiler and test harness:

```bash
git log --oneline -10
git log --all --oneline --grep="TASK-N"
```

Look for a reason **not** to start:

- staleness: a path, symbol, command or fixture the ticket names no longer
  exists;
- a `git log --all --grep="TASK-N"` commit that already implements it;
- an AC that contradicts `PLAN.md`, a decision, another AC, or the compiler/view
  boundary;
- a missing capability held by an unfinished task;
- a product/API decision the owner has not made;
- scope that belongs to hex (`hex/view`, `hex/site`, the generator, theme
  conversion) rather than this compiler.

If any of that is true: do **not** start and do **not** guess. Record the blocker
with `backlog task edit TASK-N --notes "Blocked: ..."` and report it with the
specific question. `groom-backlog` is owner-invoked; never load it yourself.

Otherwise:

```bash
backlog task edit TASK-N -s "In Progress"
backlog task edit TASK-N --plan $'1. ...\n2. ...\n3. Verify ...'
```

The plan is numbered, maps to the ACs, and names the fixtures/tests you will add.

## 3. Implement

- Work in small slices; run the relevant gate after each slice.
- Keep the emitted source valid `html/template`: test parse **and** execution.
- Cover both successful rendering and the documented diagnostic path.
- Preserve the public contract in `docs/hex-integration.md`: `Parse` and
  `Preprocess(name, source)` stay usable; FS-aware compiler work must not break
  callers without includes.
- Do not execute JavaScript, generate Go source, or add a hex import.
- No import aliases unless the compiler forces disambiguation.
- Keep the AST/emitter seam from `PLAN.md`; do not hardcode `{{ ... }}` into
  every node where a typed expression node is appropriate.
- Stay inside the ticket. If you discover out-of-scope work, stop and ask
  whether to extend the ticket or create a follow-up; never expand scope
  silently.
- Record progress with `--append-notes`; update the plan when the approach
  changes.

## 4. Self-verify before asking for review

From the repo root:

```bash
gofmt -l .                  # must print nothing
go vet ./...
go build ./...
go test -race ./...
```

If the ticket touches CI, also run `actionlint .github/workflows/ci.yml` when
available.

Evidence must be observable, never “the code exists”:

- compile a ticket-specific `.jade` fixture, assert the emitted source parses,
  execute it with fixture data, and assert the HTML/error;
- for FS/includes work, execute a real include/extends fixture over `fs.FS`, not
  only a string helper;
- for diagnostics, assert file, line and message;
- for the HTMX/Alpine/Tailwind fixture, assert attribute names and values
  survive verbatim;
- for API changes, run a small caller using the documented public API.

## 5. Independent review by a new subagent

Capture the starting commit first:

```bash
git rev-parse HEAD
```

Spawn a **fresh** `Agent` (`subagent_type: general-purpose`) — never review your
own diff. Give it everything it needs:

- repo path and ticket ID; `backlog task view TASK-N --plain` is its source of
  truth;
- the verbatim AC list and the decision/PLAN paths the ticket names;
- the diff command (`git diff <starting-commit>`);
- instructions to read the code/tests, **run** the gates and per-AC commands,
  and check for behaviour gaps, invalid emitted templates, test quality (would
  the test fail if behaviour regressed?), scope creep, convention drift, and
  drift from `PLAN.md`/`docs/hex-integration.md`;
- output format: a table `AC | PASS/FAIL/UNVERIFIED | evidence`, then blocking
  findings with `file:line` and a one-line fix; no edits, no commits;
- "do not load `.agents/skills/drive-backlog-run`; you are a reviewer, not an
  orchestrator."

Fix every `FAIL` and blocking finding, re-run step 4, then re-review. Use the
same reviewer via `resume` when possible. **Cap at two review rounds**; if issues
remain, stop and report instead of committing.

## 6. Finalize the ticket

Only with a clean review and green gates:

```bash
backlog task edit TASK-N --check-ac 1 --check-ac 2 ...   # every AC, with evidence
backlog task edit TASK-N --notes "..."                   # what changed, evidence, risks
backlog task edit TASK-N --final-summary "..."           # changed / why / verification
backlog task edit TASK-N -s Done
```

Do not check an AC you cannot point at evidence for. Do not mark Done while a
finding is open.

## 7. One commit for the ticket

```bash
git status --short          # only this ticket's code, tests, fixtures, docs, backlog files
git diff --stat
```

If unrelated changes are present, stop and ask — do not sweep them into the
commit.

```bash
git add -A
git commit -m "TASK-N <imperative subject>" -m "<what changed and why>

ACs: <which criteria this proves>
Verification: gofmt clean, go vet, go build, go test -race, <fixture evidence>
Review: subagent verdict <n>/<n> ACs pass, 0 blocking findings"
```

One commit per ticket, including the `backlog/` files for that ticket.
Imperative mood, present tense, no conventional-commits prefix. No `--amend`,
no squashing unrelated work, never a red tree, no push.

## Report back

State: ticket ID and title, commit SHA, which ACs were checked with what
evidence, the reviewer verdict, the gates you ran, and anything deliberately
left out (with the follow-up ticket if one was created).
