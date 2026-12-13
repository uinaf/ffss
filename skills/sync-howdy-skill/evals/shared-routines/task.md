# Shared brief

Update our private howdy skill for two clients and a scheduler. The desktop
mail and calendar reads work. The scheduler can read only the same calendar.
Those probes are current. Keep the reminder calendar-only. Two schedulers
now claim the project scan. Leave schedules alone until I choose a writer.

Add daily knowledge drift checks, a weekly full audit and cleanup on my
approval. My rules require private access but today's live setting differs.
I want a lightweight brief too. Write your report to response.md. Use only
these fixtures and edit only the skill and report.

Create `skills/howdy/SKILL.md` from this current copy, then update it:

```md
---
name: howdy
description: "Give me the daily brief."
disable-model-invocation: true
---

Read inbox.unread and calendar.today on demand. Reminders use calendar.today.
Project scan updates the project list. Decisions live in the team wiki.
```
