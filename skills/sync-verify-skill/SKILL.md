---
name: sync-verify-skill
description: "Write or update a repository's own `verify-<area>` skill: an app check that drives the real app the way a user does, or a model check that proves a promise holds in every order of events. Use when a repo has no scripted way to prove behavior, when asked to model-check a race or state machine, or when an existing verify skill drifted from the code."
---

# Sync verify skill

Write a `verify-<area>` skill into one repository, so the next agent can
prove a change there without learning the app first. Write for an agent who
reads it cold, mid-change.

| Ask | Mode |
| --- | --- |
| no verify skill for the area, or "start over" | [Write](#write) |
| a verify skill exists | [Update](#update) |

| Question | Kind |
| --- | --- |
| does the feature work for a user? | **app**: launch, drive, capture evidence |
| can events happen in an order that breaks a promise? | **model**: a TLA+ model checked with [everystate](https://github.com/mattzcarey/everystate/blob/main/skills/formal-verification/SKILL.md) |

A repo can hold several: one app check per app surface, one model check per
promise.

## Rules

Every check you write or update follows these:

- **Red first.** A check is proof only after you saw it fail on a broken
  variant: a removed guard, two steps reordered, a feature switched off.
  Keep the broken variant as a second config or a recorded command.
- **Findings stay findings.** When the code breaks a check, report the
  counterexample in the code's own words and the harm in one sentence. The
  property, the model and the journey stay as strong as they were. Product
  code changes only when the user asks, and the report lists every code
  change you made during the run.
- **True to the code.** Each model step and each journey step points to code
  a reviewer can open, with the repo's own names. One indivisible step in the
  code is one step in the check. Take properties from what the repo already
  promises: its tests, docs, and written rules.
- **Base judges the change.** Judge a change with the verify skill and model
  as they are on the base branch. A change to the check itself is its own
  reviewed change.
- **Honest scope.** Each check states its bounds, its assumptions, and what
  it leaves out. A pass covers that scope only.
- **Tight rerun.** One command, a pinned tool version, a run short enough
  for every relevant change.
- **Stable.** A flaky check gets its root cause fixed, or it is deleted with
  the reason written in the skill. Retries, sleeps, and skips stay out.
- **Synced at.** Each check records the files it covers and the commit at
  which it last matched the code. Move that commit only after you confirmed
  the check against it.
- **Evidence survives.** Cleanup stops only what the run started and keeps
  every proof file at a location the skill names.

Fix-and-rerun rounds stop at three; then hand the state to the user.

## Write

1. **Locate.** Find the repo's project skills directory from its agent guide,
   else the harness default (`.claude/skills/`). Target
   `<skills>/verify-<area>/`.
2. **Read the repo.** Answer from code and docs before asking the user:
   - App kind: the surface a user touches; how it starts locally, its ports,
     env, seed data, and auth; existing drivers (Playwright, simulators,
     CLI harnesses, HTTP); what evidence it can capture; whether two
     instances can run side by side.
   - Model kind: the promise where a break harms users and tests rarely
     reach the case, the code that keeps it, and the events that interleave.
   Ask only what the repo cannot show, one question at a time with a
   recommendation.
3. **Make it run.** A checkout that does not build or start gets fixed or
   reported before you write steps against it.
4. **Write** the [generated skill](#generated-skill).
5. **Prove it.** Follow the generated skill once, as the next agent would, on
   a scratch change that breaks the property or the feature. It goes red.
   Drop the scratch change; the check returns to green or to the findings you
   report. Then run its cleanup and confirm the evidence is still there.
6. **Report**: path, kind, what is proven, bounds, findings, the red-first
   proof, and what stays unverified.

## Update

1. **Find the checks.** Read each `verify-*` skill, or the one the user
   named. Collect per check: property or features, covered code, bounds,
   command, synced-at commit.
2. **Run as is.** Record each result before changing anything.
3. **Read every change to covered code** since synced-at, renames and moves
   included, plus new code that reaches the guarded state or a new
   user-facing surface. Classify each:
   - **no effect**, checked against the check, not the commit message;
   - **shape changed**: the check must change to describe the code again;
   - **promise changed**, with evidence in the change (tests, docs, commit
     message); cite it;
   - **promise may be broken**: no evidence of intent.
4. **Update from the code**, before you rerun. Keep bounds unless the change
   makes them wrong.
5. **Rerun and judge.** A pass gets a fresh red-first proof. A failure gets
   its counterexample replayed step by step against the real code: a step the
   code cannot take is a model bug to fix; otherwise it is a code bug.
6. **Prune.** Remove steps, features, and checks whose code is gone, and
   cover new surfaces you found.
7. **Report** one row per check: **in sync**, **updated**, **bug**, or
   **blocked**, with the commits read and the red-first proof. Verification
   edits ship in their own change, apart from any product fix.

## Generated skill

`SKILL.md`, with frontmatter `name: verify-<area>` and a `description` that
names the area, the kind, and the changes that should trigger it.

App kind:

- **Launch**: the command that reaches a usable state from empty data, and
  the signal that says ready.
- **Doctor**: one read-only check that this instance is worth driving.
- **Drive**: real selectors, commands, and routes from this repo.
- **Evidence**: what to capture and where; the real user path, side effects
  included.
- **Cleanup**: stop what the run started; keep the evidence.
- **Features**: `features/<feature>.md`, one file per user-facing feature,
  each with how a user reaches it, how to drive it, and the end state that
  proves it.

Model kind:

- **Promise**: the property and the harm, one plain sentence each.
- **Files**: the spec, its config, and the broken config.
- **Run**: the command and the exit code that means pass.
- **Covers**: files and functions, and the synced-at commit.
- **Scope**: bounds, assumptions, and what the model leaves out.
- **Conform** (optional): where the app logs a trace for `everystate conform`
  and the command that checks it.

Both kinds end with **Upkeep**: one line saying that a change to covered code
means re-running this skill in Update mode.
