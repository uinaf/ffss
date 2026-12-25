# Repos

What shipped, what reviewers keep catching, and what a repo still carries.
Scope: the owners and repos the user named, one section per owner.

Search APIs share one rate limit across every agent on the account: batch,
sample, and stop before exhausting it.

## Lanes

1. **Shipped work.** Output, churn, and review outcomes on the forge,
   including other people's projects.
2. **Review lessons.** Mistakes reviewers keep catching, clustered by
   mistake, and the cost per merged PR from first commit to production.
3. **Hygiene.** What each default and long-lived branch carries that nothing
   reads, and names that no longer match what they name.

**Baseline:** rework commits per merged PR, PRs needing someone else's commit,
time from first commit to merge, hygiene findings per repo.

## Shipped work

- PRs opened, merged, and closed unmerged, per repo and area; agent tooling
  versus product work;
- default-branch commits: direct pushes versus merged PRs;
- churn: renames, files rewritten repeatedly, add-then-remove within days,
  reverts, dependency-bot volume;
- time to merge, bot threads opened after merge or left unresolved, merges
  with failing checks or before checks finished;
- tracker: stale, done-but-open, duplicate items.

Other people's projects: acceptance rate, time to merge, why PRs closed.

## Review lessons

Per agent-written PR in the window (sample if many):

- bot findings and whether each was fixed, rejected, or left open;
- human comments and requested changes;
- commits others pushed onto the branch, and maintainer edits between the
  last agent commit and the merge;
- follow-up fixes and reverts after merge.

Cluster by mistake. Count each cluster, link two or three
examples, and check whether an existing skill, rule, or check already claims
to prevent it. A written lesson that keeps recurring means the text doesn't
work. A mistake that a maintainer of someone else's project had to correct
ranks first, whatever its count.

Cost per merged PR: commits after opening, review rounds, CI runs and reruns,
time from first commit to merge and deploy. Name the costliest and any still
unmerged. Where CI is the cost, run the CI area.

## Hygiene

Per branch that ships (the default branch and any long-lived release branch):

- names that outlived a rename or a branch move: workflow files and names,
  run names, concurrency groups, artifact names, script names, doc titles;
- scripts, workflows, configs, and tests that no manifest, workflow, script,
  or doc references, each with the search that found no reference;
- docs and guides that point at a branch, file, command, or tool that is gone;
- two mechanisms for one job, such as two dependency bots on one ecosystem or
  two change classifiers;
- branch rules and required checks against what CI reports: a required check
  no workflow produces, or a gate nothing requires;
- merged or abandoned branches and worktrees left on the forge and on disk;
- dependency automation: the preset chain each repo extends, and settings
  that differ between repos without a stated reason.

A stale name is a finding only when the thing it names is gone. Rank by what
a wrong name or dead file costs the next reader, and keep what a release
branch needs to keep shipping.
