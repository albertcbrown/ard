---
role: engineer
status: done
attempt: 1
---
Adds a `t` key that opens a retry prompt for a failed issue. On yes, the existing hold function removes the executor-failed label through the effect layer, with a new release-only case. The plan has six steps with tests and a docs update. Size M, risk low.

## Open issues
- The snapshot carries no failure cause, so the prompt leaves out the last failure reason. Showing it needs a later change.
- Help text overlaps with #743, which has not landed; whichever PR lands second resolves the conflicts in the UI files.
- No key clash was found for `t` against the planned f/F, / and R keys.
