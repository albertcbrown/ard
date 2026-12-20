---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change fixes every item listed in the issue, and only in docs. The spot-checked claims match the code. Approved.

## Checks
- Lint: no lint target applies to a docs-only change, so I ran none.
- `make docs-check`: it could not run here because `mkdocs` is not installed. The worker's run is not a substitute for it. Links in the edited text point to pages that already exist (`roles/workers.md`, `security.md`).
- Diff coverage: skipped, because the change adds no code.
- Spot checks against the code:
  - The `network` default of true, with false enforced only for the worker test step under Docker, matches `internal/config/types.go:178`.
  - The `ard:pending` request label and the `running` state suffix match `internal/labels/labels.go`.
