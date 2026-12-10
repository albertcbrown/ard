---
role: engineer
status: done
attempt: 1
---
Adds an `n` key to the command center. It wakes a selected loop at once, or, after a y/N prompt, forces one scanner to run once through a one-shot set in the scanner loop, with the pause, limits and `max_open` gates still applying. The plan has eleven steps across the scanner, snapshot, servecmd and ui packages plus the docs. Size L, risk medium.

## Open issues
- The snapshot has no per-scanner last-run data yet, so the plan adds a `Scanners` view and an optional last-run source. A maintainer may prefer a different shape.
- `n` in the timeline (view 4) acts only on rows that name a loop; scanner rows there are not specified by the issue.
