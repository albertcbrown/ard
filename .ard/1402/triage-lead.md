---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The cve scanner flagged a reachable net/http vulnerability in the Go standard library, fixed in the 1.27.5 patch release. The fix is a patch-level toolchain upgrade with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm 1.27.5 as the fixed toolchain, find every pin of the Go version (go.mod and the golang base images in deploy/agent/Dockerfile and internal/roles/reviewers/security-review/Dockerfile, which currently pin 1.27.4 by digest), and set the test run.
- worker engineer: toolchain patch upgrade. It has network access, so it can resolve the new image digest.

## Open issues
- Open issues #1397 to #1401 are also stdlib CVEs, and #1397 and #1398 already have plans that touch go.mod and the Go image pins. These issues will probably be fixed by the same toolchain bump. The engineer should suggest dependencies, or a maintainer may combine them, so that parallel PRs do not conflict on go.mod and the Dockerfiles.
- Agents may not edit anything under .github/. The workflows read the Go version from go.mod, so they should not need a change. If one does, a person must make it.
