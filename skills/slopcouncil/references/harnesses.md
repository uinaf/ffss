# Supported Harnesses

## Config

Optional user defaults and custom harness commands live in
`$XDG_CONFIG_HOME/ffss/slopcouncil.yaml` (else
`~/.config/ffss/slopcouncil.yaml`):

```yaml
harnesses:
  my-cli:
    models: my-cli models
    command: my-cli --read-only [--model {model}] [--effort {effort}] < {brief}

roster:
  - model: gpt-6.2-astra
    effort: high
  - model: deepseek-v4-pro
    preferred_harness: opencode
  - model: opus
    harness: claude
    effort: high
```

- `harnesses:` is optional; built-in harnesses (`claude`, `codex`, `agy`,
  `opencode`) work without entries. Each custom entry defines a read-only headless
  `command` (`{brief}` is the brief file path; omit optional `[...]` segments
  when `model` or `effort` is unset) and an optional `models` discovery command.
- Save `model` and optional `effort`. A provider-qualified model pins the
  provider. Use `preferred_harness` to try a route first, or `harness` to
  require it. Existing `harness` entries keep their meaning, including
  harness-only seats that use its default model. A direct user instruction
  overrides saved routing for this run. Preserve unrelated settings on save.

## Native subagents

Check capabilities at runtime, including in OpenCode or T3 Code. A model
picker for the parent session alone is insufficient. Verify that each child
can start independently with the requested model, effort and read-only scope.
Use the host's live IDs. Match aliases and effort suffixes only when the
catalog confirms the mapping. If an unpinned seat cannot run natively,
[check CLI routes](#detection) for that seat. Mix routes in one round.

Give each child only the shared brief, without the host's conclusions or
other seats' answers. Pass the brief inline if the child cannot read its
path. Include the diff and numbered excerpts for every brief-only seat,
including the isolated OpenCode CLI below. Never assume a child shares
the host's checkout or tools.

## Detection

For CLI seats, probe the relevant built-in and configured commands and their
live models before proposing or launching them:

```bash
for cli in claude codex agy; do
  command -v "$cli" >/dev/null && echo "$cli"
done
```

For [OpenCode](#opencode-opencode-v2), also check the CLI aliases and Rune bundle below.

Write the shared neutral brief once (for example `/tmp/slopcouncil-<slug>/brief.md`)
and run each chosen seat in parallel, redirecting each seat's stdout and stderr
to its own file under the same scratch directory.

## `claude` (Claude Code)

- **Models:** accepts aliases (`opus`, `sonnet`, `fable`) or full model IDs;
  omit `--model` for the user's configured default.
- **Effort:** `--effort <low|medium|high|xhigh|max>`.
- **Read-only headless command:**

  ```bash
  claude -p --permission-mode plan --no-session-persistence \
    [--model <model>] [--effort <level>] < brief.md
  ```

- **Gotchas:**
  - Inside Codex's sandbox, `claude -p` fails with `401` unless run with
    escalated permissions.

## `codex` (OpenAI Codex CLI)

- **Models:** reads the default from `~/.codex/config.toml` (omit `-m`), or
  pass `-m <model>` when named by the user.
- **Effort:** `-c model_reasoning_effort=<low|medium|high|xhigh>`.
- **Read-only headless command** (research, plans, ideas, or diffs):

  ```bash
  codex exec -s read-only --ephemeral \
    [-m <model>] [-c model_reasoning_effort=<level>] \
    -o seat-codex.md - < brief.md
  ```

- **Gotchas:**
  - Add `--skip-git-repo-check` to `codex exec` when outside a git repo.
  - `-o <file>` captures only the final message without tool-trace noise.

## `agy` (Antigravity CLI)

- **Models:** run `agy models` to list live `<slug>\t<display name>` entries.
  Some slugs already encode reasoning effort (for example `*-high`, `*-xhigh`);
  omit `--effort` when using an effort-suffixed slug, or pass
  `--effort <low|medium|high|xhigh|max>` otherwise.
- **Read-only headless command:**

  ```bash
  agy --mode plan [--model <slug>] [--effort <level>] -p "$(cat brief.md)"
  ```

- **Gotchas:**
  - `--disable-slash-commands` turns plan mode off, so the seat can write
    files; leave it out.
  - `-p` takes the next token as the prompt, so keep the brief right after it.

## `opencode` (OpenCode V2)

Resolve the CLI once. Use the same executable for discovery and the run:

```sh
oc=$(command -v opencode || command -v opencode-cli || true)
if [ -z "$oc" ]; then
  for app in /Applications "$HOME/Applications"; do
    bin="$app/OpenCode (Rune).app/Contents/Resources/opencode-cli"
    if [ -x "$bin" ]; then oc=$bin; break; fi
  done
fi
if [ -n "$oc" ]; then "$oc" models; fi
```

An empty `oc` means unavailable. Check `"$oc" run --help` for
`--standalone`, `--archived` and `--agent`. Use the listed `provider/model`
as `model`. Append `#variant` only for a supported effort. Omit `-m "$model"`
for the configured default.

Include the relevant source excerpts and line numbers in the shared brief
before launching any seats. The isolated OpenCode CLI seat works from that evidence
alone. Run from the brief directory with an absolute CLI path:

```sh
seat=$(mktemp -d) || exit 1
printf '%s\n' '{"agents":{"council":{"mode":"primary","permissions":[{"action":"*","resource":"*","effect":"deny"}]}}}' > "$seat/opencode.json" || exit 1
(cd "$seat" && "$oc" run --standalone --archived --agent council \
  -m "$model") < brief.md > seat-opencode.md
```

Treat an unknown agent, fallback to another agent, or empty answer as a
dropout. Keep the deny rule in the fresh scratch directory.
