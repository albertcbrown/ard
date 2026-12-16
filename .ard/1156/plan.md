# Plan for #1156

## Implementation

### Steps
1. Add `TestSecretShaped` (new, table-driven) to `internal/committer/codepath_test.go` (package `committer`). It calls `SecretShaped(p string) bool` from `internal/committer/codepath.go:93` directly, so the scanner sees a named call. Cases are listed under Test plan.
2. Add `TestReadSrcGuardReason` (new) to `internal/committer/unit_test.go`, or to `code_test.go` if that fits better. Use `t.TempDir()` to create a regular file, a symlink to it, and a directory. Call the unexported `readSrc` (`request.go:128`) on each. Use `errors.As(err, &*guardReason)` to get the guard error, then assert `err.Error()` equals the expected message. This runs `guardReason.Error` (`request.go:123`), which the existing code only reaches through `pe.msg`.
3. Run `go test ./internal/committer/` and then `make lint test`.

No production code changes.

### Network inputs
None.

### Test plan
Test command: `go test ./internal/committer/ -run 'TestSecretShaped|TestReadSrcGuardReason' -cover`, then `make lint test`.

`TestSecretShaped` in `codepath_test.go`. Each row is a path and the expected bool:
- `.env` -> true
- `.ENV` -> true (lowercased)
- `.env.local` -> true
- `.env.example` -> false
- `.env.sample` -> false
- `.env.template` -> false
- `id_rsa` -> true
- `id_ed25519.pub` -> true (prefix match)
- `service-account-prod.json` -> true
- `service-account.txt` -> false
- `a/b/server.pem` -> true
- `keys/x.p12` -> true
- `home/.aws/credentials` -> true
- `.docker/config.json` -> true
- `docker/config.json` -> false
- `credentials.json` -> true
- `main.go` -> false
- `README.md` -> false
- `environment.go` -> false

`TestReadSrcGuardReason` in `unit_test.go`. Each row is a source and the expected message:
- A symlink as the final element. `t.TempDir()` can itself sit behind a symlink on macOS, so run `filepath.EvalSymlinks` on the temp dir first. Expected message: "src path involves a symlink", because the `EvalSymlinks` check fires first.
- A directory. Expected message: "src is not a regular file".
- A regular file. Expected: no error, so it is not a `guardReason`.
- A missing file. Expected: a plain error that is not a `guardReason`.

Edge case: the oversize message "larger than 1 MiB" (`request.go:155`) can be added using a file of `MaxFileBytes+1` bytes.

### Risk
Low. The change only adds tests. It touches no production code, protected paths, public interfaces, migrations, security-sensitive logic or concurrency. Issues 1146 and 1134 edit other test files in the same package (`code_test.go`, `protected_test.go` and `transient_test.go`). If step 2 goes into `code_test.go`, a merge conflict is possible, so prefer `unit_test.go`.

### Size
S, about 80 added lines in `internal/committer/codepath_test.go` and `internal/committer/unit_test.go`.
