---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The cve scanner found a medium-severity, unreachable standard-library advisory in Go 1.27.4 that is fixed in the 1.27.5 patch release. The fix is a patch-level toolchain bump (a toolchain line in go.mod, and the pinned Go image in the Dockerfile) with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the fixed Go patch release, list where the toolchain is pinned (go.mod, the Dockerfile's Go image and digest), and set out the test and govulncheck run.
- worker engineer: Go toolchain patch upgrade.

## Open issues
- Open issues 1397, 1398, 1400, 1401 and 1402 are sibling standard-library advisories from the same scan and probably have the same Go patch release as their fix. A maintainer may want to land one toolchain bump that covers them all, or close the others as duplicates once it merges.
- The CI workflows read the Go version from go.mod, so a toolchain line there also changes CI. The Dockerfile pins the image by digest, and the new digest has to be looked up on the network. The engineer worker has network access.
