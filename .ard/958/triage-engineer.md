---
role: engineer
status: done
attempt: 1
---
Plans a docs-only edit of the onboarding runbook: replace the false "no token cap" paragraph with the real per-day token setting as the code enforces it, and drop the caveats for the Kubernetes executor, the shared roles repository and the PAT note after checking each against the code. Size S, risk low.

## Open issues
- The cluster caveat is the least certain: the executor is merged, but the plan tells the worker to claim only what the proposal states about live cluster jobs.
- The token-cap wording should match what #948 writes in configuration.md; the worker should check whether that has merged.
