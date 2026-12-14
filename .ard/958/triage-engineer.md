---
role: engineer
status: done
attempt: 1
---
Plans a docs-only edit of the onboarding runbook: replace the false "no token cap" paragraph with the real per-day token setting as the code enforces it, and drop the stale caveats for the Kubernetes executor, the shared roles repository and the PAT note after checking each against the code. Size S, risk low.

## Open issues
- The cluster caveat is the least certain: the executor is merged, but the worker should claim only what the proposal states about live cluster jobs.
- The token-cap wording should match the row already merged in configuration.md.
