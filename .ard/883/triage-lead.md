---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds an outdated-direct-dependency check for PHP Composer manifests to the built-in lts scanner. It reuses the shared outdated.jq contract that the Go stage already added. The engineer worker implements it, following a plan from the engineer triage role.

## Routing
- triage:engineer: plan the Composer parsing (lockfile path and Packagist fallback), the pinned Composer install in the scanner Dockerfile, the recorded fixtures, the fail-closed tests and the docs/proposal.md update.
- worker engineer: scanner script, jq, Dockerfile, fixture tests and the docs change, all under internal/roles/ and docs/.

## Open issues
- Sibling stages #878, #879, #880, #881, #882 and #884 edit the same files (scan, Dockerfile, lts_test.go, CAPTURE.md, docs/proposal.md). Expect merge conflicts if these stages run at the same time, so serialising them may help.
- Changes to the built-in Dockerfile for the scanner image may need extra review. Copying the role to .ard/scanners/lts/ stays a separate maintainer PR.
- The worker needs network access to capture Composer and Packagist fixtures. The engineer worker has network access.
