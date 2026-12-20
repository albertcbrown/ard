---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against the code on main: it adds a 5-minute refresh of blocked-by edges for open waiting issues inside the mirror poller, so the triage tick gains no GitHub call. It comes with poller tests, a GitHub fake test and an update to the proposal's mirror paragraph. Size S to M, risk low.

## Open issues
- The slow-timer option was chosen over a gate-side live re-read; a maintainer who prefers the other should say so.
- Issue #1269 also edits the mirror and docs/proposal.md, so the two pull requests may conflict.
- The proposal's mirror paragraph is a single very long line, so the doc edit should be a small, targeted replacement of the sentence about when blocked-by edges are read.
