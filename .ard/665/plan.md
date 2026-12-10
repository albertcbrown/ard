# Plan for #665

## Implementation

### Steps
1. `internal/servecmd/serve.go`, `serveLoops`: move the UI-mode and serve.log block (currently after `AcquireLeader`, lines ~171-195) so that it still runs before `state.Open` and `build`, and extend it to create the events ring and the tee'd logger before `build`: `events := snapshot.NewRing(snapshotEvents)`; `log := slog.New(snapshot.NewTee(baseLog, events, nil))` (delete the later copies at ~line 206-208). Reason: everything built by `build` must log through the tee.
2. `serve.go`: change `type builder` to `func(ctx, e *cli.Env, repo github.Repo, stateDir string, log *slog.Logger, errOut io.Writer) (deps, error)` (new params) and update the call at `build(...)`. Update every test fake builder in `internal/servecmd/*_test.go` (grep `builder`/`func(ctx context.Context, e *cli.Env`) to the new signature.
3. `serve.go`, `resolveAuth(ctx, e, errOut)`: pass `errOut` to `github.GhFallback` instead of `e.Stderr`. `buildDeps`: use `log` for `github.Config.Log` (both configs), `effects.Options.Log`, the `redactText` call and the `github.connect` / `serve.model_credential*` lines instead of `e.Log`.
4. `serve.go`: wherever startup output uses `e.Log`/`e.Stderr` before the UI starts (lines near 870-882 above), use the tee'd `log`/`errOut`. Errors returned from `serveLoops` before the UI starts propagate as today to the CLI, which prints them on the real stderr (the redirect in step 5 is not yet active); errors after the UI exits are printed after the redirect is restored (step 5 uses defers).
5. `serve.go` / new helper in `internal/servecmd/uilog.go`: `redirectStderr(lf *os.File-like)`. Because `serve.log` is a `*capFile` (rotating), use a pipe: `os.Pipe()`, set `os.Stderr = w`, goroutine `io.Copy(capFile, r)`; on restore set `os.Stderr = old`, close `w`, wait for the goroutine. (Do not dup2 onto fd 2: rotation reopens the file; the pipe keeps rotation correct.) Keep the real terminal for Bubble Tea: it uses `e.Stdout`/`os.Stdin` passed to `newProgram`, not `os.Stderr`, so it is unaffected. Panics: Go runtime panic traces write to fd 2, not `os.Stderr`, so they still reach the terminal; note this in a comment. Only do this when `useUI`; restore in a defer registered after the `logs:` defer so that the `logs:` line goes to the real stderr (order: restore stderr, then print `logs:`).
6. `serve.go`: when `useUI`, `old := slog.Default(); slog.SetDefault(log)` and `defer slog.SetDefault(old)`. Set it right after the tee is built. Reason: components built with a nil logger fall back to `slog.Default()` (e.g. `internal/effects/dryrun.go:44`, `live.go:27`) and must not write to stderr.
7. Test seam: add `var runUI = runWithUI` in `serve.go` and call `runUI(...)`; add `var uiWantedFn = uiWanted`-style seam (or a `forceUI` package var) so a test can force the UI without a TTY. `--no-ui` path stays untouched.

### Network inputs
None.

### Test plan
Run `make lint test` (or `go test ./internal/servecmd/...`).
- `TestServeUIForced_NoTerminalWrites` (serve_test.go): force UI via the seam, fake `runUI` that pushes a fake effect through `d.Effects` (a fake built with a nil logger and one with the tee'd logger) then returns. Expect `e.Stdout` and `e.Stderr` empty except the final `logs:` line; `serve.log` (under a temp HOME) contains `msg=effect`; the `Snapshot.Events` from `w.snap.Take` includes the effect.
- `TestServeUIForced_NilLoggerQuiet`: a component with a nil logger logs through `slog.Default()` during the UI; the captured `os.Stderr` (real one, via a temp pipe swap) gets nothing; `serve.log` gets the line. After return, `slog.Default()` and `os.Stderr` are restored.
- `TestServeNoUI_OutputUnchanged`: existing `--no-ui` tests still pass; add an assertion that effect lines appear on `e.Stderr`.
- `TestServeUIStartupError`: a failing builder with the UI forced returns the error and `e.Stderr` is the real writer (error visible, not in the log only).
- `TestRedirectStderr`: writes to `os.Stderr` while redirected land in the writer; restore works; writes after restore go to the original.
- Edge: serve.log rotation while redirected; double restore is safe.

### Risk
Medium. Process-wide state (`os.Stderr`, `slog.Default`) is swapped and restored, which tests must not leak (do not use `t.Parallel` there). Concurrency: the copy goroutine must drain before close. No protected paths, public CLI interfaces or migrations are touched; the `builder` type is internal.

### Size
M (about 150-250 changed lines including tests). Files: `internal/servecmd/serve.go`, `internal/servecmd/uilog.go`, `internal/servecmd/serve_test.go`, `internal/servecmd/uilog_test.go`, and any `*_test.go` in the package with a fake builder.
