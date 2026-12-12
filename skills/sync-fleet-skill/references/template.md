# Generated fleet skill

Write `SKILL.md` and `references/maintain.md` inside `<skills>/fleet/`.

## `SKILL.md`

- **Frontmatter:** `name: fleet`, a `description` leading with what it does
  and its triggers (a heavy build, another OS, a device, more builds than the
  local limit, `fleet maintain`), and `disable-model-invocation: true` when
  invoke-only (also write `agents/openai.yaml` with
  `policy.allow_implicit_invocation: false`).
- **Route:** table or decision list from job kind to host with how to reach
  it: edit loop, heavy build, full suite, each OS, simulators, each device,
  untrusted code.
- **Limits:** per host, as starting points to tune against live load; record
  any change that sticks.
- **Rules:** wake steps, quiet hours, shared machines, and who starts sessions
  where. Run untrusted code only where allowed.
- **Cleanup:** stop what you started and remove your own worktrees, emulators,
  and scratch on every host. Confirm a lease, VM, or remote job is gone via
  readback (list or status). Report an unconfirmed one as open, re-check a
  bounded number of times, then hand it to the user.
- **Upkeep:** one line noting that a dead host, new machine, or moved device
  requires running `sync-fleet-skill` in Update mode.

## `references/maintain.md`

Runs `fleet maintain`, one section per step:

1. **Health:** every host up, reachable, and free of alerts. Reuse the host’s
   read-only diagnostics by reference. Keep unverified checks separate from
   failures. A brief can read this section without waking hosts or applying fixes.
2. **Drift:** config and toolchains against what the user declared.
3. **Updates:** apply only what interrupts nobody; list the rest.
4. **Disk:** hosts past a threshold; delete only stale, regenerable caches.
5. **Checkouts:** stale worktrees and clones with no uncommitted work, no
   unpushed branch, and no active process.
6. **Needs the user:** reboots, OS upgrades, deletes beyond caches, waking
   shared machines.

Report one row per host; done when every red cell has a fix, an issue, or a
pending item for the user.
