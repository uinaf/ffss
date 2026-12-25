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
/plugin install ffss@uinaf
```

**Codex CLI**

```sh
codex plugin marketplace add uinaf/ffss
codex plugin add ffss@uinaf
```

**Grok CLI**

```sh
grok plugin install uinaf/ffss --trust
```

Installed as `ffss@ffss`? Follow [the steps to switch](https://github.com/uinaf/ffss/pull/398).

## Skills

Install the plugin once. `slopcourier` and the four Matt Pocock skills
activate by description. Invoke the others by name.

| Category | Skills |
| --- | --- |
| Engineering | [codebase-design](skills/codebase-design/), [diagnosing-bugs](skills/diagnosing-bugs/), [slopclean](skills/slopclean/) |
| Thinking | [grilling](skills/grilling/), [slopcouncil](skills/slopcouncil/) |
| Execution | [slopflow](skills/slopflow/), [slopcourier](skills/slopcourier/) |
| Agent development | [writing-for-agents](skills/writing-for-agents/), [slopskills](skills/slopskills/), [slopaudit](skills/slopaudit/) |
| Maintenance | [sync-howdy-skill](skills/sync-howdy-skill/), [sync-fleet-skill](skills/sync-fleet-skill/), [sync-verify-skill](skills/sync-verify-skill/) |

Edit each package in [skills](skills/), except the four Matt Pocock packages.
Those match their [pinned revision](tools/skill-evals/mattpocock.rev); CI fails
on local edits. The [weekly sync](.github/workflows/skills.yml) updates them and
stops for license or file list changes. To accept a reviewed file list change,
set the pin to the new revision and run `node tools/skill-evals/upstream.ts --import`.

## License

MIT; see [LICENSE](LICENSE).

`codebase-design`, `diagnosing-bugs`, `grilling` and `writing-for-agents`
come from [Matt Pocock's skills](https://github.com/mattpocock/skills)
under [his MIT license](licenses/mattpocock.txt).
