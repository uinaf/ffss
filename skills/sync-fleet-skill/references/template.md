# Generated fleet skill

Write `SKILL.md` and `references/maintain.md` inside `<skills>/fleet/`.

## `SKILL.md`

- **Frontmatter:** `name: fleet`, a `description` leading with what it does
  and its triggers (a heavy build, another OS, a device, more builds than the
  local limit, a maintenance request), and `disable-model-invocation: true` when
  invoke-only (also write `agents/openai.yaml` with
  `policy.allow_implicit_invocation: false`).
- **Route:** table or decision list from job kind to host with how to reach
  it: edit loop, heavy build, full suite, each OS, simulators, each device,
  untrusted code.
- **Limits:** per host, as starting points to tune against live load; record
  any change that sticks.
- **Rules:** wake steps, quiet hours, shared machines, and who starts sessions
  where. Run untrusted code only where allowed.
- **Keep the lead free:** write this rule into the skill. Hand every read
  that takes several calls to a background subagent, all launched together,
  without asking. Give each its section, scope and a read-only limit. Run
  single-call reads directly. The lead talks to the user, merges findings and
  makes every shared change. Without subagents, run the same reads in the
  background.
- **Cleanup:** stop what you started and remove your own worktrees, emulators,
  and scratch on every host. Confirm a lease, VM, or remote job is gone via
  readback (list or status). Report an unconfirmed one as open, re-check a
  bounded number of times, then hand it to the user.
- **Upkeep:** one line noting that a dead host, new machine, or moved device
  calls for refreshing the skill from live evidence.

## `references/maintain.md`

For an explicit maintenance request, open with the order of work:

1. **Read pass:** start every read-only check together. List the subagent lanes
   in a table: one per multi-call check or independent host, and which ones a
   health-only pass launches.
2. **Write pass:** only what needs no approval, with one writer per host and all
   hosts at the same time.
3. **Approved work:** the lead agent itself runs each approved reboot, OS
   update, delete and change to a shared or live service, one at a time. Never
   hand these to a subagent.

Then one section per kind of work:

- **Health:** every host up, reachable, and free of alerts. Reuse the host’s
  read-only diagnostics by reference. Keep unverified checks separate from
  failures. A brief can read this section without waking hosts or applying fixes.
- **Drift:** config and toolchains against what the user declared.
- **Updates:** apply only what interrupts nobody; list the rest.
- **Disk:** hosts past a threshold; delete only what the user allowed.
- **Checkouts:** stale worktrees and clones with no uncommitted work, no
  unpushed branch, and no active process.
- **Needs the user:** the approval limits in the user's own words, never
  widened. Without any: reboots, OS upgrades, every delete, and waking shared
  machines.

Report one row per host; done when every red cell has a fix, an issue, or a
pending item for the user.

## Intent and placement

Lead with the outcomes the user asks for in ordinary language. Infer the
narrowest task from the request and context. Never require a command, ask
the user to choose a lane or present a command menu. Keep executable probes
in the agent's references.

- Availability or capacity questions read live inventory. Connectivity
  questions trace the affected client path. Drift questions compare
  evidence with declarations. All three stop at findings.
- Build and test requests trigger placement without another user step.
  Filter by trust, authorized identity, OS, architecture, toolchain,
  device and access first. Compare fresh load per core, memory pressure,
  free disk, active builds, CI, emulators and leases on eligible targets.
  Prefer a compatible warm cache or clean existing checkout only as a
  tie-breaker. Check ownership and capacity again before dispatch.
  If no eligible target is free, defer or give the blocker.
- Cleanup requests authorize only the named scope. Full maintenance
  requires an explicit maintenance request. Immediately before disruptive
  work, check active sessions, terminal jobs, builds, CI, devices,
  worktrees and leases on the target and its dependents. Defer if busy
  or uncertain. Preserve original power state and verify recovery.
- Trace only configured hops: client, network, proxy, tunnel, guest,
  service and identity. Distinguish expected authentication challenges
  from successful authenticated access. Never start services to probe
  them. Report the first failed hop and what remains unverified.
- Use the user's inventory and existing checks as sources of truth.
  Keep temporary load, sleeping hosts and probe failures in the report,
  not in routing policy. Briefs consume actionable findings once and
  describe the next action in plain language.
