# Plan for #798

## Implementation

### Steps
1. Edit `internal/servecmd/rebuild_test.go` (existing, package `servecmd`): add `TestBuildReaderNoCredentials`. Set `HOME` to `t.TempDir()`, blank every name in `github.EnvNames` with `t.Setenv`, build an env with the existing `rebuildEnv(t, cfg, true, &out)`, call `buildReader(ctx, e, github.Repo{Owner:"o", Name:"r"})` (check the `github.Repo` field names in `internal/github`). Expect an error that wraps `github.ErrNoCredentials` and starts with "ard rebuild-state:". This runs the first error branch of `buildReader`.
2. Same file: add `TestBuildReaderWithToken`. Set `ARD_GITHUB_TOKEN` to `"ghp_"+strings.Repeat("a",36)` and blank the other `github.EnvNames`. Call `buildReader`. Expect a non-nil `github.Reader`, a nil close func and a nil error. `effects.Open` with `DryRun: true` only builds a read-only client (`newClient` in `internal/effects/open.go`) and makes no request, so the test needs no network. Do not call any method on the reader. This covers the remaining `buildReader` statements.
3. Same file: add `TestRebuildStateHandlerUnknownScanner`. Use `scannerRepo(t)` for the config, set `HOME` to a temp dir, and call the exported `RebuildState(ctx, rebuildEnv(t, cfg, true, &out), "nosuch")`. Expect an error containing "is not a configured scanner". The repo is passed as "o/r" in the env, so `resolveRepo` does not touch the network. The handler fails at the scanner check, before `buildReader` runs. This covers `RebuildState` by name.
4. Edit `internal/servecmd/serve_test.go` (existing): add `TestServeHandlerBadLoops`. Call `Serve(ctx, e, cli.ServeOpts{Loops: []string{"nosuch"}})`. `serveLoops` calls `selectLoops` first, so no repo, lock or network is touched. Expect a `*cli.ExitError` with Code 2 whose message names "unknown loop". Run the call through `errors.As`.
5. Same file, optional: add `TestServeHandlerNoCredentials`. It uses `repoWithRemote` (in `connect_test.go`), a temp `HOME` and blanked `github.EnvNames` with `PATH` limited to a fake `gh` from `fakeGhOnPath(t,false,"")`. It calls `Serve` with `cli.ServeOpts{UI: uiOff}` and expects a credentials error before any loop starts. Drop this test if `buildDeps` would touch the real network; step 4 already covers `Serve` by name.
No production code changes and no new test seams are needed.

### Network inputs
None.

### Test plan
- `TestBuildReaderNoCredentials`: no credentials, expect the `ErrNoCredentials` error (`rebuild_test.go`).
- `TestBuildReaderWithToken`: a token in the environment, expect a reader and no error (`rebuild_test.go`).
- `TestRebuildStateHandlerUnknownScanner`: an unknown scanner name, expect the "not a configured scanner" error (`rebuild_test.go`).
- `TestServeHandlerBadLoops`: an unknown loop name, expect `ExitError` code 2 (`serve_test.go`).
- Run `go test ./internal/servecmd/ -run 'BuildReader|RebuildStateHandler|ServeHandler'`, then `make lint test`. Check coverage with `go test -coverpkg=./... ./internal/servecmd`.
- Failure and edge cases: all tests must set `HOME` to a temp dir so they never touch `~/.ard`, and must blank the credential env vars so none are read from the host.

### Risk
Low. The change is tests only, with no protected paths, no public interface change and no migrations. The one risk is a test touching the real `HOME` or the network, which the `HOME` and credential isolation above prevents.

### Size
S. Files touched: `internal/servecmd/rebuild_test.go`, `internal/servecmd/serve_test.go`.
