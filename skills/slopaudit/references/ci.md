# CI

Where runner minutes went and which runs a change could not affect. Read
through the forge API and `git`; dispatch, rerun, and edit nothing.

Scope: one repo per pass. For many repos, sweep first: per owner, list
workflows and 14 days of runs, group repos that share one shape, and run the
lanes below only where a repo uses macOS or Windows runners, a self-hosted
pool, or a lane over about 10 minutes. A repo whose CI is one job of a few
Linux minutes gets no scoping: say so and move on.

Window: the last 14 days or 100 merges, whichever is larger.

## Lanes

1. **Inventory.** Workflows, triggers, lanes, runner labels, concurrency
   groups, rulesets and required checks, and the dependency-bot config with
   every preset it extends. List what only the default-branch run does: cache
   writes, release and delivery gates that read its result.
2. **Pull.** Every PR with a run in the window (merged, open, or closed
   unmerged) with its files; runs of the CI workflow with event, head, base,
   tree, and actor; jobs per run with start, end, and conclusion.
3. **Bucket.** Place every heavy-runner minute in one bucket:
   - PR runs on a head a later push or rebase replaced, by actor: person,
     agent, dependency bot;
   - PR runs on the head that merged;
   - PR runs on the latest head of a PR that is open or closed unmerged;
   - default-branch runs, split by a tree that already passed on its PR and a
     tree that did not.

   Cross-cut, counted apart: runs whose changed paths no lane input covers,
   classified with the repo's own filter.
4. **Rank causes by minutes.** Name the file or setting behind each: bot
   rebase and grouping policy, duplicate trigger, filter gap, a file that
   mixes inputs of several lanes, merges before checks finish. A filter gap
   overlaps the buckets, so rank it by the minutes that the larger fixes
   leave. Call a replaced head a rebase only when its base moved and its
   change did not; otherwise report the cause as unconfirmed.
5. **Check the unsafe direction.** For each path a filter excludes, confirm
   no lane's entry script reads it, and that a test bound to one OS still
   runs on that OS when edited alone. The workflow file that defines a lane is
   an input of that lane.

**Baseline:** heavy-runner minutes per merge, the share of each bucket, and
runs per merged PR.

## Fix ladder

Smallest that removes the cause:

1. A config option of the tool that starts the runs, such as
   `"rebaseWhen": "conflicted"` for Renovate. Check the branch rules first:
   where they require an up-to-date branch, automerge would then wait.
2. A forge feature the repo already uses: concurrency cancel, job-level
   conditions, draft gating.
3. The repo's existing change filter. Lanes run unless every changed path is
   excluded, so an unlisted path wastes a run instead of skipping one, and a
   test fails when a tracked path reaches a heavy lane unclassified.
4. A skip for default-branch jobs whose tree already passed on the merged PR.
   Use [`actions/passed`](https://github.com/uinaf/.github#skip-jobs-that-already-passed)
   or borrow its idea. Keep the jobs that save caches, release, or deploy.
5. New code, last, with a test and the minutes it saves.

A paid service or a hosted server needs a saving that dwarfs its upkeep.
State what each fix keeps: the default-branch result, cache writes, required
checks, and every gate that reads a run.

## Validate

Replay each proposed rule over the same PRs and runs, and report minutes
before and after. Include one change that must still run every lane.

Done when every bucket has minutes, a count, its query, and two or three
example runs, and the buckets sum to the total.
