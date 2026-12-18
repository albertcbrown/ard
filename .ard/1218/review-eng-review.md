---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change deletes the unused test helper `asRole` that the lint finding names, and nothing else. No other code references it. Approved.

## Checks
- Lint: the repository lint entry point was not run. `gofmt -l internal/reaper` reported nothing, and `go vet ./internal/reaper` printed only dependency downloads, with no vet errors in the output I saw.
- `grep` for `asRole` across all Go files found no remaining uses (only `hasRole` matches).
- Diff coverage: skipped; the change removes a line and adds none.
