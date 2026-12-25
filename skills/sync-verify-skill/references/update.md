# Update a verify skill

Follow [Rules](../SKILL.md#rules) throughout.

Steps 1 to 3 are the read pass: start it for every check together, one
subagent per check when the harness has them. Within a check, start the
step 2 run beside the step 3 reading. Runs that share an app instance, port,
or seed data take turns. Steps 4 and 5 are the write pass: the lead agent
takes one check at a time, because edits and scratch breaks share one
checkout.

1. **Find the checks and gaps.** Read each `verify-*` skill, or the one the user named.
   Independently trace current promises from entrypoints through deployment,
   dependency calls, persistence and recovery. Compare that list with the
   checks. Include incidents, new callers, configuration and dependencies
   outside the old file list. Record a row even for a missing check.
   Collect per check: property or features, covered code, bounds, command, and
   `synced-at` commit.
2. **Run as is.** Record each result before editing anything.
3. **Read every change to covered code** since `synced-at`, including renames,
   moves, new code reaching the guarded state, and new user-facing surfaces.
   When `synced-at` is unset or unreachable, read all covered code. Classify
   and act on each change:
   - **no effect** (verified against the check itself): keep the check;
   - **shape changed:** update the check to match the code;
   - **promise changed** (with evidence in tests, docs, or commit message):
     update the property or journey and cite the evidence;
   - **promise may be broken** (no evidence of intent): keep the check as is
     and let the rerun decide.
4. **Update from the code** before rerunning: apply step 3 edits, add a case
   for each incident and changed promise without one, and use the
   [parts](write.md#generated-skill) of a new skill. The [size](write.md#size)
   limits a first version only. Make the same change in the test files that
   the check runs; when this copy lacks one, owe that edit by file and line.
   Also remove steps, features, and checks whose code is gone. Keep bounds
   unless the change invalidates them.
5. **Rerun and judge.** A pass gets a fresh red-first proof, then `synced-at`
   moves. Judge any failure against the real code:
   - **Model:** replay the counterexample step by step. A step the code cannot
     take is a model bug to fix; otherwise it is a code bug.
   - **App:** a missing selector, route, or command is a check bug to fix; a
     missing end state is a code bug.
   Leave `synced-at` unchanged on a code bug.
6. **Report** one row per check and missing promise, with commits read,
   red-first proof, revision, environment, substitutions and owed checks.
   Rate local proof, deployment health and authenticated live use separately:
   - **in sync:** no change needed, rerun passed;
   - **updated:** check changed and passes;
   - **bug:** code breaks the promise;
   - **blocked:** check cannot run here. It keeps its old `synced-at` and gets
     owed steps.

Write the owed steps of all blocked checks as one plan in two passes:

1. **As-is runs of every check.** Name which ones take turns because they share
   a port or data, and which can start at once.
2. **One check at a time:** remaining edits, red-first proof, then `synced-at`.
