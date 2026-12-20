# Plan for #1292

## Implementation

### Steps
1. New file `internal/servecmd/helpers_test.go` (package `servecmd`, new; test files only, production code unchanged). Reason: each of the three unexported helpers has 0 statements covered.
2. In it add `TestHasARDLabel` (table-driven) for `hasARDLabel(ls []string) bool` in `internal/servecmd/triage.go`.
3. Add `TestWantPRDetail` (table-driven) for `wantPRDetail(it mirror.Item) bool` in `internal/servecmd/mirror.go`. Build review labels with `labels.Name(labels.StageReview, "reviewer", labels.StateRequest)` (check the signature in `internal/labels/labels.go`) rather than hard-coding strings.
4. Add `TestWiringDiskDenied` for `(*wiring).diskDenied(pool.Candidate) (bool, string)` in `internal/servecmd/disknotice.go`. Use a `&wiring{}` with nil `disk`, which must give `(false, "")` because `DiskGate.Low` is nil-safe. If a fake probe can be injected via `hoststat.NewDiskGate(probe, paths, nil, log)` (see `internal/hoststat/diskgate.go` and the existing `internal/servecmd/disknotice_test.go`), also add a low-disk case that returns `(true, "disk low: ...")`.
5. Run `go test ./internal/servecmd/ -run 'TestHasARDLabel|TestWantPRDetail|TestWiringDiskDenied' -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/servecmd/helpers_test.go`. Command: `make test` (CLAUDE.md, Makefile).
- hasARDLabel: nil slice -> false; `["bug"]` -> false; `["ard:triage:lead:request"]` -> true; `["bug","ARD:x"]` -> true (case-insensitive); `["xard:y"]` -> false (prefix only).
- wantPRDetail: HeadRef `worker/engineer-12-fix-thing` -> true; HeadRef `feature/x` with no labels -> false; non-worker branch with a reviewer-request label -> true; non-worker branch with only a worker-stage or scanner label -> false; malformed label -> false; `worker/foo` with no issue number -> false.
- wiring.diskDenied: nil gate -> (false, ""); low-disk gate if injectable -> (true, reason).
Failure cases: none that return errors. Tests use no network.

### Risk
Low. Only a new test file is added. No protected paths, public interfaces, migrations or concurrency. Issues #1279 and #1269 edit other servecmd files (dispatch.go, triage.go), but the new file is separate, so there should be no conflict.

### Size
S (about 80 changed lines). Files touched: `internal/servecmd/helpers_test.go` (new).
