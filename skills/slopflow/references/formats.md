# Board, interview, and ledger

## Board

Generated from the issue tree. Each lane is `working`, `waiting on the user`,
`stopped`, or `stalled` (no commit, report, or stage change for 2 hours). Lead
with one flow line; WIP counts lanes with unproven work, capped at what the
user can review:

`WIP 2/3 · landed, not live: #14 40m · oldest in flight 2h · last proven 35m ago`

For an [artifact](artifact.md), refresh its board and decisions from one
snapshot. Export GitHub to a scratch file, reconcile local IDs and links,
then update `board.json` and show `#board`:

```bash
go run <this skill's dir>/scripts/board/main.go github [-cap <N>] [-stall 2h] <owner/repo> <root issue> <snapshot.json>
```

For other trackers, use the [board contract](../scripts/board/main.go).
For a standalone static snapshot, use `render <board.json> <out.html>`.
For text-only reports, use a Markdown table with one row per issue
(lane, issue, status, change request, head, proof, unverified).
Beside an HTML board, list each lane's head, proof, and what stays unverified.

## Interview

In conversation, ask one decision at a time with options and a
recommendation. Keep all open choices visible in the artifact.

For four or more decisions, show the artifact's `#decisions` tab. Without
an artifact, use the board script's `decide` command for one script-free
page. Include each question, options, recommendation and a copyable reply.
Ask for one reply and record each answer in the plan or on its issue.

## Ledger

The epic issue. Each lane keeps a `## Lane <name>` checklist, one line per
issue, updated in place, with stage (`landed`, `deployed`, `proven`, or
`waived` when nothing deploys) and evidence:

```markdown
- [x] #12 proven: smoke 4411 passes in production
- [ ] #14 landed: #20 merged, promote pending
- [ ] #31 needs-user: conflict banner or silent merge?
```
