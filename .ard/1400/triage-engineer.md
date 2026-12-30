---
role: engineer
status: done
attempt: 1
size: S
risk: low
areas: [protected-paths]
blocked_by: [{issue: 1397, kind: overlap, why: "its plan makes the same Go 1.27.5 bump in go.mod and the same Dockerfiles"}]
---
Bumps the Go toolchain from 1.27.4 to 1.27.5 in go.mod and the pinned build images, then confirms with govulncheck that the advisory is gone. Size S, risk low.

## Open issues
- Issue 1397 plans the identical bump, so this one should run after it; if it has merged, this issue may need no code change.
- Dockerfile and deploy/agent/Dockerfile are protected paths, so the PR needs human approval.
