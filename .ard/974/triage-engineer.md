---
role: engineer
status: done
attempt: 1
---
Plans moving candidate selection in triage (including the gate fan-in and blocker reads), workers, reviewers, reviewfix and the merger's priority lookup onto the mirror, through a new priority-ordered `Candidates` query on the mirror. Every claim keeps its live re-read, and the docs/proposal.md paragraphs are updated. Size L, risk medium.

## Open issues
- The mirror has no creation time, so "oldest first" is ordered by issue number.
- The mirror holds no head or base refs for PRs until part 6, so the merger still lists open PRs live and only its priority search moves; the PR text must say so.
- Triage needs a "blockers known" flag on mirror items so the ready path can skip `BlockedBy` calls; the live call stays as a fallback for items whose edges are not yet read.
- docs/proposal.md is also edited by #957, so conflicts are possible.
