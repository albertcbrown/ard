# Plan for #1063

## Implementation

### Steps
Idiom for every step: discard the error explicitly. Production `defer rows.Close()` becomes `defer func() { _ = rows.Close() }()`; the read paths already check `rows.Err()`, and a Close failure after a read adds nothing actionable. Use the same idiom as the sibling lint issues for the scannerdb and sqlitex subpackages.

1. `internal/state/costtables.go` (lines 33, 76), `dependencies.go` (54), `events.go` (160), `jobs.go` (267, 423, 447, 544, 770, 813, 837, 904), `usage.go` (148, 173, 233, 267, 333): replace `defer rows.Close()` with `defer func() { _ = rows.Close() }()`. Reason: satisfies errcheck without behaviour change. Confirm each `rows` is followed by a `rows.Err()` check; where a function returns a named `err` and has none, leave as is.
2. `internal/state/store.go` (64, 68): in the `Open` failure paths change `db.Close()` to `_ = db.Close()`. The original migration error is the one that must be returned. `Store.Close` (line 75) already returns the error; do not change it.
3. `internal/state/dir_test.go` (71): replace `defer os.Chmod(d, 0o700)` with `defer func() { _ = os.Chmod(d, 0o700) }()`. This is cleanup restoring permissions.
4. `internal/state/golden_test.go` (28): same rows idiom as step 1.
5. `internal/state/reaper_test.go` (219 `db.Close()`, 241 `s.Close()`, 246 `defer s2.Close()`), `store_test.go` (35, 80, 296), `usage_test.go` (106, 158, 163, 240, 245): the same closes in tests. Use `_ = x.Close()` for mid-test closes. For `t.Cleanup(func() { s.Close() })`, use `t.Cleanup(func() { _ = s.Close() })`. Where a test closes the store on purpose and then reopens it (reaper_test.go 241), use `if err := s.Close(); err != nil { t.Fatalf("close: %v", err) }` so a failure there is not hidden.
6. Run `gofmt -l internal/state`, then `go vet ./internal/state/...`, then `go test ./internal/state/...`. If golangci-lint is available, run `golangci-lint run ./internal/state/` (do not run it on the subpackages; other issues own those).

### Network inputs
None.

### Test plan
- No new test cases: the change is behaviour-preserving. Existing tests in `internal/state/*_test.go` (store, jobs, usage, events, reaper, dir, golden) must still pass with `go test ./internal/state/...`, followed by `make lint test` before the commit.
- Edge case: the reaper_test.go reopen path must still work after the explicit `s.Close()` check.
- Failure case: if the scanner re-run still lists a finding, it is a line the plan missed. Grep for `\.Close()` without `_ =` in `internal/state/*.go`.

### Risk
Low. Mechanical, in one package, with no public interface, migration, security or concurrency change. No protected paths are touched (no .ard/ or .github/ files).

### Size
S (about 40 changed lines). Files: internal/state/{costtables,dependencies,events,jobs,store,usage}.go and {dir,golden,reaper,store,usage}_test.go.
