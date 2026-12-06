---
name: slopaudit
description: "Audit an agent setup, repos, or CI and rank what to prune, fix, or add. Use for a periodic retro, or when asked where agents struggle, what a repo still carries, or where CI minutes go. In-place artifact cleanup belongs in slopclean."
disable-model-invocation: true
---

# Slopaudit

Find what to prune, fix, or add so the user can tell agents less and trust
them more. The audit changes nothing in what it reads and ends in a
discussion.

## Start

1. **Pick areas.** An ask that names an area or a lane runs only that.
   Otherwise ask which areas to audit, with the harness's question tool when
   it has one:

   | Area | Answers | Reference |
   |---|---|---|
   | **Agents** | Where agents struggle and which rules, skills, and tools to prune | [agents.md](references/agents.md) |
   | **Repos** | What shipped, what reviewers keep catching, and what a repo still carries | [repos.md](references/repos.md) |
   | **CI** | Where runner minutes went and which runs a change could not affect | [ci.md](references/ci.md) |

2. **Set scope.** Ask only what the ask left open: machines and harnesses,
   owners and repos, the window (default: the last 30 days), and contexts to
   keep out (employer or client work).
3. **Run the picked areas.** Read each picked area's reference and no other.
   Run independent lanes in parallel, or in turn when the harness has no
   subagents. Each lane writes a report with evidence to a scratch directory
   outside every repo and returns a short summary.

Done when every claim cites a file and line, a count with its query, or a
link.

## Validate

Check each finding against the current source yourself. Drop or narrow what
doesn't hold, and drop what the user set on purpose.

## Report

Lead with a one- or two-sentence diagnosis, then ranked findings: evidence,
smallest fix, owner. Keep each owner's private repos in that owner's section.
End with the user's decisions as a short numbered list.

**Owner ladder** for a rule or lesson, strongest that fits:

1. Remove the wrong way to do it.
2. A check that fails on that exact mistake (type, lint rule, schema, test,
   local gate, then CI or a hook), with an error naming the right way.
3. The skill or playbook for that kind of work.
4. A global rule.

Prefer deleting instructions and wiring existing checks over adding new ones.

Save the report and each area's baseline where the user keeps knowledge, next
to earlier runs. File the follow-ups the user picks in their tracker. Delete
raw log excerpts from scratch.

## Apply

Once the user approves a finding, apply it in its owning repo with that
repo's gates and delivery, then re-sync installed copies. A new check must
fail on a real past instance of its mistake.
