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

**Cursor CLI**

```sh
cursor-agent plugin marketplace add https://github.com/uinaf/ffss
```

Then install ffss through `/plugins`.

**Grok CLI**

```sh
grok plugin install uinaf/ffss --trust
```

## Skills

Only `slopcourier` activates automatically. Invoke the others by name.

| Skill | Use it for |
| --- | --- |
| [`slopcouncil`](skills/slopcouncil/) | Consulting independent models via native subagents or CLIs on ideas, plans, research, or reviews |
| [`slopcourier`](skills/slopcourier/) | Delivering verified work as a change request and seeing it through review, CI, merge, and the runs the merge starts |
| [`slopflow`](skills/slopflow/) | Planning projects in portable interactive artifacts with prototypes, decisions and a board. Coordinating parallel execution when requested |
| [`sync-howdy-skill`](skills/sync-howdy-skill/) | Building and maintaining a private attention brief from the sources on this machine |
| [`sync-fleet-skill`](skills/sync-fleet-skill/) | Building and maintaining a private skill that routes builds, tests, and devices across your machines |
| [`sync-verify-skill`](skills/sync-verify-skill/) | Writing and updating a repo's own verify skill: app checks that drive the real app, model checks with everystate |
| [`slopclean`](skills/slopclean/) | Removing AI tells from prose, code, and tests; pruning low-value tests; cleaning drifted docs and agent guides |
| [`recall`](skills/recall/) | Finding an earlier prompt or decision in a project's local cass archive |
| [`slopaudit`](skills/slopaudit/) | Auditing an agent setup, repos, or CI to decide what to prune, fix, or add; ablating repo instructions |
| [`slopskills`](skills/slopskills/) | Selecting and installing repo-local stack skills and lint plugins |

## License

MIT; see [LICENSE](LICENSE).
