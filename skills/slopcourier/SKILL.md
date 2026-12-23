---
name: slopcourier
description: "Open, update, and babysit a PR or MR until ready, then watch post-merge, direct-push, or dispatched runs. Use before any `gh pr create`, `gh pr edit`, `glab mr create`, `glab mr update`, or PR/MR title or body edit, and to ship a PR."
---

# Slopcourier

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

`git remote get-url origin` picks the forge: github.com uses `gh`, GitLab uses
`glab`. Name any other host to the user. Check auth for that host
(`GH_HOST=github.com gh auth status`, `glab auth status --hostname <host>`).

## Merge

A build, fix or ship request covers merging unless scoped more narrowly.
An open, update or babysit request alone does not authorize merging.

Merge only when `ready` on the latest head and the user, repository guide, or
task authorizes merging (using the repo's merge method, e.g.
`gh pr merge --match-head-commit <sha>`). For squash merges, check the
proposed commit subject against the commit rules. Set it explicitly if the
forge default breaks the format.
A merge queue only queues the PR:
wait until it shows merged, and treat a dropped PR as `checks-failed`. Then
continue to [After merge](#after-merge). Otherwise stop at `ready`.

## After merge

- **Merged PR:** run `go run <this skill's dir>/scripts/pr-watch/main.go <number or URL>`
  once. It finds the merge commit and waits for the runs it starts:
  `runs-passed`, `no-runs`, `runs-failed`, or `timeout`.
- **Direct push or dispatched workflow:** run `pr-watch` with
  `-commit <full sha>`.
- **On failure:** read the failed job's log. If this change caused it and you
  were authorized to ship it, fix it in a follow-up PR. If production is
  broken or other people are blocked, offer the revert immediately:
  `gh pr revert <number>` (GitLab: a revert branch and `glab mr create`), or
  `git revert <sha>` where the default branch takes direct pushes (`-m 1` for
  a merge commit). Otherwise report the run link and likely cause.
- **Cleanup:** on `runs-passed` or `no-runs`, `pr-watch` prints a `cleanup:`
  line per leftover in this checkout (local branch, worktrees, remote branch,
  stale `body.md`). Remove those your task created, after checking they hold
  no uncommitted or unpushed work. Stop your background watches.
- **Report** one line: `cleanup: removed …; kept … because …`.
