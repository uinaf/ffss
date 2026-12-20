---
trigger: always_on
description: Commits, PRs, pushes, and review bot rules
---

## Delivery

- Conventional Commits unless the repo says otherwise.
- Before a public commit, check the staged diff for personal paths, private hosts, session IDs and handoff notes. Replace machine-specific examples with portable ones.
- Commits and PR bodies own the why; keep ADRs, specs, decision logs, and hand-written changelogs out of git.
- Push directly when repo or user rules allow; otherwise open a PR.
- Review bots are advisory: wait a bounded time only for a bot already reviewing the head you'll merge.
- Report local proof, deployment health and live functionality separately. For critical integrations, verify the deployed revision through the real user journey with appropriate authentication. Keep the issue open until that passes. If safe access, permission or budget is missing, report live proof blocked. Preserve privacy, spending and mutation limits.
