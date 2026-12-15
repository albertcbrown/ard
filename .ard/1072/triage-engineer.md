---
role: engineer
status: done
attempt: 1
---
Replaces SHA-1 with SHA-256 truncated to 20 bytes for the dry-run synthetic commit SHA in internal/effects/dryrun.go and removes both gosec suppressions. The SHA stays 40 hex characters, and existing tests check only the format and determinism. Size S, risk low.

## Open issues
- If maintainers prefer to keep SHA-1, the alternative is a human adding the two fingerprints to the lint baseline.
