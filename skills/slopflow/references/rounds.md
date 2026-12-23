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
- **Limits:** merge rule, spend, hosts, council seats, and what only the user
  may do.

The first epic is the lab, and it blocks every feature epic. One local command
runs the product, and at least one harness of each kind uses it:

- **Verification** breaks the product on purpose. Done when it has caught a
  planted bug.
- **Benchmark** measures fixed workloads against a saved baseline. Done when
  it has failed on a planted regression.

The spec lists the further harnesses the risks call for and the epic that
adds each one. Each feature epic names the check and the workload it adds.

Then [Groom](setup.md#groom) the epics, mark each feature epic as blocked by
the lab in the tracker, and [Kick off](setup.md#kickoff).

## Unattended run

Start it when the user says so. The goal text links the root issue and
restates the finish line and limits. State lives in the issue tree, so a
fresh session can resume from the link.

The run follows what it can read in the root issue. Write the confirmed finish
line, fallbacks and limits there, link the spec, then paste these rules:

> - **Order:** the lab epic closes before any feature epic starts.
> - **Epic close:** give the council seats the epic's diff and the spec. Ask
>   two questions: does the work still match the plan, and what can we delete?
>   Settle both answers before the next epic starts. Record a missing seat and
>   continue with the others. If none answers, ask a fresh session.
> - **Fallback:** when a listed observation appears, take its fallback and
>   record the evidence on the issue.
> - **Failed assumption without a fallback:** stop each epic that depends on
>   it. Record the assumption and the evidence there, and treat that epic as
>   blocked on the user.
> - **Blocked on the user:** label the issue or epic `needs-user`, ask one
>   question in a comment and take the next independent issue. Stop when none
>   is left.
