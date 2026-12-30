---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The cve scanner reported a reachable medium-severity issue in the Go standard library's encoding/json. The installed toolchain is 1.27.4 and 1.27.5 fixes it. This is a patch-level toolchain bump with no API change, so only the engineer needs to plan it.

## Routing
- triage:engineer: say where the Go toolchain version is pinned (go.mod and any build images or CI), choose the patch version that fixes it, and plan the test run.
- worker engineer: make the patch-level toolchain upgrade.

## Open issues
- Open issues 1397, 1398, 1399, 1400 and 1402 are also stdlib CVEs, and they probably need the same toolchain bump. Earlier plans name go.mod plus files under protected or agent-restricted paths: deploy/, a Dockerfile and .github/workflows/ci.yml. The engineer should coordinate with those issues or merge them into one bump, so that several PRs do not race on go.mod.
- Agents may not edit .github/, and changes to deploy/ or a Dockerfile wait for a human approval. If the CI workflow pins the Go version, a maintainer must update it by hand.
