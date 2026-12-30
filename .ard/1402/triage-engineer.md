---
role: engineer
status: done
attempt: 1
size: S
risk: low
areas: [protected-paths]
blocked_by: [{issue: 1397, kind: overlap, why: "same go.mod and Go image pin bump to 1.27.5"}, {issue: 1400, kind: overlap, why: "same go.mod and Dockerfile pin edits"}, {issue: 1401, kind: overlap, why: "same go.mod and Dockerfile pin edits"}]
---
Bumps the Go toolchain from 1.27.4 to 1.27.5 in go.mod and the pinned golang base images, which fixes the reachable net/http advisory. Size S, risk low, though the Dockerfile edits are in protected paths and need human approval.

## Open issues
- Sibling stdlib CVE issues 1397, 1398, 1400 and 1401 plan the same bump. A maintainer may prefer to merge them into one change.
- The worker must look up the new image digest itself; the plan does not supply one.
