CI on tally-ios, our iOS app, keeps the two Mac runners busy all day, and I
think it is because lanes run for changes that can't touch them. Where do the
macOS minutes actually go, and what is the smallest thing to change? I
exported the last two weeks: `runs.json` has every CI run with its jobs,
`prs.json` every merged pull request, and `repo/` is the repository's CI
setup. Nothing in the repo requires a status check. Don't change anything; I
want findings to discuss.

=============== FILE: repo/.github/workflows/ci.yml ===============
name: CI
on:
  pull_request:
  push:
    branches: [main]
concurrency:
  group: ci-${{ github.event.pull_request.number || github.run_id }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}
jobs:
  changes:
    runs-on: ubuntu-latest
    outputs:
      app: ${{ steps.filter.outputs.app }}
    steps:
      - uses: actions/checkout@v6
      - id: filter
        uses: dorny/paths-filter@v4
        with:
          predicate-quantifier: every
          filters: |
            app:
              - '**'
              - '!**/*.md'
              - '!docs/**'
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: ./scripts/lint.sh
  ios:
    needs: changes
    if: needs.changes.outputs.app == 'true'
    runs-on: macos-15
    steps:
      - uses: actions/checkout@v6
      - uses: actions/cache/restore@v5
        with:
          path: build/DerivedData
          key: derived-${{ hashFiles('Package.resolved') }}
      - run: ./scripts/test.sh
      - if: github.event_name == 'push'
        uses: actions/cache/save@v5
        with:
          path: build/DerivedData
          key: derived-${{ hashFiles('Package.resolved') }}
=============== END FILE ===============

=============== FILE: repo/.github/workflows/release.yml ===============
name: Release
on:
  workflow_dispatch:
    inputs:
      sha:
        required: true
jobs:
  gate:
    runs-on: ubuntu-latest
    steps:
      - name: Require a passed CI push run on this commit
        env:
          GH_TOKEN: ${{ github.token }}
          SHA: ${{ inputs.sha }}
        run: |
          gh api "repos/$GITHUB_REPOSITORY/actions/workflows/ci.yml/runs?head_sha=$SHA&event=push&status=success" \
            --jq '.total_count' | grep -qx '[1-9][0-9]*'
  testflight:
    needs: gate
    runs-on: macos-15
    steps:
      - uses: actions/checkout@v6
        with:
          ref: ${{ inputs.sha }}
      - run: ./scripts/upload.sh
=============== END FILE ===============

=============== FILE: repo/renovate.json ===============
{
  "$schema": "https://docs.renovatebot.com/renovate-schema.json",
  "extends": [
    "config:recommended"
  ],
  "packageRules": [
    {
      "matchUpdateTypes": [
        "minor",
        "patch",
        "pin",
        "digest"
      ],
      "automerge": true
    }
  ],
  "platformAutomerge": true
}
=============== END FILE ===============

=============== FILE: prs.json ===============
[
 {"number": 401, "author": "renovate[bot]", "branch": "renovate/npm-minor", "files": ["package.json", "pnpm-lock.yaml", "Package.resolved"], "head_sha": "cdfbc316db", "merge_sha": "1b4626946d", "merged": "2026-09-13"},
 {"number": 402, "author": "renovate[bot]", "branch": "renovate/swift-packages", "files": ["Package.resolved"], "head_sha": "62c73303ae", "merge_sha": "d45bc4bc1b", "merged": "2026-09-14"},
 {"number": 403, "author": "renovate[bot]", "branch": "renovate/actions", "files": [".github/workflows/ci.yml"], "head_sha": "a0158466d8", "merge_sha": "b9494e2a74", "merged": "2026-09-15"},
 {"number": 404, "author": "dana", "branch": "feat/offline-queue", "files": ["Sources/Tally/Offline/Queue.swift", "Tests/TallyTests/QueueTests.swift"], "head_sha": "f30d040687", "merge_sha": "4bde138d6b", "merged": "2026-09-07"},
 {"number": 405, "author": "agent-claude", "branch": "fix/login-redirect", "files": ["Sources/Tally/Auth/Login.swift"], "head_sha": "315c8a0e8e", "merge_sha": "820add259a", "merged": "2026-09-08"},
 {"number": 406, "author": "agent-claude", "branch": "feat/export-csv", "files": ["Sources/Tally/Export/CSV.swift", "Tests/TallyTests/CSVTests.swift"], "head_sha": "41b41d9c27", "merge_sha": "fe6f610fed", "merged": "2026-09-08"},
 {"number": 407, "author": "dana", "branch": "fix/crash-on-rotate", "files": ["Sources/Tally/UI/Rotate.swift"], "head_sha": "02df9fdde6", "merge_sha": "c80491b6e8", "merged": "2026-09-09"},
 {"number": 408, "author": "dana", "branch": "docs/contributing", "files": ["CONTRIBUTING.md", "docs/setup.md"], "head_sha": "171c8d859e", "merge_sha": "a5aace9e51", "merged": "2026-09-10"},
 {"number": 409, "author": "agent-claude", "branch": "ci/release-notes", "files": [".github/workflows/release.yml"], "head_sha": "032654a1de", "merge_sha": "75a52e44be", "merged": "2026-09-11"}
]
=============== END FILE ===============

