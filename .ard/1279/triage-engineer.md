---
role: engineer
status: done
attempt: 1
---
Plans a 5-minute refresh of blocked-by edges for open waiting issues inside the mirror poller, so it runs off the triage tick and needs no gate change. It includes tests with a stub reader and the GitHub fake, and a proposal update. Size S to M, risk low.

## Open issues
- Issue #1269 also touches the mirror and the proposal's dependency paragraphs, so the two pull requests may conflict in docs/proposal.md.
- The plan picked the slow-timer option over a gate-side live re-read; a maintainer who prefers the other should say so.
