# Skill quality

What lint and evals cannot judge: whether a skill is worth routing to and
cheap to load. Run `npx -y -p @uinaf/agent-plugin-stuff skillcheck lint --root <dir>` first on each
dir holding `skills/`.

## Metadata and discovery

- `name` is concrete and easy to say out loud. `helper`, `tools`, and `utils`
  are discovery smells.
- For manual skills (`disable-model-invocation: true`), check that the
  description helps a person choose the skill. A one-line summary suffices.
- For automatic discovery, front-load the action or domain. Give each distinct
  branch one trigger and state the nearest overlap boundary.

## Body shape

- `SKILL.md` holds workflow, principles, boundaries, and routing. Lead with the
  task.
- Say what to do. Keep a prohibition only for a likely, costly mistake,
  beside the action that replaces it.
- Spend tokens on repo-specific judgment. Delete any instruction that would
  not change a capable model's behavior.
- Match freedom to risk: high for contextual judgment, medium when a preferred
  pattern exists, low for fragile operations.
- Say what evidence to gather and what a complete result includes. End each
  step on an observable completion condition.

## Progressive disclosure

- Durable detail, rubrics, and long examples go in `references/`, one hop from
  `SKILL.md`, each with a task-shaped retrieval job. Material every path needs
  stays inline.
- Repeated deterministic work routes to the target's existing framework,
  schema, task graph, or library; otherwise to a tested module in the
  project's primary language.
- Executable code another project maintains: link the exact public artifact
  and the contract it demonstrates.
- Follow cross-skill instructions from the installed layout. Invoke only
  discoverable skills. For manual skills, link to the needed file directly.
  Check that it ships with this plugin or a declared dependency.

## Grade

Grade each dimension strong, mixed, or weak:

| Dimension | Question |
| --- | --- |
| Discovery | Does metadata alone route a realistic request here? |
| Workflow | Does the body say how to begin, what evidence to gather, when to stop? |
| Progressive disclosure | Is detail in the right file? |
| Repo fit | Are links, commands, and conventions current? |
| Verification | Is the strongest mechanical check named, plus a real evidence loop? |
| Boundaries | Are limits and next steps stated without leaning on a skill outside the plugin and its dependencies? |

Blockers: a description that fails discovery; stale commands or paths; a
workflow with no start, evidence loop, or completion; conflicts with the
repo's guidance; a dependency on a skill outside the plugin and its
dependencies.

Majors: vague name; synonym-stuffed description; bloated `SKILL.md`; missing
or muddy boundaries; prose re-inventing a deterministic tool; abstract
examples.

## Fix

Fix blockers first, then the highest-impact majors, each with the smallest
change that improves activation, decision quality, or proof. When pruning,
measure common-path context for representative requests. After edits, rerun
`skillcheck lint` and the repo's gate, and rerun evals when behavior was the
thing changed. For a disputed rewrite, run a two-condition blinded comparison
using [ablation.md](ablation.md).
