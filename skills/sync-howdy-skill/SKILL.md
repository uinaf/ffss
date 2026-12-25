---
name: sync-howdy-skill
description: "Create or update a private briefing skill for trackers, mail, chat and calendars."
disable-model-invocation: true
---

# Sync howdy skill

Write a `howdy` skill for one user across their authorized environments.
The generated skill holds the user's accounts and projects, so it
lives only in their workspace. This skill stays generic; so does anything you
write outside that workspace.

| Ask | Mode |
| --- | --- |
| no howdy skill yet, or "start over" | [Write](#write) |
| a howdy skill exists | [Update](#update) |

## Write

1. **Locate.** Find the workspace and its skills directory from its agent
   guide, else the harness's project skills directory. Target
   `<skills>/howdy/SKILL.md`. If the workspace is pushed anywhere public, add
   `<skills>/howdy/` to its `.gitignore` and confirm with `git check-ignore`,
   or use a path outside the repository. Say which. Dependency and build
   folders are ignored too, but a reinstall deletes them.
2. **Inventory.** Read what the machine and workspace show before asking:
   project or repo list, configured MCP servers (`.mcp.json`, harness MCP
   list), and CLIs on `PATH` (`gh`, `glab`, `jira`, `gog`, mail and calendar
   tools). Include existing runbooks, schedules, knowledge stores and memory
   controls. Keep private identifiers out of public files. Use only inventory
   options in the interview.
3. **Interview.** One question at a time: the decision, options from the
   inventory, and a recommendation. Ask the first now and hold the rest until
   answered; write no skill on guessed sources. Skip what the inventory
   settles and state it instead. In order:
   1. Trackers: GitHub, GitLab, Jira, or Linear, and through which CLI or MCP.
   2. Scope: which owners, repos, and projects count.
   3. Mail and chat: Gmail, HEY, Slack, others; which folders or channels.
   4. Calendars.
   5. "Needs me": what makes an item the user's move (review requested by
      name, own red CI, ticket state, unanswered DM, event today).
   6. Knowledge: where docs and decisions live.
   7. Routines, if shared: authorized sources per task, delivery, and which
      schedule, if any, may write. Default to read-only.
   8. Knowledge checks: scope, cadence and cleanup authority. Default to
      reporting drift and asking before edits.
   9. Lanes: whether the user runs parallel agent lanes on epics.
   10. Invocation: natural requests (recommended) or invoke-only on request
       (`disable-model-invocation: true`
       and `allow_implicit_invocation: false`).
4. **Probe.** Start one read-only call per source together (search or list)
   and record the working command or MCP tool name. Done when every source
   has a working call, or the user decided on its failure (fix now, drop, or
   keep marked unverified). A source checked by the user counts when they
   paste its output.
5. **Write** the generated skill using [template.md](references/template.md).
6. **Report:** the path, each source with its probe result, and what stays
   unverified.

## Update

1. Read the generated skill, then redo Inventory and Probe for every source,
   including ones nobody complained about. Check each authorized context
   separately. A missing tool here does not retire another context's source.
   Check the sweep, existing routines and knowledge branches against the
   [template](references/template.md). Preserve narrower permissions.
   Route by intent without silently changing an explicit invocation policy.
2. Classify each difference as **drift**:
   - dead source: auth expired, MCP server or CLI gone;
   - renamed tool, flag, owner, or repo;
   - scope change: a repo or project that the workspace list gained or lost;
   - new source: a service on the machine that the skill omits;
   - a sweep that reads independent sources in sequence;
   - multi-call reads the lead runs itself instead of in subagents;
   - duplicated prompts, changed ownership or a missing audit boundary.
3. Fix mechanical drift in place (renames, sweep order, delegation) while
   keeping the user's own edits. Add a gained repo to every row that names
   repos, and drop a lost one. Route shared routines to one implementation.
   Ask before changing schedules, source permissions or cleanup authority.
   Take a dead or new source to the user as one [Interview](#write) question
   each, with your recommendation; until answered, mark the row unavailable.
4. **Report** one line per drift: what changed and what you did. Done when
   every row in the source table has a fresh probe result or a pending
   question.
