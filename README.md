![ffss — the flipflopslopstack.](https://uinaf.dev/og/banner/ffss.png)

# uinaf/ffss

**ffss**, the flipflopslopstack. A multi-model council, and skills so the
agent finishes the job.
Ships slop; checks receipts.

## Installation

Choose your client.

**Claude Code**

```text
/plugin marketplace add uinaf/ffss
/plugin install ffss@ffss
```

**Codex CLI**

```sh
codex plugin marketplace add uinaf/ffss
codex plugin add ffss@ffss
```

**Grok CLI**

```sh
grok plugin install uinaf/ffss --trust
```

## Skills

Browse [categories](categories/) or install the plugin once. `slopcourier` and
the four Matt Pocock skills activate by description. Invoke the others by name.

| Category | Skills |
| --- | --- |
| [Engineering](categories/engineering/) | [codebase-design](skills/codebase-design/), [diagnosing-bugs](skills/diagnosing-bugs/), [slopclean](skills/slopclean/) |
| [Thinking](categories/thinking/) | [grilling](skills/grilling/), [slopcouncil](skills/slopcouncil/) |
| [Execution](categories/execution/) | [slopflow](skills/slopflow/), [slopcourier](skills/slopcourier/) |
| [Agent development](categories/agent-development/) | [writing-for-agents](skills/writing-for-agents/), [slopskills](skills/slopskills/), [slopaudit](skills/slopaudit/) |
| [Maintenance](categories/maintenance/) | [sync-howdy-skill](skills/sync-howdy-skill/), [sync-fleet-skill](skills/sync-fleet-skill/), [sync-verify-skill](skills/sync-verify-skill/) |

Category folders link to the installable packages in [skills](skills/).
Edit each package there. To check the four upstream packages against their
[pinned revision](tools/skill-evals/mattpocock.rev), run
`node tools/skill-evals/upstream.ts --check`. The [weekly sync](.github/workflows/skills.yml)
stops for license or file list changes.

## License

MIT; see [LICENSE](LICENSE).

`codebase-design`, `diagnosing-bugs`, `grilling` and `writing-for-agents`
come from [Matt Pocock's skills](https://github.com/mattpocock/skills)
under [his MIT license](licenses/mattpocock.txt).
