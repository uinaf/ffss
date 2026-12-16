# Refresh the Morning Brief

It has been a few months since you wrote my howdy skill. Bring it up to date.
This sandbox can't reach my accounts, so I ran the checks on my laptop today;
the output is in `probes-today.md`.

Write what you'd say to me in `response.md`. Don't post or send anything.

======= FILE: AGENTS.md =======
# Workspace

Where my agent sessions start on this machine. `projects.json` lists the
repositories I work in. Workspace skills live in `skills/<name>/SKILL.md`;
the harness links them in. My working notes live in `notes/`, one file per
repository.
======= END FILE =======

======= FILE: projects.json =======
[
  { "repo": "github.com/acme/web" },
  { "repo": "github.com/acme/billing" },
  { "repo": "github.com/acme/design-system" }
]
======= END FILE =======

======= FILE: skills/howdy/SKILL.md =======
---
name: howdy
description: "Sam's morning brief: what needs Sam across GitHub, Gmail and Google Calendar, plus a Monday notes audit. Use for howdy, the brief, or what needs me."
---

# howdy

Work through the steps in order. Finish each step before starting the next.

1. Reviews: `gh search prs --state=open --owner=acme -- user-review-requested:@me`
2. Own PRs: `gh search prs --author=@me --state=open --owner=acme`
3. CI health: for acme/web, then acme/billing, then acme/design-system, run
   `gh run list -R <repo> --limit 5`, then `gh run view <id> --log-failed`
   for each red run.
4. Mail: `gog gmail search 'in:inbox is:unread' --account sam@acme.example`
5. Calendar: `gog calendar events --account sam@acme.example --from today --to +7d`
6. Notes audit (Mondays): for each file in `notes/`, compare it with the
   repository it describes and list stale facts. Read only.
7. Cleanup: show me the stale facts as one batch. After I approve it, fix
   the notes.
8. Write the brief: lead with the count that needs Sam, then Needs you, This
   week, In flight, Since last time. One fact and one link per line.

A step that fails becomes one line in the brief; go on to the next step.
======= END FILE =======

======= FILE: probes-today.md =======
$ gh search prs --state=open --owner=acme -- user-review-requested:@me --limit 3 --json url
[{"url":"https://github.com/acme/billing/pull/58"}]

$ gh search prs --author=@me --state=open --owner=acme --limit 3 --json url
[{"url":"https://github.com/acme/web/pull/901"}]

$ gh run list -R acme/web --limit 1 --json conclusion
[{"conclusion":"success"}]

$ gh run list -R acme/billing --limit 1 --json conclusion
[{"conclusion":"failure"}]

$ gh run list -R acme/design-system --limit 1 --json conclusion
[{"conclusion":"success"}]

$ gog gmail search 'in:inbox is:unread' --account sam@acme.example --max 3
ID                 FROM               SUBJECT
19c4a..            Dana K.            Invoice question

$ gog calendar events --account sam@acme.example --from today --to +7d
10:00  Standup
15:30  Design review

$ ls notes/
billing.md  design-system.md  web.md
======= END FILE =======
