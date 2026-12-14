---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A one-line correction in the install docs. The page names only three roles as needing Docker, but the tree has Dockerfiles for nine starter roles. Only the engineer plan is needed, since no behaviour, interface or configuration changes.

## Routing
- triage:engineer: list the roles that ship a Dockerfile by checking internal/roles, and confirm how the line should read in docs/site/install.md.
- worker engineer: docs-only edit to docs/site/install.md.

## Open issues
- A quick check found Dockerfiles for eight scanners (cve, docs, error-codes, lint, lts, missing-tests, trufflehog, trufflehog-history) and the security-review reviewer. That matches the issue's claim.
- Open issue #950 also edits scanner docs to cover lts. The two do not touch the same file, but the role lists should agree.
