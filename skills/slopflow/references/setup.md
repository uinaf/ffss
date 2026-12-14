# Groom, kickoff, and dispatch

## Groom

1. Read every open issue in the repository.
2. Propose closes: fixed, obsolete, duplicate, nitpick, or vague, with a
   one-line reason each. Of an overlap, keep the clearest issue.
3. Map every remaining issue to one epic. Group by feature or root cause so
   one lane builds and proves every surface of a fix. An epic holds issues
   from its own repository; an issue fixed elsewhere links to the issue there.
4. Show the epic map as a [Board](formats.md#board), settle closes and open
   questions by [Interview](formats.md#interview), and apply them on the
   user's OK: one root issue, each epic its sub-issue, each issue a sub-issue
   of its epic.

## Kickoff

For a novel user flow, build a disposable prototype before dispatch.
Use realistic data and let the user try the core path,
consequential choices, and failure recovery. Use interactive HTML for a UI,
a sample session for a CLI, or calling code for an SDK. Iterate until the
user accepts the flow. Link that version from each affected epic and brief.

Before the first lane starts, draw the high-level design: module boundaries
with the owning lane, and a state diagram for any stateful lifecycle the epics
touch. Get the user's agreement first; lanes start after that, and their
briefs link it.

Ask the merge rule once: whether lanes merge clear change requests themselves
or hold them for the user, and which repositories differ.

## Dispatch

Split lanes so no two own the same file. A file two epics need goes to one
lane; the other takes its change through the coordinator or waits on that
lane's merge. Run each lane in its own git worktree and agent session using
the harness's subagent or session primitive.

A brief carries, in order:

1. **Goal:** the epic, its issues in order, owned files, and issues to leave
   alone.
2. **Authority:** branches, change requests, and merges in the repository
   under the merge rule from [Kickoff](#kickoff).
3. **Hosts:** where builds run and the [Host limits](#host-limits).
4. **Proof:** what done means for each issue. The lane fixes its own findings
   and leftovers in place and deletes its scratch before reporting.
5. **Delivery:** `slopcourier` for every change request. Before merge, fix
   each AI review bot finding on the final head or reject it with evidence on
   its thread.
6. **Ledger:** assign each issue to yourself when starting it and keep the
   epic's lane checklist current. The board shows an open issue with no
   assignee, branch, or change request as queued.
7. **Report:** a [Board](formats.md#board) on completion or on a blocker only
   the user can clear.
8. **Decisions:** add the `needs-user` label and one
   [Interview](formats.md#interview) question on the issue for any unsettled
   design choice, then take the next issue.

## Host limits

Starting points: tune against live load and record a change that sticks.

- A load ceiling per build host; check load before each heavy run.
- A device or emulator count per lane per host.
- Worktrees, branches, simulators, emulators, and scratch carry the lane
  prefix; a lane touches only its own.
