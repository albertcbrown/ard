# Plan for #1218

## Implementation

### Steps
1. `internal/reaper/harness_test.go` (line 272): delete the unused test helper `asRole(stage, role string) jobOpt`. Nothing references it (grep across `internal/` finds only this definition). Keep the `jobSpec.stage` and `jobSpec.role` fields, which `startJob` still uses.
2. Run `gofmt -w internal/reaper/harness_test.go` (or `make fmt`). The one-line helper declarations above and below are column-aligned, so the alignment of `noHandle`, `withStatus` and `withDeadline` will change.

### Network inputs
None.

### Test plan
- Run `go vet ./internal/reaper/` and `go test ./internal/reaper/`. Expected: compiles and passes unchanged.
- Run `make lint test`. Expected: the `unused` finding for `asRole` is gone, with no new findings.
- Failure case: if the build reports an undefined `asRole`, a test uses it. Restore the helper and report back.

### Risk
Low. The change touches only a test file, with no public interface, no protected path and no migration. Check `merge.protected_paths` in `.ard/config.yaml` (not touched here).

### Size
S. One file: `internal/reaper/harness_test.go`, about 5 changed lines including realignment.
