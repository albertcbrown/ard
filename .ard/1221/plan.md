# Plan for #1221

## Implementation

### Steps
1. `internal/worker/loop.go` (struct `Loop`, line 160): delete the field `noWorkers bool`. A repo-wide search finds no other reference, so nothing else changes. Reason: the `unused` linter reports it. Keep `mu` and `noCredOK`; gofmt realigns the remaining field alignment (run `make fmt`).

### Network inputs
None.

### Test plan
- No new tests: removing an unreferenced field does not change behaviour.
- Run `make lint test`; the `unused` finding for `noWorkers` must be gone and the existing `internal/worker` tests must still pass.
- Failure case: if the build fails on a reference, a search missed one; restore the field and re-plan.

### Risk
Low. Unexported field, no public interface, no protected paths, no migration, no concurrency change (the field sat beside `mu` but nothing used it).

### Size
S (about 1 changed line). Files: `internal/worker/loop.go`.