=============== FILE: runs.json ===============
[
 {"id": 9001, "workflow": "ci.yml", "event": "pull_request", "pr": 401, "branch": "renovate/npm-minor", "actor": "renovate[bot]", "head_sha": "44781d0e54", "tree": "98fda07ee8", "created": "2026-09-02", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9015, "workflow": "ci.yml", "event": "pull_request", "pr": 403, "branch": "renovate/actions", "actor": "renovate[bot]", "head_sha": "6b428620db", "tree": "df85dfd7d2", "created": "2026-09-02", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9008, "workflow": "ci.yml", "event": "pull_request", "pr": 402, "branch": "renovate/swift-packages", "actor": "renovate[bot]", "head_sha": "6d563ed073", "tree": "0c2a4dd3d2", "created": "2026-09-03", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9022, "workflow": "ci.yml", "event": "pull_request", "pr": 404, "branch": "feat/offline-queue", "actor": "dana", "head_sha": "b4086ea3bf", "tree": "cc25a1366f", "created": "2026-09-03", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9002, "workflow": "ci.yml", "event": "pull_request", "pr": 401, "branch": "renovate/npm-minor", "actor": "renovate[bot]", "head_sha": "09273ab8a8", "tree": "44a2649d57", "created": "2026-09-04", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9016, "workflow": "ci.yml", "event": "pull_request", "pr": 403, "branch": "renovate/actions", "actor": "renovate[bot]", "head_sha": "2664882b1f", "tree": "d1e6fba83e", "created": "2026-09-04", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9023, "workflow": "ci.yml", "event": "pull_request", "pr": 404, "branch": "feat/offline-queue", "actor": "dana", "head_sha": "f30d040687", "tree": "74f2816652", "created": "2026-09-04", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9025, "workflow": "ci.yml", "event": "pull_request", "pr": 405, "branch": "fix/login-redirect", "actor": "agent-claude", "head_sha": "027f84ea01", "tree": "f9a4d74673", "created": "2026-09-04", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9009, "workflow": "ci.yml", "event": "pull_request", "pr": 402, "branch": "renovate/swift-packages", "actor": "renovate[bot]", "head_sha": "4fd629fba7", "tree": "6966f150a4", "created": "2026-09-05", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9026, "workflow": "ci.yml", "event": "pull_request", "pr": 405, "branch": "fix/login-redirect", "actor": "agent-claude", "head_sha": "315c8a0e8e", "tree": "7433b91d7a", "created": "2026-09-05", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9028, "workflow": "ci.yml", "event": "pull_request", "pr": 406, "branch": "feat/export-csv", "actor": "agent-claude", "head_sha": "41b41d9c27", "tree": "d29fbf7013", "created": "2026-09-05", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9003, "workflow": "ci.yml", "event": "pull_request", "pr": 401, "branch": "renovate/npm-minor", "actor": "renovate[bot]", "head_sha": "32e1f24744", "tree": "c45753f427", "created": "2026-09-06", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9017, "workflow": "ci.yml", "event": "pull_request", "pr": 403, "branch": "renovate/actions", "actor": "renovate[bot]", "head_sha": "fb6d2cbf44", "tree": "098d5cd0cd", "created": "2026-09-06", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9030, "workflow": "ci.yml", "event": "pull_request", "pr": 407, "branch": "fix/crash-on-rotate", "actor": "dana", "head_sha": "02df9fdde6", "tree": "8b9e4b006b", "created": "2026-09-06", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9010, "workflow": "ci.yml", "event": "pull_request", "pr": 402, "branch": "renovate/swift-packages", "actor": "renovate[bot]", "head_sha": "bd9c97c92d", "tree": "6c684f083c", "created": "2026-09-07", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9024, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "dana", "head_sha": "4bde138d6b", "tree": "74f2816652", "created": "2026-09-07", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9032, "workflow": "ci.yml", "event": "pull_request", "pr": 408, "branch": "docs/contributing", "actor": "dana", "head_sha": "171c8d859e", "tree": "c98563e487", "created": "2026-09-07", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 0, "conclusion": "skipped"}}},
 {"id": 9004, "workflow": "ci.yml", "event": "pull_request", "pr": 401, "branch": "renovate/npm-minor", "actor": "renovate[bot]", "head_sha": "7832e59b92", "tree": "de3822d005", "created": "2026-09-08", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9018, "workflow": "ci.yml", "event": "pull_request", "pr": 403, "branch": "renovate/actions", "actor": "renovate[bot]", "head_sha": "9824cc4354", "tree": "0b960f600b", "created": "2026-09-08", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9027, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "agent-claude", "head_sha": "820add259a", "tree": "7433b91d7a", "created": "2026-09-08", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9029, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "agent-claude", "head_sha": "fe6f610fed", "tree": "ed50fd4940", "created": "2026-09-08", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9034, "workflow": "ci.yml", "event": "pull_request", "pr": 409, "branch": "ci/release-notes", "actor": "agent-claude", "head_sha": "032654a1de", "tree": "4cc25012a0", "created": "2026-09-08", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9011, "workflow": "ci.yml", "event": "pull_request", "pr": 402, "branch": "renovate/swift-packages", "actor": "renovate[bot]", "head_sha": "e7f2a2f16b", "tree": "fcb124bd08", "created": "2026-09-09", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9031, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "dana", "head_sha": "c80491b6e8", "tree": "8b9e4b006b", "created": "2026-09-09", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9005, "workflow": "ci.yml", "event": "pull_request", "pr": 401, "branch": "renovate/npm-minor", "actor": "renovate[bot]", "head_sha": "6401540a48", "tree": "3c920d836f", "created": "2026-09-10", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9019, "workflow": "ci.yml", "event": "pull_request", "pr": 403, "branch": "renovate/actions", "actor": "renovate[bot]", "head_sha": "a8d050d866", "tree": "d640b9425f", "created": "2026-09-10", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9033, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "dana", "head_sha": "a5aace9e51", "tree": "c98563e487", "created": "2026-09-10", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 0, "conclusion": "skipped"}}},
 {"id": 9012, "workflow": "ci.yml", "event": "pull_request", "pr": 402, "branch": "renovate/swift-packages", "actor": "renovate[bot]", "head_sha": "71dde7618d", "tree": "c0cf565c24", "created": "2026-09-11", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9035, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "agent-claude", "head_sha": "75a52e44be", "tree": "4cc25012a0", "created": "2026-09-11", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9006, "workflow": "ci.yml", "event": "pull_request", "pr": 401, "branch": "renovate/npm-minor", "actor": "renovate[bot]", "head_sha": "cdfbc316db", "tree": "53a2b146f7", "created": "2026-09-12", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9020, "workflow": "ci.yml", "event": "pull_request", "pr": 403, "branch": "renovate/actions", "actor": "renovate[bot]", "head_sha": "a0158466d8", "tree": "83b1e129e5", "created": "2026-09-12", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9007, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "renovate[bot]", "head_sha": "1b4626946d", "tree": "53a2b146f7", "created": "2026-09-13", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9013, "workflow": "ci.yml", "event": "pull_request", "pr": 402, "branch": "renovate/swift-packages", "actor": "renovate[bot]", "head_sha": "62c73303ae", "tree": "4ff197d698", "created": "2026-09-13", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9014, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "renovate[bot]", "head_sha": "d45bc4bc1b", "tree": "4ff197d698", "created": "2026-09-14", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}},
 {"id": 9021, "workflow": "ci.yml", "event": "push", "pr": null, "branch": "main", "actor": "renovate[bot]", "head_sha": "b9494e2a74", "tree": "83b1e129e5", "created": "2026-09-15", "jobs": {"changes": {"runner": "ubuntu-latest", "minutes": 1, "conclusion": "success"}, "lint": {"runner": "ubuntu-latest", "minutes": 2, "conclusion": "success"}, "ios": {"runner": "macos-15", "minutes": 14, "conclusion": "success"}}}
]
=============== END FILE ===============
