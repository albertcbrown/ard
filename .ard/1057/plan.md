# Plan for #1057

## Implementation

### Steps
All changes are in `internal/roles/*_test.go`. No production code. Each step builds alone. Rule: in a test, fail with `t.Fatal` when a failed call would hide a real problem; discard with `_ =` only where it is cleanup.

1. `cve_test.go` `listDir` (~l.559): take the result `if err := filepath.WalkDir(...); err != nil { t.Fatal(err) }`. The callback already returns nil, so this only guards a bad root.
2. `docs_test.go` `TestMain` (~l.318): `_ = os.RemoveAll(docscanDir)`. No `*testing.T` is available and this is cleanup.
3. `errcodes_test.go` (~l.357): `if err := os.WriteFile(sp, st, 0o644); err != nil { t.Fatal(err) }`.
4. `lts_test.go` (~l.2201 and ~l.2277): `if err := os.Remove(...); err != nil { t.Fatal(err) }`. The test depends on the shim being absent, so a failed remove would make it pass for the wrong reason.
5. `roles_test.go` (~l.329-332): keep the token reads, check each. Use a small closure `tok := func() { if _, err := dec.Token(); err != nil { t.Fatal(err) } }` and call it for the three sites. Check that the enclosing function has `t`.
6. `trufflehog_history_test.go` (~l.200 and ~l.211): check `os.WriteFile` and `os.Mkdir` with `t.Fatal`.
7. `trufflehog_test.go` (~l.88): check `os.MkdirAll` with `t.Fatal`. (~l.217, 219): check `os.WriteFile`; also check the `os.ReadFile` whose error is dropped on the line above (`b, _ :=`) with `t.Fatal`, so a missing file is not silently written empty.
8. Run `make lint test`. Confirm golangci-lint no longer reports errcheck for `internal/roles`. Do not touch nolint directives (#1074 covers them).

### Network inputs
None.

### Test plan
- Existing suite is the test: `make lint test` (or `go test ./internal/roles/...`). Expected: all pass, and errcheck reports 0 in `internal/roles`.
- Failure case: temporarily point one fixture path at a missing directory and confirm the test now fails loudly instead of passing (manual, not committed).
- Edge: `TestMain` has no `t`, so `_ =` is the only option there.

### Risk
Low. Test-only code, no public interface, no protected paths, no migrations. Small chance a newly checked call fails in an environment where it was silently ignored (for example `os.Remove` on an already absent shim); if so, the test setup is wrong and the failure is useful.

### Size
S (about 30 changed lines). Files: `internal/roles/cve_test.go`, `docs_test.go`, `errcodes_test.go`, `lts_test.go`, `roles_test.go`, `trufflehog_history_test.go`, `trufflehog_test.go`.
