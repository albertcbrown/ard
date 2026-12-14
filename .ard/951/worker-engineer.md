---
role: engineer
status: done
attempt: 1
---
Corrects the Docker requirement in the install page, which named only three roles when nine ship a Dockerfile.

## Changes
- docs/site/install.md: the Docker bullet now lists the eight scanners (cve, docs, error-codes, lint, lts, missing-tests, trufflehog, trufflehog-history) and the security-review reviewer, says the other starter roles run as host subprocesses, and links to the Roles page.

## Testing
Docs only. Ran `find internal/roles -name Dockerfile`: nine files, exactly the roles named. The audit claim holds. No triage or worker role has a Dockerfile. Did not run mkdocs.

## Open issues
None.
