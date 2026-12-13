---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds the Rust (Cargo) stage of the lts scanner's outdated-direct-dependencies check. It builds on the shared outdated.jq that the Go stage already added to the built-in lts role. The change stays inside the built-in scanner role, its tests and fixtures, and the proposal paragraph, so the engineer can plan it and implement it directly.

## Routing
- triage:engineer: plan the Cargo.toml and Cargo.lock parsing, workspace handling, the sparse-index queries, the 0.x semver major rule, the fail-closed paths and the recorded index fixtures.
- worker engineer: change the scanner script and jq, add fixture tests under internal/roles/, and update the lts row and paragraph in docs/proposal.md.

## Open issues
- The Go stage has landed (the built-in role already has outdated.jq and gomod.jq), so nothing blocks this issue.
- Open sibling issues 878, 879, 880, 881, 883 and 884 edit the same files (the lts scan script, its Dockerfile, the lts tests, CAPTURE.md and docs/proposal.md). Expect merge conflicts, so it helps to land these one at a time.
- The live copy under .ard/scanners/lts/ is protected and must not be edited here. A maintainer copies the built-in role there in a separate PR after merge.
- The index is a network input. The engineer worker has network access, which it can use to record fixtures. Unit tests must stay offline.
- Only one triage role (engineer) exists in this repository. No product-manager, architect or designer role is available to weigh in.
