# Update a verify skill

Follow [Rules](../SKILL.md#rules) throughout.

Steps 1 to 3 are the read pass: start it for every check together, one
subagent per check when the harness has them. Within a check, start the
step 2 run beside the step 3 reading. Runs that share an app instance, port,
or seed data take turns. Steps 4 and 5 are the write pass: the lead agent
takes one check at a time, because edits and scratch breaks share one
checkout.

1. **Find the checks.** Read each `verify-*` skill, or the one the user named.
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
4. **Update from the code** before rerunning: apply step 3 edits, add coverage
   for new surfaces, and remove steps, features, and checks whose code is
   gone. Keep bounds unless the change invalidates them.
5. **Rerun and judge.** A pass gets a fresh red-first proof, then `synced-at`
   moves. Judge any failure against the real code:
   - **Model:** replay the counterexample step by step. A step the code cannot
     take is a model bug to fix; otherwise it is a code bug.
   - **App:** a missing selector, route, or command is a check bug to fix; a
     missing end state is a code bug.
   Leave `synced-at` unchanged on a code bug.
6. **Report** one row per check, with commits read and the red-first proof:
   - **in sync:** no change needed, rerun passed;
   - **updated:** check changed and passes;
   - **bug:** code breaks the promise;
   - **blocked:** check cannot run here, with owed steps.
