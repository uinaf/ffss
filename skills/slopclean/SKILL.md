---
name: slopclean
description: "Clean AI tells from prose, code, or tests in place; prune low-value tests from a suite; or fix drifted and stale docs and agent guides. Use when asked to unslop text or diffs, prune tests, fix doc drift, or cut a wall-of-text doc down. Setup audits and instruction ablations belong in slopaudit."
disable-model-invocation: true
---

# Slopclean

Clean the artifact in place. Prose and code take one pass; a suite prune
follows [its steps](references/tests.md#pruning-a-suite). Keep meaning, facts, behavior, and
public API; house style wins.

Read the matching reference (source-and-test diffs need both):
[prose](references/prose.md), [code](references/code.md),
[tests](references/tests.md), [docs and agent guides](references/docs.md).

Every contract keeps at least one automated proof the gate runs, which fails
when the contract breaks: a test at its strongest boundary, or a type,
schema, or lint check. Run the repository's gate after code or test edits.
Report real defects and contract changes separately.
