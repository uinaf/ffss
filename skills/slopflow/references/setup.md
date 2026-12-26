# Groom, kickoff, and dispatch

## Groom

1. Read every open issue in the repository.
2. Propose closes: fixed, obsolete, duplicate, nitpick, or vague, with a
   one-line reason each. Of an overlap, keep the clearest issue.
3. Map every remaining issue to one epic. Group by feature or root cause so
   one lane builds and proves every surface of a fix. An epic holds issues
   from its own repository. An issue whose fix is in another repository stays
   in an epic here, blocked by the issue there.
4. Show the epic map as a [Board](formats.md#board), settle closes and open
   questions by [Interview](formats.md#interview), and apply them on the
   user's OK: one root issue, each epic its sub-issue, each issue a sub-issue
   of its epic.

## Kickoff

Before dispatch, reuse the artifact to agree on the system's behavior
and how its parts fit together. Without an artifact, show the design
directly. Show the main flow, each module with its owning lane, and the
functions and types that cross between lanes.
Include a state diagram for each lifecycle the epics touch.

Use the simplest form that makes the design clear. A short walkthrough
may suffice. A CLI session, API request and response, or interactive
prototype can help settle open choices. Link the agreed design from each
affected epic and lane brief.

Ask the merge rule once: whether lanes merge clear change requests themselves
or hold them for the user, and which repositories differ.

## Dispatch

Split lanes so no two own the same file. A file two epics need goes to one
lane; the other takes its change through the coordinator or waits on that
lane's merge. Run each lane in its own git worktree and agent session using
the harness's subagent or session primitive.

A brief carries, in order:

1. **Goal:** the agreed design, epic, issues in order, owned files and
   issues to leave alone.
2. **Authority:** branches, change requests, and merges in the repository
   under the merge rule from [Kickoff](#kickoff).
3. **Hosts:** where builds run and the [Host limits](#host-limits).
4. **Proof:** the check that shows each issue done, run on real input. The
   lane keeps its regression test in the change, fixes its own findings,
   deletes its scratch, and lists what it did not check.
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
   design choice, then take the next independent issue.

## Host limits

These numbers are starting points, and each brief says so: tune against live
load and record a change that sticks.

- A load ceiling per build host; check load before each heavy run.
- A device or emulator count per lane per host.
- One lock for what only one lane can use at a time, such as sign-ins on a
  shared test account: a lane takes it, acts and releases it. Build load needs
  no lock, only the ceiling.
- Worktrees, branches, simulators, emulators, and scratch carry the lane
  prefix; a lane touches only its own.
