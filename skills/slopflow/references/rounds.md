# Plan in rounds

For work that spans several epics or will run unattended. Keep the spec in
the project [artifact](artifact.md), or in the design home the project
already uses.

## A round

1. **Grill** the user on the open decisions, as in
   [grilling](../../grilling/SKILL.md). When a throwaway test settles a
   question sooner than a discussion, run it in a disposable sandbox first.
2. **Write** each settled decision into the spec with its reason. List each
   open question with a proposed answer.
3. **Attack** the spec with [slopcouncil](../../slopcouncil/SKILL.md). Fix
   each finding or reject it with evidence.

Repeat until a round changes no decision. After three rounds, show the user
what still moves and ask what to cut. Every plan gets at least one attack
before the run starts, even when time is short: a wrong decision costs most
once nobody is watching.

## Before filing

The user confirms these in one reply:

- **Finish line:** results a stranger could check, and what is out of scope.
- **Fallback:** for each risky bet, the observation that ends it and what
  replaces it.
- **Limits:** merge rule, spend, hosts, and what only the user may do.

The first epic is the lab, and it blocks every feature epic. One local command
runs the product, and at least one harness of each kind uses it:

- **Verification** breaks the product on purpose. Done when it has caught a
  planted bug.
- **Benchmark** measures fixed workloads against a saved baseline. Done when
  it has failed on a planted regression.

The spec lists the further harnesses the risks call for and the epic that
adds each one. Each feature epic names the check and the workload it adds.

Then [Groom](setup.md#groom) the epics and [Kick off](setup.md#kickoff).

## Unattended run

Start it when the user says so. The goal text links the root issue and
restates the finish line and limits. State lives in the issue tree, so a
fresh session can resume from the link.

Copy these rules into the root issue. The run follows what it can read there:

- **A fallback's observation appears:** take the fallback and record the
  evidence on the issue. For a failed assumption nobody planned for, follow
  [Design reset](../SKILL.md#hold).
- **An epic is ready to close:** give the council its diff and the spec. Ask
  whether the work still matches the plan and what can be deleted. Settle both
  answers before the next epic starts.
- **Only the user can unblock an issue:** label it `needs-user` with one
  question and take the next independent issue. Stop when none is left.
