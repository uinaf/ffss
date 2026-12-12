# Generated howdy skill

Write `<skills>/howdy/SKILL.md` with these sections:

- **Frontmatter:** `name: howdy`, a `description` leading with what it does
  and its triggers (`"howdy"`, `"what needs me"`, `"the brief"`), and
  `disable-model-invocation: true` when invoke-only (also write
  `agents/openai.yaml` with `policy.allow_implicit_invocation: false`).
- **Sources:** one table row per source with the exact read-only command or
  MCP tool and its filters. A source failing at run time becomes one line in
  the brief, and the sweep continues. If fleet health is a chosen source,
  link its read-only health section. Surface actionable failures once; leave
  maintenance to the operator.
- **Brief:** lead with the count that needs the user, then:
  1. **Needs you:** the user's own definition from the interview.
  2. **This week:** dated items and replies due in 7 days.
  3. **In flight:** open work and who holds the next move.
  4. **Since last time:** shipped, resolved, newly opened.
  One fact and one link per line.
- **Lanes** (when the user runs them): open `Needs you` with a lane board,
  one row per lane (epic, state `working`/`waiting on the user`/`stopped`/
  `stalled`, open change request, what stays unverified).
- **Done:** every non-empty source lands in exactly one section or is named as
  a failed source.
- **Upkeep:** one line noting that a failing source, renamed tool, or changed
  repo list requires running `sync-howdy-skill` in Update mode.

Mail appears as sender and subject; bodies stay unread unless a subject fails
to state what is owed.
