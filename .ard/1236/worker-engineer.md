---
role: engineer
status: done
attempt: 1
---
Adds a per-scanner `exclude` override (passed to executable scanners as `SCAN_EXCLUDE`) so the cve scanner's skipped directories are configurable. This round resolves the merge conflict with main.

## Changes
- Config (`exclude` key, validation, render), executor env policy, scanner engine, cve `scan` and `merge.jq`, and docs, as in the plan.
- `docs/site/roles/scanners.md`: merged main's bulleted override list with the new `exclude` entry.

## Testing
Resolved the conflict and confirmed no markers remain; `go build ./...` ran. I did not rerun the full test suite in this round.

## Conflicts
- `docs/site/roles/scanners.md`: kept main's two-bullet layout (every role / scanners only) and added `exclude` with its description to the scanners-only bullet.

## Open issues
None.
