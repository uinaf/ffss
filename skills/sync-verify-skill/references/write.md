# Write a verify skill

Follow [Rules](../SKILL.md#rules) throughout.

## Steps

1. **Locate.** Use the project skills directory the repo's agent guide names;
   else the active harness's directory (`.claude/skills/` for Claude Code,
   `.agents/skills/` for Codex). Target `<skills>/verify-<area>/`.
2. **Pick the kind** from the question table in [SKILL.md](../SKILL.md). If
   the ask fits both, ask the user with a recommendation.
3. **Read the repo.** Answer from code and docs before asking the user:
   - **App:** the user-facing surface; local start command, ports, env, seed
     data, and auth; existing drivers (Playwright, simulators, CLI harnesses,
     HTTP); capturable evidence; whether two instances can run side by side.
   - **Model:** the promise where a break harms users and tests rarely reach
     the case, the code keeping it, and the events that interleave.
   Ask only what the repo cannot show, one question at a time with a
   recommendation.
4. **Make it run.** When the checkout fails to build or start, fix setup only
   (env, dependencies, seed data) and report any product-code fault. When it
   still cannot run here, write the skill as a **draft**: mark it unverified,
   leave `synced-at` unset, and list the owed proof steps.
5. **Write** the generated skill below. For the model kind, load everystate's
   `formal-verification` skill to write and run the spec first, and store spec
   files under `model/` unless the repo has a place for them.
6. **Prove it.** Follow the generated skill once, as the next agent would. A
   draft skips this step.
   - **App:** confirm a scratch break turns the check red, revert the scratch
     edit, confirm green or record findings, then run cleanup and confirm
     evidence survives.
   - **Model:** confirm the broken config exits with its property's violation
     code, and the real config passes or yields findings to report.
7. **Report:** path, kind, what is proven, bounds, findings, the red-first
   proof, and what stays unverified. A draft says so first, with its owed
   steps.

## Generated skill

`SKILL.md` with frontmatter `name: verify-<area>` and a `description` naming
the area, the kind, and the changes that trigger it.

### Both kinds

- **Run:** one command with a pinned tool version and the pass result.
- **Red:** broken variant command and the expected red result.
- **Covers:** files, functions, and `synced-at` commit.
- **Scope:** bounds, assumptions, and exclusions.

### App kind adds

- **Launch:** command reaching a usable state from empty data, ports and
  side-by-side isolation, and the ready signal.
- **Doctor:** one read-only check confirming the build under test and its seed
  data.
- **Drive:** real selectors, commands, and routes from this repo.
- **Evidence:** what to capture and where, covering each user-visible result
  and side effect (requests, stored data, sent messages).
- **Cleanup:** stop what the run started; keep evidence.
- **Features:** `features/<feature>.md`, one file per user-facing feature,
  with how a user reaches it, how to drive it, and the proving end state.

### Model kind adds

- **Promise:** the property and the harm, one plain sentence each.
- **Files:** spec, config, and broken config.
- **Exit codes:** everystate exits `0` on pass, `12` on a violated invariant,
  and `13` on a violated liveness property. Red means the code for the
  property under test; any other code is a broken run.
- **Conform** (optional): trace log location and the `everystate conform`
  command.

### Ending sections (both kinds)

- **On red:** apply the base-branch check, report the finding in the code's
  words, and keep the check at full strength.
- **Upkeep:** changes to covered code require running `sync-verify-skill` in
  Update mode.
