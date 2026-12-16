---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The starter cve scanner script (under internal/roles/scanners/cve) should stop scanning ard's own state directory, the worktree directories and any nested git checkouts. It also needs a fixture test and a docs update. The change stays inside the starter scanner scripts and one paragraph of docs/proposal.md, so the engineer can plan it alone.

## Routing
- triage:engineer: list the implementation steps for the exclusion logic in the go.mod discovery and the osv-scanner call, the stderr skip lines, the fixture test, and the check of the other starter scanners (lts, trufflehog, missing-tests, lint).
- worker engineer: edit the shell script, add the test and update the docs.

## Open issues
- The human-owned copy under .ard/scanners/cve/ must not change in this PR. After merge, a maintainer has to copy the new scan script there.
- The pinned osv-scanner in the cve Dockerfile is v2.7.1, which should already support the newer exclude flag. The engineer should confirm this.
- Running the scanner end to end needs govulncheck and osv-scanner, and they may need the network. If the worker environment lacks them, the fixture test should stub or skip them.
