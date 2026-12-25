# Agent Guide

`uinaf/ffss` ships the ffss agent skills and the shared agent rules.

## Boundaries

- `rules/` holds one plain Markdown file per topic. Skills must work without the rules.

## Gates

| Change | Gate |
|---|---|
| `skills/`, `rules/`, `licenses/`, `tools/skill-evals/`, manifests | `npm ci && npm run lint && npm run audit && node upstream.ts --check` in `tools/skill-evals` |
| `skills/slopcourier/scripts/bodycheck/`, `skills/slopflow/scripts/board/` | `gofmt -l .`, `go vet ./...`, and `go test ./...` in each |
| Root docs | none |

Installing the plugin copies this whole repo, so eval scenarios, results and scorecards stay out.
The owner runs evals from a separate repo.
