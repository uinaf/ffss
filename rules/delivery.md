---
trigger: always_on
description: Commits, PRs, pushes, and review bot rules
---

## Delivery

- Conventional Commits unless the repo says otherwise.
- Commits and PR bodies own the why; keep ADRs, specs, decision logs, and hand-written changelogs out of git.
- Push directly when repo or user rules allow; otherwise open a PR.
- Review bots are advisory: wait a bounded time only for a bot already reviewing the head you'll merge.
