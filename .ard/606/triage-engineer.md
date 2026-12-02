---
role: engineer
status: done
attempt: 1
---
Keeps git's scrubbed porcelain rejection reason in push errors and classifies GitHub's server-side pack, unpack and ref-lock failures as transient, so close-out retries them instead of failing the job. The plan also updates the retry text in `docs/proposal.md`. Size M, risk low to medium.

## Open issues
- Capping concurrent pushes per repo is left out as a separate issue.
- A bare `[remote rejected]` with an unknown reason stays unclassified, because it may be a permanent rejection. A maintainer can decide whether to retry it once.
