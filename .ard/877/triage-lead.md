---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds an outdated-direct-dependency check for Go modules to the built-in lts scanner, along with the shared finding, fingerprint and fail-closed logic that later language stages will reuse. The work stays inside the built-in scanner role, its fixtures and tests, and the proposal doc, so it goes to the engineer for planning and implementation.

## Routing
- triage:engineer: plan the change to the scan script, jq programs and fixtures under internal/roles/scanners/lts/ and internal/roles/testdata/lts/, the fail-closed paths and the proposal doc update.
- worker engineer: script and test changes, with recorded tool output as fixtures. Unit tests do not use the network.

## Open issues
- The live scanner copy under .ard/scanners/lts/ is a protected path. Once this merges, a maintainer must copy the built-in role there in a separate pull request.
- This is the only triage role in the repository, so the engineer's plan also covers the cross-stage design of the shared contract. Later language stages will build on it.
- At runtime the scanner needs network access to the Go module proxy and checksum database. Unit tests must use fixtures only.
