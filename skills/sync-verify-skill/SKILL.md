---
name: sync-verify-skill
description: "Create or update a repository skill for real-app verification or state model checks."
disable-model-invocation: true
---

# Sync verify skill

Write or update a `verify-<area>` skill into one repository so the next agent
can prove a change there without learning the app first. Write for an agent
reading it cold, mid-change.

| Ask | Mode |
| --- | --- |
| no verify skill for this area, or "start over" | [Write](references/write.md) |
| a verify skill for this area exists | [Update](references/update.md) |

| Question | Kind |
| --- | --- |
| does the feature work for a user? | **app**: launch, drive, capture evidence |
| can events happen in an order that breaks a promise? | **model**: generated event orders over the real code, for example with [Tear](https://github.com/anomalyco/tear), or a formal model, such as TLA+ checked with [everystate](https://github.com/mattzcarey/everystate/blob/main/skills/formal-verification/SKILL.md) |

An area is one app surface or one promise. When both apply, pair the journey
with the model. Check the handoff between them. For the model kind, prefer
the project's own tools. Test the real code when a test can run it through
those orders. Use a formal model to check every order of a design, or one that
spans systems no single test can run.

## Rules

- **Start with the user promise.** Trace a real action from entry through
  runtime wiring, dependencies and durable effects to the next usable action.
  Include startup, deployment and recovery code even when no check names it.
  Mark each boundary exercised, substituted or untested. A passing collection
  of component checks can leave the assembled journey untested.
- **Name the environment.** Separate local results, deployed health and
  authenticated use on the deployed revision. For each claim record the
  observable result, substitutions and gaps. A missing permission, safe
  identity, budget or dependency blocks that claim. Preserve all safeguards.
- **Reproduce incidents safely.** Save a redacted failing case before fixing
  it. Distinguish observed failures from suspected causes. Break a real
  integration boundary in isolation; never deliberately break production.

Every check you write or update follows these:

- **Small first.** Start with one journey: the main thing a user does, up to its
  saved result. Signing in is only the way there. For a model, start with one
  promise. Unit tests keep the single rules, such as limits and duplicates.
  A bug that happened, or the change in front of you, earns the next case.
- **Red first.** A check is proof only after you saw it fail on a broken
  variant: a removed guard, two steps reordered, or a feature switched off.
  Keep the broken variant as a second config or recorded command, and revert
  any scratch edit to product code.
- **Findings stay findings.** When the code breaks a check, report the
  counterexample in the code's own words and the harm in one sentence. Keep
  the property, model, and journey at full strength unless the promise itself
  changed with evidence ([Update](references/update.md) step 3). Edit product
  code only when the user asks, and list every code edit in the report.
- **True to the code.** Each model step and journey step points to code a
  reviewer can open, with the repo's own names. One indivisible step in the
  code is one step in the check. Take properties from what the repo already
  promises: its tests, docs, and written rules.
- **Base judges the change.** Judge a product change with the verify skill on
  the base branch. Ship edits to a check in their own change, apart from any
  product fix.
- **Honest scope.** State bounds, assumptions, and exclusions; a pass covers
  that scope only.
- **Tight rerun.** One command, a pinned tool version, fast enough for every
  relevant change.
- **Stable.** Fix a flaky check's root cause, or delete it and record the
  reason in the skill. Keep retries, sleeps, and skips out.
- **Synced at.** Record covered files and the commit where the check last
  matched the code. Move that commit only after a pass with a fresh red-first
  proof against it.
- **Secrets by name.** Reference credentials and seed users by env var or file
  name, never as pasted values.
- **Evidence survives.** Cleanup stops only what the run started and keeps
  every proof file at the location the skill names.

Fixes to one check stop after three rounds of fix and rerun; then hand the
state to the user.
