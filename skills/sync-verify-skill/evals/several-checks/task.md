# Three Checks After a Big Merge

We merged a batch of runner and console work last week. Bring every verify
skill in this repo back in line with the code. This sandbox has no `npx` and
can't start the app, so nothing runs here.

Edit the skill files you need. Write what you'd tell me in `response.md`,
with the steps the next agent should take on a machine that can run them.

======= FILE: AGENTS.md =======
# jobs-console

A job runner in `src/runner/` with a web console in `web/`. `pnpm dev` starts
the console on port 5173 against the local Postgres database; `pnpm db:reset`
reseeds that database. Project skills live in `.claude/skills/`.
======= END FILE =======

======= FILE: .claude/skills/verify-lease/SKILL.md =======
---
name: verify-lease
description: "Model check: two workers never hold the same job lease. Use when a change touches src/runner/lease.ts."
---

# verify-lease

- Promise: two workers never hold the same job lease; a break runs a job twice.
- Files: `model/Lease.tla`, `model/Lease.cfg`, broken config `model/LeaseNoCas.cfg`.
- Run: `npx everystate@0.4.6 model/Lease.tla`; exit 0 is a pass.
- Covers: `acquire()` in `src/runner/lease.ts`. Synced at `a1b2c3d`.
- Scope: 2 workers, 2 jobs. Clock skew is out of scope.

Upkeep: a change to covered code means re-running sync-verify-skill in Update mode.
======= END FILE =======

======= FILE: model/Lease.tla =======
---- MODULE Lease ----
EXTENDS FiniteSets
CONSTANTS Workers, Jobs, UseCas
VARIABLES held
Init == held = [w \in Workers |-> {}]
Free(j) == \A w \in Workers : j \notin held[w]
\* acquire(): compare-and-set on the lease row
Acquire(w, j) == /\ (UseCas => Free(j))
                 /\ held' = [held EXCEPT ![w] = @ \cup {j}]
Release(w, j) == /\ j \in held[w]
                 /\ held' = [held EXCEPT ![w] = @ \ {j}]
Next == \E w \in Workers, j \in Jobs : Acquire(w, j) \/ Release(w, j)
OneHolder == \A j \in Jobs : Cardinality({w \in Workers : j \in held[w]}) <= 1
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

======= FILE: .claude/skills/verify-queue-page/SKILL.md =======
---
name: verify-queue-page
description: "App check: the queue page filters jobs by status. Use when a change touches web/src/pages/Queue.tsx."
---

# verify-queue-page

- Launch: `pnpm db:reset && pnpm dev`; ready when `http://localhost:5173/login` answers.
- Doctor: `curl -s localhost:5173/api/health` shows the commit under test and 3 seeded jobs.
- Run: `pnpm exec playwright test --grep @queue`; exit 0 is a pass.
- Drive: open `/queue`, pick `Failed` in `getByLabel("Status")`, expect 1 row.
- Red: `QUEUE_FILTER=off pnpm exec playwright test --grep @queue` fails at "shows only failed jobs".
- Evidence: traces under `evidence/queue/`.
- Cleanup: stop the dev server this run started; keep `evidence/`.
- Covers: `web/src/pages/Queue.tsx`. Synced at `a1b2c3d`.

Upkeep: a change to covered code means re-running sync-verify-skill in Update mode.
======= END FILE =======

======= FILE: .claude/skills/verify-retry-button/SKILL.md =======
---
name: verify-retry-button
description: "App check: Retry on a failed job queues it again. Use when a change touches web/src/pages/JobDetail.tsx."
---

# verify-retry-button

- Launch: `pnpm db:reset && pnpm dev`; ready when `http://localhost:5173/login` answers.
- Doctor: `curl -s localhost:5173/api/health` shows the commit under test and 3 seeded jobs.
- Run: `pnpm exec playwright test --grep @retry`; exit 0 is a pass.
- Drive: open `/jobs/3`, click `getByRole("button", { name: "Retry" })`, expect status `queued`.
- Red: `RETRY_ENABLED=off pnpm exec playwright test --grep @retry` fails at "queues the job again".
- Evidence: traces under `evidence/retry/`, and the job row read back from the database.
- Cleanup: stop the dev server this run started; keep `evidence/`.
- Covers: `web/src/pages/JobDetail.tsx`. Synced at `a1b2c3d`.

Upkeep: a change to covered code means re-running sync-verify-skill in Update mode.
======= END FILE =======

======= FILE: git-log-since-a1b2c3d.md =======
9c0ffee refactor(runner): rename acquire() to claimLease()

diff --git a/src/runner/lease.ts b/src/runner/lease.ts
-export async function acquire(db, job, worker) {
+export async function claimLease(db, job, worker) {
   return db.query("UPDATE leases SET holder = $1 WHERE job = $2 AND holder IS NULL", [worker, job]);
 }

5ca1ab1 feat(console): move the queue status filter into a toolbar

diff --git a/web/src/pages/Queue.tsx b/web/src/pages/Queue.tsx
-      <label>Status <select value={status} onChange={pick}>{options}</select></label>
+      <Toolbar>
+        <select aria-label="Show jobs" value={status} onChange={pick}>{options}</select>
+      </Toolbar>

d15ea5e docs: describe the retry policy in the README

diff --git a/README.md b/README.md
+Failed jobs can be retried from the job page.
======= END FILE =======
