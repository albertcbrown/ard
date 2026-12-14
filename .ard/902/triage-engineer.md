---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main: the job page still has no live log tail, prompt file or prompt header, so the plan stands unchanged. It tails a running job's log through the existing agent log source, adds a `prompt` file read from the bare clone's committed role prompt, adds a collapsible prompt header on the log view, and amends the proposal. Size L, risk medium because the UI reads the unredacted tail of a running job.

## Open issues
- The job record stores no config snapshot commit; the plan uses the executor handle's base commit and falls back to the clone's refs with a note. The worker must verify that this is the commit the config was loaded from.
- The user message cannot be fully rebuilt (network line and worker roles are not stored), so the view marks it as partly rebuilt.
- The default key for toggling the prompt header is undecided (`p` is the global pause key elsewhere); this also overlaps the key-map work in #869 and #871.
- Issues #903 and #871 edit the same UI files (keys.go, help.go, jobpage.go), so expect rebase overlap.
