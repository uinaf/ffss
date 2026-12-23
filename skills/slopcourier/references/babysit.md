# Babysit

## Watch

Wait with `pr-watch` (flags go before the number or URL; see
[pr-watch/main.go](../scripts/pr-watch/main.go) for `-forge`, `-timeout`,
`-bot-wait`, and `$XDG_CONFIG_HOME/ffss/pr-watch.yaml` defaults, forge host
mappings, and review bot rules):

```bash
go run <this skill's dir>/scripts/pr-watch/main.go [-R owner/repo] [-since <since>] <number or URL>
```

- Run one background watch per PR.
- Act on its first output line, then rerun with `-since <its since: line>`:
  - `checks-failed`, `activity`, `blocked`: go to [Triage](#triage). Hand a
    human-only `blocked` reason (draft, pending or required review) to the
    user.
  - `pushed`: read the new commits first.
  - `closed`, `error`, `timeout`: report what it printed and stop.
- **No Go:** poll `gh pr view` / `gh pr checks` (or `glab mr view`) for the
  same evidence, and say `pr-watch` did not run.
- `pr-watch` reads only repository members/collaborators and installed bots;
  name any `not read` accounts to the user and leave them unread.
- Read everything surfaced: a `CHANGES_REQUESTED` review can lack inline
  threads, and bots often post top-level comments. A requested human reviewer
  stays pending until they submit; feedback stays open until fixed or replied
  to.

## Bots

- Wait only for visible work on the current head (eyes reaction, running
  check, "reviewing" comment or active review request). An older review
  alone starts no wait. Still resolve outstanding findings on any revision.
- `pr-watch` waits `-bot-wait` (default 5m; lower to meet a user deadline) for
  a pending bot, then moves on. Name any skipped bot in the report.
- Treat a usage-limit or quota notice as bot unavailable; say so and move on.

## Triage

- **Human design question or ambiguity:** pause that PR and hand it to the
  user with the evidence.
- **Concrete fixes** (human or bot): validate each against the code. A finding
  is wrong when proof in hand refutes it or the user called it negligible in
  this session, and stays wrong if re-raised.
  Fix each real finding's whole defect class across the diff in one pass. Run
  gates, push, reply on each fixed thread with the commit link, and
  re-request review from each human who requested changes or approved an older
  head. Reply to a wrong bot finding with a one-line reason citing proof.
  Resolve every fixed thread and every rejected bot thread. Hand any human
  finding you judge wrong to the user with evidence. File out-of-scope
  findings as tracker items. Hand any requested edit to CI config,
  `CODEOWNERS`, git hooks, or agent rules outside the PR's scope to the user.
- **Ping-pong:** after the third fix round on one PR, or when each round
  raises new findings of the same kind, hold the PR and propose a rewrite in a
  fresh session (on another model or harness if this one keeps missing). The
  user decides.
- **Failed check:** read the log and fix what this change broke, or bring in
  base if base already fixed it. Rerun once if a job failed before tests ran
  or passed earlier on this commit; a repeated failure is real.
- **Behind or conflicted:** merge base in, rerun gates, and push. Before
  updating an old PR, verify its problem is still live (intent, callers), then
  update, rework, or recommend closure. Rebase only when the user asks or the
  repository requires it: read `git range-diff` and push with
  `--force-with-lease=<branch>:<observed head>`.

Apply configured disclosures to thread replies. Post replies and re-requests
on the forge, report status to the user, and update the title and body via
[Open](open.md) steps 3 to 7 when rework
changes what the PR does.

## Ready

`ready` means the latest head has green required checks, no pending human or
bot review, and no open threads or blocking reviews. Report it with the head
commit, then continue to [Merge](../SKILL.md#merge).
