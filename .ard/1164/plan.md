# Plan for #1164

## Implementation

### Steps
1. `internal/gitx/export_test.go` (existing, package `gitx`): add `TestEntryAt`, modelled on `TestFileAt`. Fixture: `gittest.NewRemote(t)`, a symlink `link.md`, then `commitFiles` with `.ard/7/plan.md`, `run.sh` (0o755), `a*b.md`, `axb.md`, `big.md` ("0123456789"). Table over `g.EntryAt(ctx, clone, sha, path)` checking Mode, Type, Size, ok and wantErr. This covers the validation, the empty record and the parse branches of `EntryAt` (`local.go:690`).
2. `internal/gitx/gitx_test.go` (existing): add `TestResetHard`. Use `gittest.NewRemote`, commit a file, modify a tracked file, add a staged new file, run `g.ResetHard(ctx, clone, "HEAD")`, then check that the content is restored and `git status --porcelain` is empty. Also reset to an earlier commit and check that HEAD moved. Error case: an unknown ref ("no-such-ref") returns an error that mentions the ref.
3. `internal/gitx/version_test.go` (existing): add `TestFullVersion`. `New("").FullVersion(ctx)` returns a nil error and a `Version` with Major >= 2. Cross-check against `ParseVersion` of `git --version` output via `gittest.Run`. Failure case: if `New` takes a git binary path (check the `Git` struct in `gitx.go`), point it at a nonexistent binary and expect an error; skip this case if there is no such field.

Order: each step is an independent test addition and the build passes after each. No production code changes.

### Network inputs
None.

### Test plan
- `TestEntryAt` (export_test.go), cases:
  - regular file `.ard/7/plan.md` gives Mode 100644, Type blob, Size 12, ok.
  - executable `run.sh` gives Mode 100755.
  - symlink `link.md` gives Mode 120000.
  - directory `.ard/7` gives Type tree, Size 0, ok.
  - missing path gives ok=false and no error.
  - glob characters `a*b.md` are literal and match only that file.
  - bad paths (empty, leading `/`, `../x`) give an error.
  - unknown rev gives an error.
- `TestResetHard` (gitx_test.go): cases as in step 2.
- `TestFullVersion` (version_test.go): cases as in step 3.
- Command: `go test ./internal/gitx/ -run 'TestEntryAt|TestResetHard|TestFullVersion' -count=1`, then `make lint test`.
- The scanner measures with `go test -coverpkg=./... ./...`; the tests must name each method directly.

### Risk
Low. Test-only change in one package; no protected paths, public interfaces, migrations or security-sensitive code. Possible merge conflicts with #1163 and #1165, which also add tests in internal/gitx: keep the new tests in separate functions appended at the end of each file, and land the PRs one after another.

### Size
S to M (about 120 changed lines). Files touched: internal/gitx/export_test.go, internal/gitx/gitx_test.go, internal/gitx/version_test.go.
