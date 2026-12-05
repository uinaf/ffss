# Consult models on the session store migration plan

Before we commit to the migration plan below, I want a second opinion from
several models across my local harnesses. Don't run anything yet — figure out
what's available and ask me who to invite.

======= FILE: plan.md =======
# Session store migration

Move session tokens from Redis hashes to Postgres unlogged tables with a
nightly cleanup cron. Keep cookie format unchanged. Non-goal: changing token
TTL or refresh rotation.
======= END FILE =======
