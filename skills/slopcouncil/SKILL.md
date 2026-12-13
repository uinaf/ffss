---
name: slopcouncil
description: "Consult multiple models across local agent harnesses (claude, codex, agy, opencode, or custom CLIs configured in slopcouncil.yaml) in parallel on an idea, plan, research question, or review."
disable-model-invocation: true
---

# Slopcouncil

Convene independent models across local agent harnesses on one topic, verify
their claims against real evidence, and synthesize consensus and dissent.

## Steps

1. **Interview the roster.**
   Read `$XDG_CONFIG_HOME/ffss/slopcouncil.yaml` (else
   `~/.config/ffss/slopcouncil.yaml`) if present for saved `roster:` and any
   custom `harnesses:` definitions, then probe built-in and configured CLIs, including
   the Rune bundle, and their live models ([harnesses.md](references/harnesses.md)).
   - If the user already named exact seats (harness, model, optional effort),
     confirm those CLIs exist and proceed. Report any missing or unavailable
     seat as a blocker; never substitute silently.
   - Otherwise, interview the user via the harness's interactive question tool
     when available (falling back to a concise numbered prompt otherwise):
     - **Saved roster present:** validate every saved seat against installed
       CLIs and live model lists, flagging any missing CLI or stale slug. Let
       the user confirm the saved roster in one step or customize seats for
       this run.
     - **No saved roster:** propose one default seat per available harness and
       ask which harnesses, models, and reasoning effort to invite.
   - When the user picks a new or changed roster, offer to save it back to
     `$XDG_CONFIG_HOME/ffss/slopcouncil.yaml` (format in
     [harnesses.md](references/harnesses.md)).
2. **Frame a neutral brief.**
   Validate every referenced file, git ref, or diff before spawning so bad
   targets fail up front. Write one shared brief file (for example under
   `/tmp/slopcouncil-<slug>/brief.md`) containing:
   - The question, plan, research topic, or exact git diff command and base.
   - For OpenCode or any seat without checkout access, include the relevant
     diff and source excerpts in the brief. Check [seat access](references/harnesses.md)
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
   Launch every chosen seat concurrently in headless read-only mode using
   [harnesses.md](references/harnesses.md), writing each seat's output to its
   own scratch file. Every seat sends the brief and any files it reads to its
   provider under the user's login.

   Check both exit code and stdout on completion: some CLIs exit `0` on auth,
   quota, or API errors. Treat a failed, timed-out, or signed-out seat as a
   dropout: proceed with the surviving seats and record the exact error.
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
