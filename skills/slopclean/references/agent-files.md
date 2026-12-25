# Agent guides, rules, skills and prompts

For writing a new one as much as for cleaning one. Write for the weakest model
that will load the file. Where a line belongs: [docs](docs.md#where-it-goes).

## What goes in

- Keep what the reader cannot see or would get wrong: an unwritten convention,
  the reason for a choice, a trap, an exact command, which check proves which
  change.
- Leave out what the code, config or `--help` shows, and general process such as
  "test your work".
- Put a limit that must hold every time in a permission, hook, linter or CI
  check. Keep one sentence in the file so the reader knows it.
- Put a rule that every task needs in the file that always loads. Put the rest in
  a skill or a linked file. Paste the lines a subagent needs into its brief.

## Each rule

- State the action with the exact name, path or value: "Run `pnpm test:unit` for
  one file." Name the wrong choice too when the reader is likely to make it.
- Keep a ban for a costly mistake, and give the action that replaces it.
- Use "if" for a real branch. Tie a link to a moment: "Before the first
  migration, read `docs/db.md`."
- Add the reason when it shows where the rule stops.
- Name the actions that need the user's yes, and the routine ones that do not.
- Use normal words and plain sentences. Leave out capitals for emphasis, "try
  to", "be thorough", "be concise" and terms you made up.
- Give the goal, the check that proves it and where to stop. Number the steps
  when their order matters.
- Ask for failed checks, deleted tests, skipped steps and assumptions in the
  report, whatever its length.

## With the other files

- State each rule once. Search the files that load together for a rule that
  disagrees. Fix one, or say which wins.
- Put the most important lines first. Some tools cut long files from the end.
- Move text that only some tasks need into a linked file, one link away.

## Skills

Make a skill manual by default: it loads only when the user names it. An
automatic skill adds its description to every session, and agents load it for
work that does not need it. Make it automatic only when all three hold:

- The user will not think of naming it.
- Missing it causes a real mistake.
- Its trigger is one exact event, such as "before opening a pull request". "When
  something fails" matches ordinary work.

| | Manual | Automatic |
| --- | --- | --- |
| `SKILL.md` | `disable-model-invocation: true` | leave the field out |
| Codex, `agents/openai.yaml` | `policy.allow_implicit_invocation: false` | leave the policy out |

- **Name:** the job. `write-release-notes` says more than `release`.
- **Description, manual:** one line that helps a person choose it.
- **Description, automatic:** what it does, "Use when" with the exact event, then
  the nearest request it should skip. Stay under 500 characters.
- **Body:** one job, and the facts, formats, scripts and traps the model lacks.
  The first screen is enough to start.
- **From elsewhere:** an agent may be unable to load a manual skill. Link the file
  another skill needs. In a generated file, write "ask the user to run it".

## Prove the edit

- Before you delete a line, name the behavior it held and why nobody needs it
  now. Length alone is no reason.
- Check that each path, command and link works.
- For a rule that matters, run the same real task with and without it, on each
  model that loads the file.
- For a skill, run one request that needs it, one near miss and one that names
  it. Read what loaded.
