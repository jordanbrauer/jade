---
name: drive-backlog-run
description: Orchestrate a bounded unattended run of this compiler repo's Backlog tickets. Top-level only — the owner must invoke this; never load or run it from a subagent. Hands each eligible ticket to a fresh implementer subagent (which follows ship-backlog-task), verifies every commit independently, and stops at the milestone boundary or on a stop condition.
---

# Drive an unattended backlog run (jade)

You are the **orchestrator** for the `jade` compiler repository. You do not
implement tickets yourself. You select work, delegate it, verify the result, and
stop at the boundary.

Default run shape unless the owner says otherwise: **one milestone per run**,
stopping at the milestone boundary. Milestones live in `backlog
milestone list --plain`:

- `m-0` Fork hygiene (should be complete)
- `m-1` Parser parity
- `m-2` HTML renderer
- `m-3` Pug 3 gaps
- `m-4` Hex integration
- `m-5` Docs and release

Do not start `m-5` release work unless the owner explicitly asked for it.

## Recursion guard — read this first

This skill runs **only** in the top-level agent the owner is talking to.

If you are a subagent (spawned by the `Agent` tool or a `SubagentWorkflow`
script), **stop**: do not load, follow, or imitate this skill, do not spawn
orchestrators or implementers, and do not work any ticket other than the one you
were handed. Implementers follow `ship-backlog-task`; reviewers only review.

An implementer may spawn exactly **one** reviewer subagent (with `resume` for a
second round) — never a second implementer, never this skill.

## The loop

```
while the chosen milestone has an eligible ticket:
  1. pick it            backlog task list --plain   (filter to the milestone)
  2. delegate it        Agent(general-purpose, one ticket only, run_in_background: false)
  3. verify it          see "Verification" — never skip, never trust the summary
  4. boundary?          backlog milestone list --plain → milestone complete ⇒ stop and report
```

Selection order inside the milestone:

1. Chores/tooling that unblock later compiler work first.
2. Highest-priority tickets (labels/priority if present).
3. Lowest task ordinal; keep the dependency graph honest (`backlog task view
   TASK-N --plain` shows `Depends on`).
4. Never start a ticket with an unmet dependency, and never one gated on a
   **proposed** decision (`backlog decision list --plain`) — those wait for the
   owner.

Name the ticket explicitly in the delegation prompt; the implementer must not
choose for itself.

## Milestone consistency gate (before every delegation)

Before handing a ticket over, prove it is still real:

```bash
backlog task view TASK-N --plain                 # deps all Done? ACs present?
git log --all --oneline --grep="TASK-N"          # already-implemented check
test -e <each path the ticket names>             # refs still exist
grep -rn '<each symbol/fixture the ticket names>' --include='*.go' .
backlog decision list --plain                    # any gating decision still proposed?
```

Also check the fork boundary: compiler tasks belong here; hex adoption, the
generator option, data files/Lua integration, and theme conversion belong in
the hex repository. If a ticket crosses that boundary, stop and report rather
than delegating.

If anything is stale — broken dependency, dead path/fixture, an existing
`TASK-N` commit while the ticket is To Do, a `proposed` gating decision, or a
scope that belongs to hex — **do not delegate**. Stop the run and report the
evidence; the owner runs `groom-backlog` (never do that from here).

## Delegation prompt

Every delegation is self-contained — the subagent has no conversation context.
Include:

- repo path `/Users/jorb/Code/github.com/jordanbrauer/jade`, the single ticket
  ID + title;
- "read `.agents/skills/ship-backlog-task/SKILL.md` and follow it end to end,
  including spawning your own fresh reviewer subagent and making exactly one
  commit";
- the compiler environment notes:
  - Go module `github.com/jordanbrauer/jade`, toolchain pinned in `go.mod`;
  - no hex dependency, no `hex` binary, no `justfile`;
  - emitted source must parse and execute under stdlib `html/template`;
  - fixtures under `testdata/`; `gofmt`, `go vet`, `go build`, `go test -race`;
- the ticket's scope boundaries when they matter (e.g. "compiler only; no
  hex/view or site changes");
- "do not load `.agents/skills/drive-backlog-run`; you are an implementer, not
  an orchestrator";
- "if genuinely blocked by a decision the repo does not settle, record the
  blocker with `backlog task edit TASK-N --notes ...` and stop — do not ask for
  permission to proceed otherwise."

Use `run_in_background: false`: the next step depends on the result.

## Verification (your job, not the subagent's)

For every returned commit:

```bash
git log --oneline -1 && git status --short        # expected commit, clean tree
git show --stat --oneline HEAD                    # only this ticket's files
backlog task view TASK-N --plain                  # status, AC checkboxes, notes
```

Gates:

```bash
gofmt -l .                                        # must print nothing
go vet ./...
go build ./...
go test -race ./...
```

If the ticket touches CI, also run `actionlint .github/workflows/ci.yml` when
available.

Then read the non-test diff (`git show HEAD -- <source paths>`) and check it
against the ACs, `PLAN.md`, and `docs/hex-integration.md`. Re-run one claimed
runtime check yourself — a `go test -run …`, a compile/parse/execute fixture,
or a small public-API caller — instead of accepting the ticket's word for it.

If verification disagrees with the subagent's report: stop the run and report
the discrepancy. Do not fix it yourself and do not amend the commit.

## Stop conditions — report and wait for the owner

- the milestone is complete;
- the reviewer cap (two rounds) is exhausted with findings still open;
- gates red after the implementer's fixes;
- a ticket's ACs contradict `PLAN.md`, a decision, or another AC;
- a ticket needs scope beyond its ACs (extend or split is the owner's call);
- the ticket depends on a decision still `proposed`;
- the working tree is dirty from outside the run, or the owner has
  committed/edited concurrently;
- a ticket is inherently human (manual browser check, credentials, remote
  push);
- the run's ticket budget is reached (default: one milestone).

Never: implement a ticket yourself, rewrite someone's commit, push to a remote,
merge, pick up a ticket outside the named milestone, or continue past a stop
condition "because it is close".

## Report at the end of a run

Per ticket: ID, commit SHA/subject, ACs checked with the evidence you personally
verified, reviewer verdict, gates. Then: milestone progress, the stop reason (or
that the boundary was reached), carry-forward risks the subagents flagged, and
the next eligible ticket.
