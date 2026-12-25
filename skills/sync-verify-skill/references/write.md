# Write a verify skill

Follow [Rules](../SKILL.md#rules) throughout.

## Steps

1. **Locate.** Use the project skills directory the repo's agent guide names;
   else the active harness's directory (`.claude/skills/` for Claude Code,
   `.agents/skills/` for Codex). Target `<skills>/verify-<area>/`.
2. **Pick the kind** from [SKILL.md](../SKILL.md). Pair both when the
   end state depends on event order.
3. **Read the repo.** Answer from code and docs before asking the user:
   - **App:** the main journey; local start command, ports, env, seed data, and
     auth; existing drivers (Playwright, simulators, CLI harnesses, HTTP).
   - **App that calls another service:** also trace identity, configuration, the
     external protocol, persistence and recovery, and compare each with the
     harness.
   - **Model:** the promise where a break harms users and tests rarely reach
     the case, the code keeping it, and the events that interleave.
   Ask only what the repo cannot show, one question at a time with a
   recommendation.
4. **Make it run.** When the checkout fails to build or start, fix setup only
   (env, dependencies, seed data) and report any product-code fault. When it
   still cannot run here, write the skill as a **draft**: mark it unverified,
   leave `synced-at` unset, and list the owed proof steps.
5. **Write** the generated skill below. For the model kind, write and run the
   check first:
   - **Tear:** follow `tear skill`. Keep the test beside the project's tests.
   - **everystate:** load its `formal-verification` skill. Store spec files
     under `model/` unless the repo has a place for them.
   - **Another tool:** follow the project's setup and the tool's own guide.
6. **Prove it.** Follow the generated skill once, as the next agent would. A
   draft skips this step.
   - **App:** confirm a scratch break turns the check red, revert the scratch
     edit, confirm green or record findings, then run cleanup and confirm
     evidence survives.
   - **Model (Tear):** plant a bug in scratch and confirm the test fails on the
     promised invariant. Replay its token, revert, and confirm it passes.
   - **Model (everystate):** confirm the broken config exits with its property's
     violation code, and the real config passes or yields findings to report.
   - **Model (another tool):** plant a bug in the code or the model, confirm the
     tool reports the promised property, revert, and confirm it passes.
7. **Point to it.** When the repo's agent guide says how to prove a change, name
   the new skill there.
8. **Report:** path, kind, what is proven, bounds, findings, the red-first
   proof, and what stays unverified. A draft says so first, with its owed
   steps.

## Size

The first version proves one journey, or one promise for a model, and stops
there.

- One script of at most 150 lines, and a `SKILL.md` that fits one screen, about
  60 lines.
- Use the driver the repo has. Without one, use what the platform ships, and ask
  before adding a dependency.
- When it needs more, cut cases first. Name what you left out under
  **Scope**.

Later cases come from incidents and changes, in [Update](update.md) mode.

## Generated skill

`SKILL.md` with frontmatter `name: verify-<area>` and a `description` naming
the area, the kind, and the changes that trigger it.

### Both kinds

- **Run:** one command with a pinned tool version and the pass result.
- **Red:** broken variant command and the expected red result.
- **Covers:** files, functions, and `synced-at` commit.
- **Scope:** what a pass covers, what is substituted, and one line for each
  critical boundary left untested.

### App kind adds

The script does all four, and the skill gives each one line:

- **Launch:** the repo's own start and seed commands, with data of its own. Pick
  another port only when the app reads one. Wait for the ready signal.
- **Drive:** the repo's driver as installed, with its real selectors, commands,
  and routes.
- **Evidence:** the visible result and its side effect, such as stored data,
  kept out of Git.
- **Cleanup:** stop what the run started; keep evidence.

Add a part below only when the repo meets its condition:

| Part | When |
| --- | --- |
| **Doctor:** one read-only check of the build under test and its seed data | a run can hit a wrong build or stale data |
| **Features:** `features/<feature>.md` with how to reach it, drive it, and its proving end state | the skill covers more than three journeys |
| **Integration:** realistic responses, delays, cancellation and missing acknowledgements; durable effects and their count after a restart | the app calls another service, or an incident happened at such a boundary |
| **After deployment:** an authenticated journey on the deployed revision, with a dedicated identity, bounded cost, a fresh marker, and a stop on ambiguity; a paid action runs once | a critical integration is deployed |

### Model kind adds

- **Promise:** the property and the harm, one plain sentence each.
- **Files:** for Tear, the test, the planted bug as a recorded patch, and the
  replay command. For everystate, the spec, config, and broken config. For
  another tool, the check, its broken variant and how to rerun a failure.
- **Results:** how the tool reports a pass, each kind of violation and a broken
  run. Red means the violation of the property under test. everystate exits
  `12` on a violated invariant and `13` on a violated liveness property. Exit
  `0` is a pass only with the expected number of distinct states, so record
  that number: a config without `INIT` and `NEXT` checks 0 states and exits
  `0`. Any other code is a broken run.
- **Conform** (optional): trace log location and the `everystate conform`
  command.
- **Bridge to code:** name the concrete test or journey for each critical
  transition. Cover interrupted and duplicate delivery, delayed evidence and
  recovery when relevant. Report assumptions the real runtime must satisfy.

### Ending sections (both kinds)

- **On red:** apply the base-branch check, report the finding in the code's
  words, and keep the check at full strength.
- **Upkeep:** changes to covered code require running `sync-verify-skill` in
  Update mode.
