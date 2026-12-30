---
role: engineer
status: done
attempt: 1
size: S
risk: low
areas: [protected-paths]
blocked_by: [{issue: 1397, kind: overlap, why: "same toolchain bump in go.mod and the Dockerfiles"}, {issue: 1398, kind: overlap, why: "same toolchain bump in go.mod"}, {issue: 1400, kind: overlap, why: "same toolchain bump in go.mod and the Dockerfiles"}]
---
Bumps the Go toolchain from 1.27.4 to 1.27.5 in go.mod and the pinned golang image in the Dockerfiles, which fixes the reachable encoding/json finding. Size S, risk low; the root and deploy Dockerfiles are merge-protected, so a human approves the PR.

## Open issues
- Issues 1397, 1398 and 1400 plan the same bump. Merge one first, or combine them, to avoid conflicts on go.mod and the Dockerfiles.
- The worker must look up the new image digest itself, with network access.
- The CI workflow reads the Go version from go.mod, so it needs no change.
