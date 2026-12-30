---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The cve scanner reported a reachable Go standard library vulnerability in net/http. The fix is a patch-level Go toolchain bump from 1.27.4 to 1.27.5 with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the fixed toolchain version, how the repository pins it (go.mod currently declares only go 1.27 with no toolchain line), and the test and govulncheck run.
- worker engineer: toolchain pin update; the worker has network access to fetch the new toolchain.

## Open issues
- Issues 1398 to 1402 are sibling stdlib CVE findings from the same scan. They probably share the same fix, a toolchain bump. The engineer should check whether 1.27.5 also fixes them, so that the bumps are not done twice or in conflict.
- If the toolchain is also pinned in the build image or CI, those files (Dockerfile, Jenkinsfile, deploy/) are merge-protected, and a pull request that changes them will wait for a human approval.
