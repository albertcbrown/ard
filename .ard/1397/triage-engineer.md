---
role: engineer
status: done
attempt: 1
size: S
risk: low
areas: [protected-paths]
---
Bumps the Go toolchain from 1.27.4 to 1.27.5 by updating the pinned golang image tag and digest in the Dockerfiles and the go directive in go.mod. Size S, risk low.

## Open issues
- The root Dockerfile and deploy/agent/Dockerfile are merge-protected, so the pull request needs human approval.
- The worker must read the new image digest from the registry. The plan does not supply one.
- Sibling issues 1398 to 1402 are probably fixed by the same bump. The worker should confirm with govulncheck.
