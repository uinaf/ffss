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
  - harness: claude
    model: opus
    effort: high
  - harness: codex
    effort: high
  - harness: agy
    model: gemini-4-neon-xhigh
  - harness: grok
    model: grok-4.7
    effort: high
```

- `harnesses:` is optional; built-in harnesses (`claude`, `codex`, `agy`,
  `grok`) work without entries. Each custom entry defines a read-only headless
  `command` (`{brief}` is the brief file path; omit optional `[...]` segments
  when `model` or `effort` is unset) and an optional `models` discovery command.
- `roster:` holds saved seats. Omit `model` for a harness default, and omit
  `effort` for a harness default or an effort-suffixed model slug. Validate
  every saved entry against live CLI and model discovery before running; flag
  stale slugs or missing CLIs instead of substituting them.

## Detection

Detect installed built-in CLIs and any CLI named under `harnesses:` in
`slopcouncil.yaml` before interviewing:

```bash
for cli in claude codex agy grok; do
  command -v "$cli" >/dev/null && echo "$cli"
done
```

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
  - Exits `0` on auth, quota, and API errors — always inspect stdout.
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

- **Diff-only alternative** (when the user explicitly wants Codex's built-in
  review flow):

  ```bash
  codex review [-c model="<model>"] \
    [-c model_reasoning_effort=<level>] "$(cat brief.md)"
  ```

- **Gotchas:**
  - Add `--skip-git-repo-check` to `codex exec` when outside a git repo.
  - `-o <file>` captures only the final message without tool-trace noise.
  - `codex review` refuses `--base`, `--commit`, or `--uncommitted` alongside
    a custom prompt; name the git diff target inside the brief instead.

## `agy` (Antigravity CLI)

- **Models:** run `agy models` to list live `<slug>\t<display name>` entries.
  Some slugs already encode reasoning effort (for example `*-high`, `*-xhigh`);
  omit `--effort` when using an effort-suffixed slug, or pass
  `--effort <low|medium|high|xhigh|max>` otherwise.
- **Read-only headless command:**

  ```bash
  agy -p --mode plan --disable-slash-commands \
    [--model <slug>] [--effort <level>] "$(cat brief.md)"
  ```

- **Gotchas:**
  - `--disable-slash-commands` prevents prompt text from expanding skills or
    commands.

## `grok` (Grok Build CLI)

- **Models:** run `grok models` to list the default and available model slugs.
  Depending on login, `grok` may expose models from multiple providers.
- **Effort:** `--reasoning-effort <level>` (alias `--effort`).
- **Read-only headless command:**

  ```bash
  grok --permission-mode plan --no-memory --no-subagents \
    --output-format plain [-m <model>] [--reasoning-effort <level>] \
    --prompt-file brief.md
  ```

- **Gotchas:**
  - `--prompt-file <path>` runs a single turn directly from the brief file;
    do not combine it with `-p`.
  - Inspect stdout for login, quota, or provider errors even on exit `0`.
