# Plan for #618

## Implementation

### Steps
1. Edit `internal/labels/labelsync/cmd_test.go` (existing file, package `labelsync`; new test only, no production change). Reuse the existing helpers `writeRepo(t, cfg)` and `env(root, dry)` and the `quiet` logger. Add `TestCommand`, table-driven, calling `Command(context.Background(), e)` by name. Each case first calls `t.Setenv` for `ARD_GITHUB_APP_ID`, `ARD_GITHUB_INSTALLATION_ID`, `ARD_GITHUB_PRIVATE_KEY`, `ARD_GITHUB_PRIVATE_KEY_FILE` and `ARD_GITHUB_TOKEN` to "" so the host environment cannot leak in, and sets `e.Repo` as the case needs. Reason: every case ends on an error path before any client is built or any network call is made, yet the `Command` closure body (ResolveRepo, AuthFromEnv) executes.
2. Cases (see Test plan). For the no-origin case, `writeRepo` makes a plain temp dir, not a git repo, so `gitx.RemoteURL` fails. If the temp dir sits inside another git repo, use `gittest` (already imported by the file) to make an isolated repo with no remote, or with a non-GitHub origin, as `TestResolveRepo` does.
3. Run `go test ./internal/labels/labelsync/ -run TestCommand -cover`, then `make lint test`.

### Network inputs
None.

### Test plan
File: `internal/labels/labelsync/cmd_test.go`, test `TestCommand`.
- `bad config path`: `ConfigPath` points at a missing file, so Command returns an error with the prefix "labels sync:". The open closure is never reached.
- `invalid config`: `writeRepo` with a malformed config, so Command returns an error. Stdout is empty.
- `bad --repo`: valid config, `Repo: "not-a-repo"`, so `github.ParseRepo` fails and Command returns an error.
- `no repo, no origin remote`: valid config, `Repo: ""`, no git remote, so the error contains "--repo owner/repo is required".
- `repo ok, no credentials`: valid config, `Repo: "o/r"`, all auth env empty, so `errors.Is(err, github.ErrNoCredentials)` holds and the message has the "labels sync:" prefix. This runs `AuthFromEnv` and the wrapping branch.
- `conflicting auth`: `ARD_GITHUB_TOKEN` and `ARD_GITHUB_APP_ID` both set, so Command returns an error. This is a second `AuthFromEnv` failure and needs no network.
- Failure checks: assert `out.String() == ""` for every case, since nothing is printed on error.
- Edge: avoid any case where `effects.Open` succeeds, because the read-only client would reach the network. Do not use `t.Parallel` together with `t.Setenv`.
- Command: `go test ./internal/labels/labelsync/ -cover`. Expected: `Command` statements are executed (coverage above 0 for `cmd.go:26`). Then `make lint test`.
- If the scanner still wants more statements covered, the `effects.Open` branch would need an injectable opener. That is not planned here.

### Risk
Low. The change is test-only and touches no production code, protected paths, public interfaces or migrations. The one hazard is host env or git state leaking into the test; the `t.Setenv` clears and the temp repo guard against that.

### Size
S. Files touched: `internal/labels/labelsync/cmd_test.go` (about 60 added lines).
