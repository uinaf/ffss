# Agent Guide

`uinaf/ffss` ships the ffss agent skills and the shared agent rules.

## Boundaries

- `rules/` holds one `.md` file per topic. Every rule loads always-on;
  `plugincheck --always-on` enforces that. Skills must work without the rules.

## Gates

| Change | Gate |
|---|---|
| `skills/`, `rules/`, `licenses/`, `tools/skill-evals/`, manifests | `npm ci && npm run lint && npm run audit && node upstream.ts --check` in `tools/skill-evals` |
| `skills/slopcourier/scripts/bodycheck/`, `.../pr-watch/`, `skills/slopflow/scripts/board/` | `gofmt -l .`, `go vet ./...`, and `go test ./...` in each |
| Root docs | none |

Evals run outside this repo, in agent-plugin-stuff's
[isolated image](https://github.com/uinaf/agent-plugin-stuff/blob/main/docs/usage.md#isolated-runs);
eval engines, results, and scorecards stay out.

## Release

- Skills and plugin: merging to `main` publishes; installs pin the commit SHA.
- `rules/`: dotfiles reads `rules/*.md` from `main` for Codex, so a merge
  reaches Codex on its next sync.
