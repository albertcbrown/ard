# Plan for #1069

## Implementation

### Steps
All edits are in `internal/worker`. Idiom for every site: make the discard explicit, because each is a read-only handle or a best-effort temp cleanup where a failure cannot change the outcome and has no caller to return to. Keep the existing comments' meaning. Each step compiles on its own.

1. `cleanmerge.go:36` and `run.go:705`: replace `defer os.RemoveAll(stage)` with `defer func() { _ = os.RemoveAll(stage) }()`. Note `stage` is reassigned by `EvalSymlinks` right after, and `defer os.RemoveAll(stage)` evaluates the argument at defer time (the original path). The closure would capture the reassigned variable instead, so first copy it: `tmp := stage` then `defer func() { _ = os.RemoveAll(tmp) }()`. Keeps the same behaviour.
2. `conflict.go:154` (`markersLeft`): `f.Close()` becomes `_ = f.Close()` (read-only file, data already read).
3. `conflict.go:196`, `facts.go:73`, `run.go:497`, `run.go:544`: `defer root.Close()` becomes `defer func() { _ = root.Close() }()` (read-only `os.Root`).
4. `facts.go:43`: `defer snap.Close()` becomes `defer func() { _ = snap.Close() }()`. Check the `gitx` Snapshot `Close` signature first; if it returns an error that matters (it removes a temp dir), prefer logging via `l.d.Log` if a logger exists, else discard.
5. `facts.go:123`, `run.go:553`, `run.go:917`: `defer f.Close()` becomes `defer func() { _ = f.Close() }()` (read-only opens).
6. `run.go:516`: `defer d.Close()` (directory handle) becomes `defer func() { _ = d.Close() }()`.
7. Tests: `conflict_test.go:24` use `defer func() { _ = root.Close() }()`; `harness_test.go:320` and `:328` use `t.Cleanup(func() { _ = st.Close() })` and `_ = d.Close()`. If the repo convention prefers it, `t.Cleanup(func() { if err := st.Close(); err != nil { t.Errorf(...) } })` is also acceptable for the harness ones.
8. Run `make lint test`; confirm no errcheck findings remain in internal/worker.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Existing tests in `internal/worker` (including `conflict_test.go` markersLeft cases and `harness_test.go`) must pass: `go test ./internal/worker/...`, then `make lint test`.
- Edge: step 1 must still remove the original temp dir (the path before `EvalSymlinks`); verify by reading the diff.
- Failure case: `make lint` must report zero errcheck findings for internal/worker.

### Risk
Low. Mechanical, no behaviour change, no protected paths (none of `.github/`, CODEOWNERS, CLAUDE.md), no public interfaces, no migrations. Only watch the `stage` variable capture in step 1. Issue #1071 (ineffassign in internal/worker) may touch the same files and could conflict textually.

### Size
S (about 30 changed lines). Files: internal/worker/cleanmerge.go, conflict.go, conflict_test.go, facts.go, harness_test.go, run.go.
