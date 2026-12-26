---
name: slopcourier
description: "Everything about a pull request (PR, MR): open it, write or tighten its title or description, answer review or CI feedback, merge it, and watch runs after a merge, push or dispatch. Load before the first step, even for \"just merge it\" or when you only write the commands."
---

# Slopcourier

First find the host: from the PR link you got, else from
`git remote get-url origin`. GitHub, Enterprise included, uses `gh`. GitLab uses
`glab`. On any other host, stop: report that host as unsupported, leave the
branch as it is, and give no commands for another CLI or API. Then check auth
with `gh auth status --hostname <host>` or `glab auth status --hostname <host>`.

Three lanes. Start where the request starts, stop where it stops:

| Request | Lanes |
|---|---|
| open, update, or ship a PR | [Open](references/open.md), [Babysit](references/babysit.md) until `ready`, [Merge](#merge) when authorized, [After merge](#after-merge) |
| review or CI feedback on an open PR | [Babysit](references/babysit.md) |
| a merged PR, direct push, or dispatched workflow | [After merge](#after-merge) |

Every PR or MR create or edit runs [Open](references/open.md) steps 3 to 7,
even when another skill or harness asked for the PR. Visual aids follow
[visual-evidence.md](references/visual-evidence.md), including when posting
media in issue and review comments. Verify the published embeds after upload.

## Merge

A build, fix or ship request covers merging unless scoped more narrowly.
An open, update or babysit request alone does not authorize merging.

Merge only when `ready` on the latest head and the user, repository guide, or
task authorizes merging (using the repo's merge method, e.g.
`gh pr merge --match-head-commit <sha>`). For squash merges, check the
proposed commit subject against the commit rules. Set it explicitly if the
forge default breaks the format.
A merge queue only queues the PR:
wait until it shows merged, and treat a dropped PR as a failed check. Then
continue to [After merge](#after-merge). Otherwise stop at `ready`.

## After merge

- **Merged PR:** run `git ship watch <url> --json`. It finds the merge commit
  and waits for the runs it starts: `runs_passed`, `no_runs_observed`,
  `runs_failed` or `timeout`.
- **Direct push or dispatched workflow:** pass it the commit URL.
- **Without git-ship:** find the runs with `gh run list --commit <full sha>` and
  wait with `gh run watch <id> --exit-status`. On GitLab, use
  `glab ci list --sha <full sha>`. Look again a minute after they finish, in
  case they started more.
- **On failure:** read the failed job's log. If this change caused it and you
  were authorized to ship it, fix it in a follow-up PR. Report the run link and
  likely cause. If production is broken or other people are blocked, report at
  once and give the exact revert command. Run it only on the user's yes:
  `gh pr revert <number>` (GitLab: a revert branch and `glab mr create`), or
  `git revert <sha>` where the default branch takes direct pushes (`-m 1` for
  a merge commit).
- **Cleanup:** once runs pass or none start, look for leftovers: local branch,
  worktrees, remote branch and a stale `body.md`. git-ship lists all but the
  last in `leftovers`. Remove those your task created, after checking they hold
  no uncommitted or unpushed work. Stop your background watches.
- **Report** the merge commit, how its runs ended, and one line for everything
  you removed or stopped: `cleanup: removed …; kept … because …`.
