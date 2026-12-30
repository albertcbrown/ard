---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The cve scanner found a medium-severity, unreachable Go standard library advisory in mime/multipart that is fixed in the 1.27.5 toolchain patch release. The fix is a patch-level toolchain bump with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm 1.27.5 is the fixed release, pick where to pin the toolchain (go.mod and the pinned Go build images), and plan the test run.
- worker engineer: toolchain patch upgrade; it has network access, which it may need to resolve the new release and image digests.

## Open issues
- Issues 1397, 1398, 1399, 1401 and 1402 are sibling standard library advisories that all point at go.mod. One toolchain bump may fix several of them, and their plans touch the same files, so the engineer should check whether this issue overlaps or should wait on one of them.
- The Go build image is pinned to 1.27.4 in Dockerfile, deploy/agent/Dockerfile and internal/roles/reviewers/security-review/Dockerfile. Dockerfile and deploy/ are protected paths in .ard/config.yaml, so if the PR updates them it will wait for a human approval before merging.
