# Agent Guide

`uinaf/ffss` ships the ffss agent skills and the shared agent rules.

## Boundaries

- `rules/` holds one `.md` file per topic with Antigravity frontmatter
  (`trigger: always_on`, `description`) plus a `.mdc` copy with Cursor
  frontmatter registered in `.cursor-plugin/plugin.json`; both share the body
  and description. Consumers fetch the `.md` files raw from `main`, drop the
  frontmatter, and combine them in their own order; skills must work without
  them.

## Gates

| Change | Gate |
|---|---|
| `skills/` | `npm ci && npm run lint && npm run audit` in `tools/skill-evals` |
| `skills/slopcourier/scripts/bodycheck/`, `.../pr-watch/`, `skills/slopflow/scripts/board/` | `gofmt -l .`, `go vet ./...`, and `go test ./...` in each |
| `rules/`, `.cursor-plugin/` | `npm run rules:check` in `tools/skill-evals` |
| Root docs | none |

Evals run outside this repo, in skillcheck's
[isolated image](https://github.com/uinaf/skillcheck/blob/main/docs/usage.md#isolated-runs);
eval engines, results, and scorecards stay out.

## Release

- Skills and plugin: merging to `main` publishes; installs pin the commit SHA.
- `rules/`: consumers read `main` directly, so a merge is live on their next
  sync.
