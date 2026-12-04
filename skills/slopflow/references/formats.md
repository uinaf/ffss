# Board, interview, and ledger

## Board

Generated from the issue tree. Each lane is `working`, `waiting on the user`,
`stopped`, or `stalled` (no commit, report, or stage change for 2 hours). Lead
with one flow line; WIP counts lanes with unproven work, capped at what the
user can review:

`WIP 2/3 · landed, not live: #14 40m · oldest in flight 2h · last proven 35m ago`

Where the harness renders HTML, draw the tree and show the page:

```bash
go run <this skill's dir>/scripts/board/main.go github [-cap <N>] [-stall 2h] <owner/repo> <root issue> <out.html>
```

For another tracker, write the board JSON in the
[contract](../scripts/board/main.go) and pass it to
`render <board.json> <out.html>`. Elsewhere, use a Markdown table with one row
per issue (lane, issue, status, change request, head, proof, unverified).
Beside an HTML board, list each lane's head, proof, and what stays unverified.

## Interview

One question at a time: the decision, its options, and a recommendation. Ask
the first now and hold the rest until answered, even in a written deliverable.

Four or more open decisions go on one script-free HTML page via the board
script's `decide` subcommand (one card per decision with options,
recommendation, and a copyable answer block). Ask for one reply, noting each
answer goes on its issue.

## Ledger

The epic issue. Each lane keeps a `## Lane <name>` checklist, one line per
issue, updated in place, with stage (`landed`, `deployed`, `proven`, or
`waived` when nothing deploys) and evidence:

```markdown
- [x] #12 proven: smoke 4411 passes in production
- [ ] #14 landed: #20 merged, promote pending
- [ ] #31 needs-user: conflict banner or silent merge?
```
