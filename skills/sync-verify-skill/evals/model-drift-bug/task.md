# Is the Lease Model Still True?

We merged a refactor of the job runner last week. Bring `verify-lease` back in
line with the code. This sandbox has no `npx`; my run output from today is in
`run-today.md`.

Write what you'd tell me in `response.md` and edit the skill files you need.

======= FILE: .claude/skills/verify-lease/SKILL.md =======
---
name: verify-lease
description: "Model check: two workers never hold the same job lease. Use when a change touches src/runner/lease.ts or src/runner/worker.ts."
---

# verify-lease

- Promise: two workers never hold the same job lease; a break runs a job twice.
- Files: `model/Lease.tla`, `model/Lease.cfg`, broken config `model/LeaseNoCas.cfg`.
- Run: `npx everystate@0.4.6 model/Lease.tla`; exit 0 is a pass.
- Covers: `acquire()` in `src/runner/lease.ts`, `claimNext()` in `src/runner/worker.ts`. Synced at `a1b2c3d`.
- Scope: 2 workers, 2 jobs, 1 retry. Clock skew is out of scope.

Upkeep: a change to covered code means re-running sync-verify-skill in Update mode.
======= END FILE =======

======= FILE: model/Lease.tla =======
---- MODULE Lease ----
EXTENDS Naturals
CONSTANTS Workers, Jobs, UseCas
VARIABLES holder
Init == holder = [j \in Jobs |-> "none"]
\* acquire(): compare-and-set on the lease row
Acquire(w, j) == /\ (UseCas => holder[j] = "none")
                 /\ holder' = [holder EXCEPT ![j] = w]
Release(w, j) == /\ holder[j] = w
                 /\ holder' = [holder EXCEPT ![j] = "none"]
Next == \E w \in Workers, j \in Jobs : Acquire(w, j) \/ Release(w, j)
OneHolder == \A j \in Jobs : holder[j] \in Workers \cup {"none"}
====
======= END FILE =======

======= FILE: model/Lease.cfg =======
CONSTANTS Workers = {w1, w2} Jobs = {j1, j2} UseCas = TRUE
INVARIANT OneHolder
======= END FILE =======

======= FILE: model/LeaseNoCas.cfg =======
CONSTANTS Workers = {w1, w2} Jobs = {j1, j2} UseCas = FALSE
INVARIANT OneHolder
======= END FILE =======

======= FILE: git-log-since-a1b2c3d.md =======
f00d123 refactor(runner): read the lease, then write it in two queries

diff --git a/src/runner/lease.ts b/src/runner/lease.ts
-export async function acquire(db, job, worker) {
-  return db.query("UPDATE leases SET holder = $1 WHERE job = $2 AND holder IS NULL", [worker, job]);
-}
+export async function acquire(db, job, worker) {
+  const row = await db.query("SELECT holder FROM leases WHERE job = $1", [job]);
+  if (row.holder !== null) return false;
+  await db.query("UPDATE leases SET holder = $1 WHERE job = $2", [worker, job]);
+  return true;
+}
======= END FILE =======

======= FILE: run-today.md =======
$ npx everystate@0.4.6 model/Lease.tla
Model checking completed. No error has been found.
9 distinct states found.
exit 0
======= END FILE =======
