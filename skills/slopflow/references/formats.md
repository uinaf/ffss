# Board, interview, and ledger

## Board

Generated from the issue tree. Each lane is `working`, `waiting on the user`,
`stopped`, or `stalled` (no commit, report, or stage change for 2 hours). Lead
with one flow line; WIP counts lanes with unproven work, capped at what the
user can review:

`WIP 2/3 · landed, not live: #14 40m · oldest in flight 2h · last proven 35m ago`

An [artifact](artifact.md) links to filed work and the board. It keeps no
status of its own.
To export a GitHub snapshot:

```bash
go run <this skill's dir>/scripts/board/main.go github [-cap <N>] [-stall 2h] <owner/repo> <root issue> <snapshot.json>
```

For other trackers, run `go doc` in this skill's `scripts/board/` to print the
JSON contract.
For a standalone static snapshot, use `render <board.json> <out.html>`.
For text-only reports, use a Markdown table with one row per issue
(lane, issue, status, change request, head, proof, unverified).
Beside an HTML board, list each lane's head, proof, and what stays unverified.

## Interview

Every question has options and a recommendation. Count the open decisions; an
OK on what you propose, such as an epic map, isn't one.

- **Up to three:** ask only the most important one and name what comes next.
  Keep all open choices visible in the artifact.
- **Four or more:** group them in the artifact, with a copyable reply. Without
  an artifact, use the board script's `decide` command for one script-free
  page. Ask for one reply.

Below the questions, say where each answer goes: on its issue, and to the lane
that owns it. Without an issue, it goes in the plan. Record it there.

## Ledger

The epic issue. Each lane keeps a `## Lane <name>` checklist, one line per
issue, updated in place, with stage (`landed`, `deployed`, `proven`, or
`waived` when nothing deploys) and evidence:

```markdown
- [x] #12 proven: smoke 4411 passes in production
- [ ] #14 landed: #20 merged, promote pending
- [ ] #31 needs-user: conflict banner or silent merge?
```
