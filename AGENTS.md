# Agent Guide

`uinaf/ffss` ships the ffss agent skills and the shared agent rules.

## Boundaries

- `rules/` holds one plain Markdown file per topic. Skills must work without the rules.

## Gates

| Change | Gate |
|---|---|
| `skills/`, `evals/`, `rules/`, `licenses/`, `tools/skill-evals/`, manifests | `npm ci && npm run lint && npm run audit && node upstream.ts --check` in `tools/skill-evals` |
| `skills/slopcourier/scripts/bodycheck/`, `skills/slopflow/scripts/board/` | `gofmt -l .`, `go vet ./...`, and `go test ./...` in each |
| Root docs | none |

Eval scenarios live in `evals/<skill>/<scenario>/`, outside the skill, so that a loaded
skill never lists them. They run outside this repo, in agent-plugin-stuff's
[isolated image](https://github.com/uinaf/agent-plugin-stuff/blob/main/docs/usage.md#isolated-runs);
eval engines, results, and scorecards stay out.
