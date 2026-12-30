---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The cve scanner found a Go standard library advisory in net/http/httputil that is fixed in Go 1.27.5. The fix is a patch-level toolchain bump recorded in go.mod, with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the fixed Go patch release, decide how go.mod pins it (go directive or toolchain line), and plan the govulncheck and make lint test run.
- worker engineer: Go toolchain patch upgrade in go.mod.

## Open issues
- Open issues 1397, 1399, 1400, 1401 and 1402 are also Go standard library advisories against go.mod. One toolchain bump to the highest fixed patch release may clear all of them. The engineer should check this and suggest linking or merging them so that several PRs do not edit the same go.mod line.
- The worker environment and CI must have the new Go patch release available. If a build image outside go.mod pins the Go version, a maintainer may need to update it.
