---
role: engineer
status: done
attempt: 1
---
Plans the job-page live log tail through the existing agent log source, a new `prompt` file served from the bare clone's committed role prompt, a collapsible prompt header on the log view, and the proposal amendment. Eight steps with fake-source tests and goldens. Size L, risk medium because the UI reads the unredacted tail of a running job.

## Open issues
- The job record stores no config snapshot SHA; the plan uses the executor handle's base commit as the snapshot ref and falls back to the clone's refs with a note. The worker must verify that this is the commit the config was loaded from.
- The user message cannot be fully rebuilt (network line and worker roles are not stored on the job), so the view marks it as partly rebuilt.
- The default key for toggling the prompt header is undecided (`p` is the global pause key elsewhere); also overlaps the key-map work in #869 and #871.
- Parts B, D and E edit the same pages, so expect rebase overlap.
