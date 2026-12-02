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
| no verify skill for this area, or "start over" | [Write](#write) |
| a verify skill for this area exists | [Update](#update) |

| Question | Kind |
| --- | --- |
| does the feature work for a user? | **app**: launch, drive, capture evidence |
| can events happen in an order that breaks a promise? | **model**: a TLA+ model checked with [everystate](https://github.com/mattzcarey/everystate/blob/main/skills/formal-verification/SKILL.md) |

An area is one app surface or one promise, so a repo can hold several
verify skills.

## Rules

Every check you write or update follows these:

- **Red first.** A check is proof only after you saw it fail on a broken
  variant: a removed guard, two steps reordered, a feature switched off.
  Keep the broken variant as a second config or a recorded command, and
  revert any scratch edit to product code.
- **Findings stay findings.** When the code breaks a check, report the
  counterexample in the code's own words and the harm in one sentence. The
  property, the model and the journey stay as strong as they were, unless
  the promise itself changed with evidence ([Update](#update) step 3). Product
  code changes only when the user asks, and the report lists every code
  change you made during the run.
- **True to the code.** Each model step and each journey step points to code
  a reviewer can open, with the repo's own names. One indivisible step in the
  code is one step in the check. Take properties from what the repo already
  promises: its tests, docs, and written rules.
- **Base judges the change.** A product change is judged by the verify skill
  as it is on the base branch. Edits to a check ship in their own change,
  apart from any product fix.
- **Honest scope.** Each check states its bounds, its assumptions, and what
  it leaves out. A pass covers that scope only.
- **Tight rerun.** One command, a pinned tool version, a run short enough
  for every relevant change.
- **Stable.** A flaky check gets its root cause fixed, or it is deleted with
  the reason written in the skill. Retries, sleeps, and skips stay out.
- **Synced at.** Each check records the files it covers and the commit at
  which it last matched the code. Move that commit only after a pass with a
  fresh red-first proof against it.
- **Secrets by name.** Credentials and seed users are referenced by env var
  or file name, never pasted as values.
- **Evidence survives.** Cleanup stops only what the run started and keeps
  every proof file at a location the skill names.

Fixes to one check stop after three rounds of fix and rerun; then hand the
state to the user.

## Write

1. **Locate.** Use the project skills directory the repo's agent guide
   names; else the active harness's directory: `.claude/skills/` for Claude
   Code, `.agents/skills/` for Codex. Target `<skills>/verify-<area>/`.
2. **Pick the kind** from the question table. If the ask fits both, ask the
   user with a recommendation.
3. **Read the repo.** Answer from code and docs before asking the user:
   - App kind: the surface a user touches; how it starts locally, its ports,
     env, seed data, and auth; existing drivers (Playwright, simulators,
     CLI harnesses, HTTP); what evidence it can capture; whether two
     instances can run side by side.
   - Model kind: the promise where a break harms users and tests rarely
     reach the case, the code that keeps it, and the events that interleave.
   Ask only what the repo cannot show, one question at a time with a
   recommendation.
4. **Make it run.** When the checkout does not build or start, fix setup
   only (env, dependencies, seed data) and report any product-code fault.
   When it still cannot run here, write the skill as a **draft**: mark it
   unverified, leave synced-at unset, and list the proof steps still owed.
5. **Write** the [generated skill](#generated-skill). For the model kind,
   load everystate's `formal-verification` skill to write and run the spec
   first, and keep the spec files under `model/` unless the repo has a
   place for them.
6. **Prove it.** Follow the generated skill once, as the next agent would.
   A draft skips this step.
   - App: on a scratch change that breaks the feature, the check goes red.
     Revert the scratch change; the check returns to green or to the
     findings you report. Then run its cleanup and confirm the evidence is
     still there.
   - Model: the broken config exits with its property's violation code; the
     real config passes or gives the findings you report.
7. **Report**: path, kind, what is proven, bounds, findings, the red-first
   proof, and what stays unverified. A draft says so first, with its owed
   steps.

## Update

1. **Find the checks.** Read each `verify-*` skill, or the one the user
   named. Collect per check: property or features, covered code, bounds,
   command, synced-at commit.
2. **Run as is.** Record each result before changing anything.
3. **Read every change to covered code** since synced-at, renames and moves
   included, plus new code that reaches the guarded state or a new
   user-facing surface. When synced-at is unset or unreachable, read all
   covered code. Classify and act on each change:
   - **no effect**, checked against the check, not the commit message: keep
     the check;
   - **shape changed**: change the check to describe the code again;
   - **promise changed**, with evidence in the change (tests, docs, commit
     message): change the property or journey and cite the evidence;
   - **promise may be broken**, with no evidence of intent: leave the check
     as is and let the rerun decide.
4. **Update from the code**, before you rerun: the edits from step 3, new
   coverage for new surfaces, and removal of steps, features, and checks
   whose code is gone. Keep bounds unless the change makes them wrong.
5. **Rerun and judge.** A pass gets a fresh red-first proof, then synced-at
   moves. A failure is judged against the real code:
   - Model: replay the counterexample step by step. A step the code cannot
     take is a model bug to fix; otherwise it is a code bug.
   - App: a selector, route, or command the code no longer has is a check
     bug to fix; a missing end state is a code bug.
   A code bug leaves synced-at where it was.
6. **Report** one row per check, with the commits read and the red-first
   proof:
   - **in sync**: no change needed, rerun passed;
   - **updated**: the check changed and passes;
   - **bug**: the code breaks the promise;
   - **blocked**: the check cannot run here, with the steps still owed.

## Generated skill

`SKILL.md`, with frontmatter `name: verify-<area>` and a `description` that
names the area, the kind, and the changes that should trigger it.

Both kinds:

- **Run**: one command with a pinned tool version, and the result that means
  pass.
- **Red**: the broken variant's command and the result that means red.
- **Covers**: files and functions, and the synced-at commit.
- **Scope**: bounds, assumptions, and what the check leaves out.

App kind adds:

- **Launch**: the command that reaches a usable state from empty data, its
  ports and how to run two instances apart, and the signal that says ready.
- **Doctor**: one read-only check that this instance is the build under test
  and has its seed data.
- **Drive**: real selectors, commands, and routes from this repo.
- **Evidence**: what to capture and the path it goes to, covering each
  user-visible result and each side effect (requests, stored data, sent
  messages).
- **Cleanup**: stop what the run started; keep the evidence.
- **Features**: `features/<feature>.md`, one file per user-facing feature,
  each with how a user reaches it, how to drive it, and the end state that
  proves it.

Model kind adds:

- **Promise**: the property and the harm, one plain sentence each.
- **Files**: the spec, its config, and the broken config.
- **Exit codes**: everystate exits 0 on pass, 12 on a violated invariant,
  and 13 on a violated liveness property. Red means the code for the
  property under test; any other code is a broken run.
- **Conform** (optional): where the app logs a trace for `everystate conform`
  and the command that checks it.

Both kinds end with:

- **On red**: judge with this skill as it is on the base branch, report the
  finding in the code's words, and keep the check as strong as it is.
- **Upkeep**: a change to covered code means re-running `sync-verify-skill`
  in Update mode.
