# Plan for #1166

## Implementation

### Steps
1. Add `internal/initcmd/init_test.go` (new, `package initcmd`), reusing `newHarness`, `h.env` (initcmd_test.go) and `gittest`. Reason: the scanner wants a test that calls `Init` by name; no production code changes.
2. In it, add `TestInitLocalMode`: `h := newHarness(t)`; `e, o, out := h.env(false)`; set `e.Repo = "not-a-repo"` (so `localPermissions` -> `resolveRepo` fails in `ParseRepo` with no network); call `Init(context.Background(), e, o)` with `o.PR == false`. Expect nil error, the starter tree and `LockPath` written in `h.clone`, and stdout containing `warning: permissions not checked`.
3. Add `TestInitPRResolveRepoFails`: same harness, `o.PR = true`, `e.Repo = "not-a-repo"`. `run` passes the `.git` check, then the open closure fails in `resolveRepo` before any auth or GitHub call. Expect an error containing `ard init:`; assert that the clone has no `.ard/config.yaml` changes written and that no ard-init branch exists on `h.bare` (`gittest.Run(t, h.bare, "branch", "--list", "ard-init")` empty).
4. Add `TestInitPRNotGitRepo`: `o.PR = true`, `e.ConfigPath` under `t.TempDir()/.ard/config.yaml`; expect an error containing `is not the root of a git repository`.
5. Run `make lint test`.

### Network inputs
None.

### Test plan
- `TestInitLocalMode`: local path, invalid `--repo`; no error, tree written, permission warning printed (`internal/initcmd/init_test.go`).
- `TestInitPRResolveRepoFails`: `--pr` with invalid repo; error, nothing pushed or written.
- `TestInitPRNotGitRepo`: `--pr` outside a git root; error naming the root.
- Command: `go test ./internal/initcmd/` then `make lint test`. Confirm coverage with `go test -coverpkg=./... ./internal/initcmd/`.
- Credentials: the tests must not depend on the environment; use `t.Setenv` for `GITHUB_TOKEN`-style variables only if a path reaches them (the planned ones do not).

### Risk
Low. Test-only, no protected paths, no public interface change, no network or concurrency.

### Size
S. Files: `internal/initcmd/init_test.go` (new).
