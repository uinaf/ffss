---
name: sync-fleet-skill
description: "Create or update a private fleet skill for machine routing and maintenance."
disable-model-invocation: true
---

# Sync fleet skill

Write a `fleet` skill for one user's machines from authorized live evidence. The generated skill names their hosts, addresses, and accounts, so it
lives only in their workspace. This skill stays generic; so does anything you
write outside that workspace.

| Ask | Mode |
| --- | --- |
| no fleet skill yet, or "start over" | [Write](#write) |
| a fleet skill exists | [Update](#update) |

## Write

1. **Locate.** Find the workspace and its skills directory from its agent
   guide, else the harness's project skills directory. Target
   `<skills>/fleet/`. If the workspace is pushed anywhere public, add
   `<skills>/fleet/` to its `.gitignore` and confirm with `git check-ignore`, or
   use a path outside the repository. Say which. Dependency and build folders
   are ignored too, but a reinstall deletes them.
2. **Inventory.** Read what this machine shows before asking: OS, cores, and
   memory; SSH config hosts; tailnet peers; remote-build or lease CLIs on
   `PATH`; host and agent diagnostics in setup guides and task runners;
   declared hosts, service paths, active workloads and attached devices.
   Reuse existing diagnostics and compare observed routes with their owners. Every
   question's options come from this inventory.
3. **Interview.** One question at a time: the decision, options from the
   inventory, and a recommendation. Lead with the question; follow with the
   inventory in a line or small table. Ask the first now and hold the rest
   until answered; write no routing on guessed hosts. Skip what the inventory
   settles and state it instead. In order:
   1. Hosts: which machines count. Run step 4 (Probe) before question 2 so
      later options use probe output.
   2. Roles: which jobs each host takes (edit loop, heavy build, full suite,
      another OS, simulators, devices).
   3. Rules: who may start what where; sleeping, shared, or off-limits hosts.
   4. Untrusted code: where a stranger's repo may run, and where never.
   5. Limits: concurrent builds, simulators, or emulators per host.
   6. Devices: phones, TVs, and emulators, and their host.
   7. Needs the user: reboots, OS updates, deletes, waking shared machines.
   8. Invocation: auto-invoked mid-task (recommended) or invoke-only
      (`disable-model-invocation: true` and `allow_implicit_invocation: false`).
4. **Probe**, once the Hosts answer is in. Reach each host and device
   read-only, all in parallel: `uname` or `ver`, core count, free disk,
   toolchain versions, attached devices and available memory. Distinguish
   service reachability from host health. Avoid probes that start a daemon
   or wake a device.
   Run existing diagnostics only after confirming they are
   read-only. Record the command, working directory, exit codes and scope.
   Wake a sleeping host only when allowed. Done when every host
   has a probe result, or the user decided on its failure (fix now, drop, or
   keep marked unverified). A host checked by the user counts when they paste
   its output.
5. **Write** the generated skill using [template.md](references/template.md).
6. **Report:** the path, each host with its probe result, and what stays
   unverified.

## Update

1. Read the generated skill, then redo Inventory and Probe for every host and
   device, including ones nobody complained about.
2. Classify each difference as **drift**:
   - host offline, renamed, or gone (distinguish a long outage from sleep);
   - new host or device;
   - capacity change (cores, memory, disk pressure, toolchain versions);
   - device moved to another host;
   - retired service, identity binding, diagnostic or documentation link;
   - observed access path differs from the declared one;
   - multi-call checks the lead runs itself instead of in subagents.
3. For a refresh, fix drift in place while keeping the user's own edits.
   For inspection alone, report findings without edits. Recheck changed
   instructions against the [template](references/template.md).
   - Record probe facts: dead host marked unavailable, device on new host,
     updated capacity.
   - Separate transient load, sleep and authentication failures from retired
     hosts. Move jobs only to eligible hosts with the same role and trust.
     Leave credentials, permissions and infrastructure untouched.
   - Take a new host's role to the user as one [Interview](#write) question;
     route to it only as pending that answer.
   - Propose a limit scaled from the probe for a capacity change.
4. **Report** one row per host: state, drift, and what you changed or left for
   the user. Done when every host in the skill and inventory has a fresh probe
   result or a pending question.
