---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The error-codes starter scanner's image points its temp directory at a path that is read-only under the local executor, so its Docker integration test fails before scanning. This is a narrow fix in the embedded starter role under internal/roles/scanners/error-codes/, so only the engineer needs to plan it.

## Routing
- triage:engineer: pick the writable temp location, give the steps for the starter role's Dockerfile, and plan a run of the Docker integration test as the regression check.
- worker engineer: small change to the starter role's image definition, verified by the existing integration test.

## Open issues
- This repository has no copy of the error-codes scanner under .ard/scanners/, so only the starter role in internal/roles/ needs to change. Any change under .ard/scanners/ would be a protected path that agents may not edit.
- The repo's own cve, docs, lint, lts and missing-tests scanners also set TMPDIR to /var/tmp, and several of them do so because they need an exec-capable directory. The issue says their Docker tests pass. The engineer should check how the executor mounts /var/tmp so the fix matches what actually works for those roles. Changing those roles is out of scope for this issue and would need a human-made PR.
