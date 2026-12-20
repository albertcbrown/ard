---
role: engineer
status: done
attempt: 1
---
Adds a remappable dashboard action that opens the controller log in the shared log viewport, and builds the Recent events hint from the effective key, dropping it when there is no log path. The plan has eight steps with tests and docs updates. Size M, risk low.

## Open issues
- The log page reads the last 1 MiB of the log file itself, because no existing source supplies it; a maintainer may prefer a different cap.
- Open issues 1226 and 1220 touch the same UI files, and 1261 edits command-center.md, so expect merge conflicts.
