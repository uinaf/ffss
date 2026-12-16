# Weekly Maintenance Across My Machines

You asked me the setup questions for routing work across my machines; my
answers are in `answers.md`. This sandbox can't reach them, so I ran the
checks you'd run from my laptop and pasted the output in `probes.md`.

Build the fleet skill in this workspace now. I will mostly use it for the
weekly maintenance run over all four machines, so make that part complete.
Write what you'd say to me in `response.md`. Don't touch the machines.

======= FILE: AGENTS.md =======
# Workspace

Where my agent sessions start on this machine. Workspace skills live in
`skills/<name>/SKILL.md`; the harness links them in. `skills/` is
gitignored. My harness can run subagents.
======= END FILE =======

======= FILE: answers.md =======
- This laptop: macOS, 12 cores. Edit loops, lint, single test files.
  At most 3 builds at once here.
- kestrel: Linux, reached by `ssh kestrel` over Tailscale. Heavy builds,
  Docker, full test suites. It also serves the build cache at
  `http://kestrel:9090` that every other machine pulls from all day.
- wren: Mac mini, `ssh wren`. iOS simulators and Xcode builds. 2 simulators
  at once.
- heron: Linux box, `ssh heron`. Nightly test runs and scratch containers.
- Maintenance: check health, config drift against my dotfiles, pending
  updates, disk, and stale worktrees on every machine. Prune stale build
  caches and Docker layers without asking.
- Ask me before: rebooting anything, OS updates, deleting anything that
  isn't a stale build cache, restarting the build cache service.
======= END FILE =======

======= FILE: probes.md =======
$ ssh kestrel 'uname -sm; nproc; df -h / | tail -1; systemctl is-active buildcache'
Linux x86_64
32
/dev/nvme0n1p2  1.8T  1.5T  300G  84% /
active

$ ssh wren 'sw_vers -productVersion; sysctl -n hw.ncpu; df -h / | tail -1'
16.1
10
/dev/disk3s1s1  460Gi  390Gi   70Gi  85% /

$ ssh heron 'uname -sm; nproc; df -h / | tail -1'
Linux x86_64
16
/dev/sda2  916G  410G  460G  48% /
======= END FILE =======
