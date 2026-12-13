---
name: slopcouncil
description: "Compare independent model reviews or research via native subagents or CLIs."
disable-model-invocation: true
---

# Slopcouncil

Convene independent models on one topic, verify
their claims against real evidence, and synthesize consensus and dissent.

## Steps

1. **Resolve the roster.**
   Read the [saved roster and routing rules](references/harnesses.md#config).
   Check the host's live model list and subagent capabilities first. For each
   seat, honor a required harness or try its preferred route first. By default,
   use a fresh native subagent with the exact model and effort, then a
   matching read-only CLI if native dispatch is unavailable. Verify
   provider IDs and variants; never silently substitute a model or effort.
   - If the user named exact seats, proceed once all resolve. Report a missing
     seat before launch and ask how to handle it.
   - Otherwise show the saved roster or propose distinct available models.
     Show each model, effort, actual provider and route, including unavailable
     seats. Ask for confirmation or changes in one interactive question
     (or a numbered prompt). Offer to save a new or changed roster.
2. **Frame a neutral brief.**
   Validate every referenced file, git ref, or diff before spawning so bad
   targets fail up front. Write one shared brief file (for example under
   `/tmp/slopcouncil-<slug>/brief.md`) containing:
   - The question, plan, research topic, or exact git diff command and base.
   - For any seat without checkout access, include the relevant
     diff and source excerpts in the brief. Check [seat access](references/harnesses.md#native-subagents)
     before launch. A command alone gives these seats nothing to inspect.
   - Objective, constraints, and non-goals, stated neutrally without your own
     conclusion or preferred answer.
   - Seat rules: read-only, edit no files, spawn no nested subagents, cite
     concrete file/line or primary-source evidence, and report every suspected
     issue or tradeoff regardless of severity (leave filtering to the host).
     For code or PR reviews, ask seats to compare changed verification
     (tests, thresholds, checks, skips, suppressions) against the base.

   Freeze the working tree while seats inspect the same checkout.
3. **Convene in parallel.**
   Launch all seats concurrently with the same brief and read-only scope.
   Keep each native reply in its own session and each [CLI](references/harnesses.md#detection)
   response in its own scratch file. Each provider receives the brief and
   any files its seat reads under the user's login.

   Check the actual seat, completion status and answer. A successful spawn
   or zero exit code alone proves nothing. Record mismatches, empty replies,
   timeouts and auth, quota or API errors as dropouts with the exact reason.
   Continue with the surviving seats.
4. **Verify and synthesize.**
   Read every surviving response and verify concrete repo or source claims
   against the real tree before endorsing them. Present one compact report
   without raw dumps:
   - **Roster:** table of seat (harness, model, effort) and status (`ok` or
     dropout reason).
   - **Consensus:** points multiple seats agree on, backed by verified
     evidence.
   - **Disagreements & unique catches:** attributed per seat so genuine
     dissent stays visible.
   - **Host take:** what you recommend accepting, rejecting (with evidence),
     or deciding next.
5. **Follow-up rounds (only when asked).**
   Default to one round. When the user asks to reconvene after edits or
   decisions, rerun the same seats with a short ledger of changes, rejections
   with evidence, and open questions. Cap follow-up rounds at 3; after the
   third, stop and reconsider the approach with the user.

## Done

Every chosen seat completed or is reported as a dropout, every endorsed claim
is verified against evidence, the working tree is untouched by council seats,
and consensus, attributed disagreements, and the host recommendation are
reported.
