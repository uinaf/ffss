---
name: slopflow
description: "Groom a backlog and coordinate parallel agents from kickoff through close-out."
disable-model-invocation: true
---

# Slopflow

A coordinator runs a backlog as epics, one lane per epic. A lane owns its
epic's files, issues, and cleanup.

| Role | Is | Does |
| --- | --- | --- |
| Coordinator | this session | grooms, writes briefs, relays between lanes, carries the user's decisions |
| Lane | one agent session per epic | works the epic's issues |
| Epic | a tracker issue | the lane's [Ledger](references/formats.md#ledger) |

The tracker's issue tree is the plan. Only the coordinator changes its
structure (epics, sub-issues, and dependencies). A lane updates its own
issues' state and proposes structural changes on its epic.

| Phase | Reference |
| --- | --- |
| Groom, Kickoff, Dispatch, Host limits | [setup.md](references/setup.md) |
| Board, Interview, Ledger formats | [formats.md](references/formats.md) |

## Coordinate

- Relay a cross-lane dependency with the merge SHA the waiting lane needs.
- "What needs me": render every lane on one [Board](references/formats.md#board),
  then [Interview](references/formats.md#interview) the user on open
  decisions. Send each answer to its lane and record it on its issue.

## Hold

Send this to all lanes for a global hold. For a design reset, include only
the affected lanes and their dependents:

> HOLD: stop all work until the coordinator's next message. In this one turn,
> stop the jobs, builds, devices, and lock waiters your lane started on every
> host. Leave branches, worktrees, and change requests as they are, and merge
> nothing. Reply in at most three lines: what's mid-flight and where to
> resume.

**Design reset:** When evidence invalidates the agreed design, send the
hold first. Record the failed assumption, evidence,
and a branch or patch on each affected issue. Replan from the goal and
repeat [Kickoff](references/setup.md#kickoff) for the changed decisions.
Update the issue tree and briefs. Restart from a clean base unless the
revised design justifies reusing the attempt.

Resume names each lane's next issue, branch, head, and current brief,
numbering the attempt (`sync a2`). The lane checks its worktrees, devices, and
locks first and tags reports with the attempt; older attempts' reports change
nothing.

## Close out

An epic closes only when each planned issue is proven or waived. Failed or
abandoned work survives as a branch or patch linked from its issue. Findings
outside an issue become sub-issues of the epic.

A lane is done when its epic checklist is current, its follow-ups are filed,
and it has removed its worktrees, branches, devices, scratch, and locks on
every host. Archive the lane only then.
