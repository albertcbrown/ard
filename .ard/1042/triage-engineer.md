---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: close-out stages a redacted, capped `.jsonl` and a `.log` rendered only from those bytes and scanned again, withholding both if either is flagged. Path checks, the viewer fallback for old logs, kube check, docs and tests are covered. Size L, risk medium to high because it is the committed-log secret-scan path.

## Open issues
- The renderer in `internal/agent/transcript` has no file header, so the plan adds one in close-out; a maintainer may prefer it in the renderer.
- Close-out needs the display zone as a new option; `timefmt.Zone` must be converted to a `*time.Location`, and the wiring site needs checking.
- `internal/closeout/commitpaths_test.go` requires functions that stage files to call the redactor; keep that rule in mind when splitting helpers.
- No "stream-json carries no time" note was found in `docs/proposal.md`, so that doc item may already be done.
