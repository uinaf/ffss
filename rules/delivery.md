## Delivery

- Before a public commit, check the staged diff for personal paths, private hosts, session IDs and handoff notes. Replace machine-specific examples with portable ones.
- Commits and PR bodies own the why. Keep specs, decision records and changelogs where the project keeps them.
- Push directly when repo or user rules allow; otherwise open a PR.
- Review bots are advisory: wait a bounded time only for a bot already reviewing the head you'll merge. Fix or answer every finding already posted.
- Report local proof, deployment health and live use separately. For critical integrations, prove the deployed revision through the real user journey, within privacy, spending and access limits. Keep the issue open until that passes, or report live proof blocked.
- In a new release pipeline, build without secrets. Sign and publish in a separate job that runs no repository code.
