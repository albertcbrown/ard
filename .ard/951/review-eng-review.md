---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The one-line docs fix lists exactly the nine roles that ship a Dockerfile under `internal/roles/`, and the link target `roles/index.md` exists. Approved.

## Checks
- Verified with `find internal/roles -name Dockerfile`: cve, docs, error-codes, lint, lts, missing-tests, trufflehog, trufflehog-history and security-review. This matches the new text.
- Lint and diff coverage: skipped; the change is a docs-only edit with no code.
