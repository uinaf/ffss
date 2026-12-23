# Code

Clean only what the diff added, unless asked for more.

- **Comments:** delete them; move a needed why into the commit message. Keep
  tool directives, license headers, published API docs, comments a lint rule
  requires, `SAFETY:` comments for invariants no code or test enforces, and
  one short line for a constraint the code can't show, such as a security
  boundary or a file name an outside service depends on.
- **Tombstones:** names, user-facing copy, logs, and messages that mention
  removed or rejected behavior. Delete them.
- **TODOs:** delete them. A ticket owns the work; without one, list it in
  the report as a possible follow-up.
- **Unreachable branches and speculative guards:** delete branches added "for
  completeness", redundant null checks, defensive casts, and fallback chains
  for states the type system or caller already rules out; explain in the
  commit message.
- **Single-use pass-throughs:** inline a helper or wrapper the diff added for
  one call site when it hides no complexity and establishes no boundary.
- **Exported options and accepted inputs** are public contracts even when
  ignored here: keep them and report removal as separate scope. Rename lying
  internal names; report lying public names.
- **A pattern hiding a real defect** (a swallow masking a reachable failure)
  is a finding to report.
