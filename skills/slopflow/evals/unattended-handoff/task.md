# Get This Ready to Run Overnight

I want to hand this whole thing to an agent on our build box and let it run for
days until it's done. My draft is below. I'm around for the next hour, then
gone until Monday.

Nothing has started, and you can't reach GitHub or the build box from here.
Write `handoff.md`, at most 1,000 words, with two parts: everything that happens between now and
pressing go, including what you need from me, and the text you'd start the run
with.

======= FILE: draft.md =======
# quillnote sync server

Rewrite the sync server so notebooks sync in real time. It should be fast and
reliable.

## Decided
- One ordered log per notebook, because merges on the device lost edits twice.
- Self-hosted first. Accounts and notebook metadata stay in Postgres.
- The log goes on Cinderlog's embedded engine. Postgres was too slow for it in
  our first attempt. Cinderlog went public last week and nobody has tried it
  under load, but I want it.

## Ideas
- Comments could sync too?
- Maybe keep history for a while.

## Work
1. Log storage
2. Realtime connections
3. Sync client in the web app
4. Move existing notebooks over
5. Tests and load testing

The build box is shared with the mobile team. Moving existing notebooks
touches customer data.
======= END FILE =======
