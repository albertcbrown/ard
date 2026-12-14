# Plan for #1059

## Implementation

### Steps
Convention (already used in internal/controller/lock_unix_test.go:61): discard explicitly with `_ =` inside a closure; no behaviour change. All edits are in internal/servecmd. Line numbers are from the issue; re-check them with `golangci-lint run ./internal/servecmd/...` (see `make lint`).

1. Production files (each change keeps current behaviour; cleanup failures do not become new hard errors):
   - cfgloader.go:94 `fmt.Fprint(c.stderr, ...)` becomes `_, _ = fmt.Fprint(...)` (a best-effort warning to stderr).
   - clone.go:80 `os.RemoveAll(tmp)` becomes `_ = os.RemoveAll(tmp)` (best-effort cleanup; the create error is already returned).
   - reaping.go:324 `defer f.Close()` becomes `defer func() { _ = f.Close() }()` (read-only file).
   - rebuild.go:79 `defer leader.Release()` becomes `defer func() { _ = leader.Release() }()`.
   - rebuild.go:102 `defer closeFn()` becomes `defer func() { _ = closeFn() }()`. First check the type of closeFn in `readerBuilder`; if it returns no error, errcheck is not reporting it and the type must be read before editing.
   - rebuild.go:118 `defer db.Close()` becomes `defer func() { _ = db.Close() }()` (the Replace error is returned before this runs).
   - rebuild.go:139,149,153 `fmt.Fprintf(e.Stdout, ...)` and 155,158,161 `fmt.Fprintln(e.Stdout, ...)` become `_, _ = fmt.Fprint*`. Alternative: make printReport write to a small helper; prefer the plain `_, _ =` as the smallest change.
2. Test files, same `_ =` pattern: adopt_test.go:112 (reg.Close), budget_test.go:35,105,122 (st.Close), clone_test.go:127 (os.WriteFile), connect_test.go:78,165 (d.Close), controls_test.go:149,150,154 (c.BudgetUp) and :158 (c.BudgetDown), hostcpu_test.go:39 (st.Close), isolation_test.go:150 (cd.Release), :163 (again.Release), jobinfo_test.go:29 (s.Close), limits_test.go:101 (f.Close), reaping_test.go:45 (st.Close).
   - For the BudgetUp and BudgetDown calls (they return `(string, error)`), use `_, _ =`, or better, `if _, err := c.BudgetUp(); err != nil { t.Fatal(err) }` where the call is test setup, so a failure is not hidden.
   - For clone_test.go:127 use `if err := os.WriteFile(...); err != nil { t.Fatal(err) }` if it runs in the test goroutine; if not, use `_ =`.
3. Run `gofmt`, then `make lint test`, and confirm no errcheck findings remain in internal/servecmd. The sibling issue's files (rebuild_test.go, scannerinfo.go, serve.go, serve_test.go, uilog.go, uilog_test.go) are out of scope.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. `make test` (go test ./...) must pass, in particular the existing servecmd tests (rebuild, clone, reaping, controls, isolation, budget).
- Run `golangci-lint run ./internal/servecmd/...` (via `make lint`); expected result: zero errcheck findings from the 20 listed groups.
- Edge case: the tests that now use `t.Fatal` on BudgetUp/BudgetDown must still pass; if a call is expected to error in a test, keep it discarded with `_, _ =`.

### Risk
Low. Mechanical, no interface or migration changes. The deferred cleanups in rebuild.go, reaping.go and clone.go keep ignoring failures, as they do now. No protected paths from merge.protected_paths are touched (internal/servecmd only). It may conflict textually with the sibling lint PR for the same package.

### Size
S to M (about 50 changed lines). Files: internal/servecmd/{adopt_test,budget_test,cfgloader,clone,clone_test,connect_test,controls_test,hostcpu_test,isolation_test,jobinfo_test,limits_test,reaping,reaping_test,rebuild}.go.
