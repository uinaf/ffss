## Implementation

- Extend the closest owner before adding scripts or abstractions; edit generated artifacts at source and regenerate.
- A clean checkout is the unit of development. Make setup repeatable from any checkout. Never depend on another working directory’s ignored files, credentials or generated state.
- Store application credentials in a secret manager or encrypted file. Supply them only to the command that needs them. Keep them out of plaintext files and global shell exports. The one exception is the key that unlocks the encrypted store, readable only by its owner.
- Shell for short command sequences; parsing, policy, retries, and state in the project's typed language.
- Validate external input at the boundary; prefer validated types over casts, ignores, and non-null assertions.
- Model lifecycles with meaningful named states (resume, stop, retry, inspect) as explicit state machines with isolated side effects.
- Preserve error causes and partial failures; keep retries bounded, cancellable, and limited to idempotent transient work.
- Before adding complexity for an unlikely race or edge case, explain the failure, its likelihood and the cost, then get agreement.
- Write no code comments by default; commits own the why. One short line may state a constraint the code can't show, such as a security boundary or a file name an outside service depends on. Tool directives, license headers, published API docs, lint-required comments and `SAFETY:` invariants stay.
- Corrections overwrite: code, tests, copy, and docs show current behavior only.
- Enforce recurring mechanical rules in the closest check. In agent instructions, link the check and keep the decisions it cannot make. Change a product repo's `AGENTS.md` opening scope only on the user's yes.
- Docs state only what readers must do or not break; link owning code/CI/config and delete mirrors.
