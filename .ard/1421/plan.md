# Plan for #1421

## Design

### Approach

The fix goes in `internal/gitx`. `Git.fetchLock` (`local.go`) takes only the shared side of the worktree lock, so fetches into one ref still run in parallel. State must be process-global (package level), because callers create many instances with `gitx.New("")`.

**1. Serialise every fetch (`Git.fetch`).**
- Take a context-aware per-key lock (a 1-slot channel, not `sync.Mutex`), keyed by (git common dir, destination ref of the refspec). Fall back to `repoDir` when `commonDir` fails.
- Take it before `fetchLock` and release it after.
- This covers `FetchRef` and `FetchShallow`, so janitor, merger, worker, reviewfix and committer need no changes.

**2. Coalescing is opt-in.**
- New `(*Git).FetchShared(ctx, repoDir, url, refspec, token, maxAge) (sha string, err error)`.
- It accepts the result of a flight (running or successful) for the same (common dir, url, refspec) that **started** no earlier than `now - maxAge`. Otherwise it starts one.
- The flight resolves the destination ref with `RevParse` while still holding the ref lock, and returns that SHA.
- `maxAge == 0` means a fetch that started after the call. Callers arriving during an older flight share the next one.
- Waiters on a flight share its error. The exception is a failure from the leader's own context being cancelled: a live waiter then starts its own flight. Errors are never kept for later callers.
- Each waiter honours its own context. `token` is minted only by the caller that actually fetches.
- `FetchRef` keeps its meaning (always fetches). Do not give it a freshness window: the committer and head checks need the current remote.
- The window is one constant in `gitx`, 5s, exported as `FreshWindow`.

**3. Callers read by the returned SHA, never by the moving ref name.**

| Caller | maxAge and behaviour |
| --- | --- |
| `planExists` | `FreshWindow`. If `plan.md` is missing, call again with 0 before answering false. A reused SHA can predate the plan's commit and would wrongly park the issue. |
| `mainSHA`, `openIssues` | `FreshWindow`. |
| `dependencies()` | 0, because it must see the close-out commit just pushed. Build the `depslink.Runner` (or its `PlanText` and `Exists`) inside each hook call, bound to that call's SHA. No SHA shared between concurrent calls. |
| `Loop.pin` | `FreshWindow`. If the SHA differs from `c.pr.HeadSHA`, call again with 0 before reporting `head_moved`. |
| `Loop.headMoved` | 0. |
| `ready.go` | Unchanged. It compares SHAs already and gets serialisation from step 1. |

**4. Lock-error retry (inside `Git.fetch`).**
- If stderr contains `cannot lock ref`, wait a jittered 100-400ms (context-aware) and run the fetch once more, still holding the ref lock.
- A second failure returns the error as it does today. Do not add it to `classifyFetch` or `ErrTransient`: a stale `.lock` file or a ref name conflict does not pass on its own, and existing retry handling stays as it is.
- Log the retry at debug. `gitx` has no logger and the repository does not set `slog`'s default, so add `gitx.SetLogger(*slog.Logger)` (atomic pointer, nil means silent) and call it once from serve with `w.Log`'s logger.
- Make the backoff overridable by an unexported field, like `addBackoff`.

**Tests.**
- Count fetches through the `token` func (called once per real fetch) against a `file://` remote.
- Start the N callers together and use `FreshWindow` to assert exactly one fetch.
- Force the lock error with a fake git binary passed to `gitx.New` that fails the first `fetch`.
- Cover that `maxAge == 0` sees a commit pushed after an earlier cached fetch.

The `serve.log` acceptance item is a manual check after merge.

### Affected modules

- `internal/gitx/local.go`: `Git.fetch`; `FetchShared`, `FreshWindow`, `SetLogger` (new; the flight and lock code may go in a new `internal/gitx/fetchshared.go`).
- `internal/gitx/gitx.go`: `Git` gets a new backoff field.
- `internal/servecmd/triage.go`: `planExists`, `mainSHA`, `openIssues`.
- `internal/servecmd/reaping.go`: `wiring.dependencies`.
- `internal/servecmd/serve.go`: the `gitx.SetLogger` call.
- `internal/reviewer/loop.go`: `Git` interface gains `FetchShared`.
- `internal/reviewer/run.go`: `Loop.pin`, `Loop.headMoved`.
- `internal/reviewer/harness_test.go`: `fakeGit` gains `FetchShared`.
- Tests in `internal/gitx`, `internal/servecmd` and `internal/reviewer`.

### ADR

ADR needed: no. This is an internal concurrency fix behind the existing `gitx` boundary and reverses no recorded decision.
## Implementation

### Steps
1. `internal/gitx/gitx.go`: add an unexported `lockBackoff time.Duration` field on `Git` (next to `addBackoff`), zero meaning the jittered 100-400ms default. Reason: tests override the wait.
2. `internal/gitx/fetchshared.go` (new): package-level state keyed by (common dir, destination ref; fall back to `repoDir` when `commonDir` fails). Add a context-aware per-key lock (1-slot channel), the flight table, `const FreshWindow = 5 * time.Second`, and `SetLogger(*slog.Logger)` (atomic pointer, nil is silent).
3. `internal/gitx/local.go` `(*Git).fetch`: take the per-ref lock before `fetchLock` and release it after. If stderr contains `cannot lock ref`, wait a context-aware jittered 100-400ms and run the fetch once more while holding the lock. Log the retry at debug via the package logger. A second failure returns the error as today. Do not touch `classifyFetch` or `ErrTransient`. Reason: this covers every `FetchRef` and `FetchShallow` caller with no caller changes.
4. `internal/gitx/fetchshared.go`: add `func (g *Git) FetchShared(ctx, repoDir, url, refspec string, token TokenFunc, maxAge time.Duration) (string, error)`.
   - It joins a running or successful flight for the same (common dir, url, refspec) that started at or after `now - maxAge`; otherwise it starts one.
   - The flight fetches, then `RevParse`s the destination ref while holding the ref lock, and returns that SHA.
   - `maxAge == 0` means a flight that started after the call.
   - Waiters share the flight's error, except when the leader's own context was cancelled: a live waiter then starts its own flight. Errors are never cached for later callers.
   - Each waiter honours its own context. `token` is minted only by the caller that really fetches.
5. `internal/servecmd/triage.go`:
   - `planExists`: `FetchShared` with `FreshWindow`, then `FileAt(sha, ...)`. If `plan.md` is missing, call again with maxAge 0 before returning false.
   - `mainSHA`: `FetchShared` with `FreshWindow`.
   - `openIssues`: use `FetchShared` with `FreshWindow` and read files at the SHA, not at `planRef`.
6. `internal/servecmd/reaping.go` `wiring.dependencies`: call `FetchShared` with maxAge 0 inside each hook call. Build the `depslink.Runner` (or its `PlanText` and `Exists`) per call, bound to that call's SHA. Do not share a SHA between concurrent calls.
7. `internal/servecmd/serve.go`: call `gitx.SetLogger(w.Log)` once at startup.
8. `internal/reviewer/loop.go`: add `FetchShared` to the `Git` interface. `internal/reviewer/harness_test.go`: add it to `fakeGit`.
9. `internal/reviewer/run.go`:
   - `Loop.pin`: `FetchShared` with `FreshWindow` and use the returned SHA. If it differs from `c.pr.HeadSHA`, call again with 0 before reporting `head_moved`.
   - `Loop.headMoved`: `FetchShared` with 0.
   - `ready.go` stays as it is.
10. Check `git diff` against the plans for #1393 and #1394, which name `internal/servecmd`. Only `serve.go` is shared, and the edit there is one line.

### Network inputs
None.

### Test plan
Command: `make lint test`, or `go test -race ./internal/gitx ./internal/servecmd ./internal/reviewer`.
- `internal/gitx` `TestFetchSharedCoalesces`: N=10 goroutines start together against a `file://` remote with maxAge `FreshWindow`. Expect one real fetch (count the `token` calls) and the same SHA for all.
- `TestFetchSharedZeroSeesNewCommit`: after a cached fetch, push a new commit, then call with 0. Expect the new SHA.
- `TestFetchSerialisesSameRef`: concurrent `FetchRef` into one ref gives no lock error.
- `TestFetchLockErrorRetriedOnce`: a fake git binary passed to `gitx.New` fails the first `fetch` with `cannot lock ref`. Expect success, with a debug log and no warning. A second failure returns the error. Use a tiny `lockBackoff`.
- `TestFetchSharedLeaderCancelled`: cancel the leader's context. A live waiter starts its own flight and succeeds.
- `TestFetchSharedWaiterContext`: a waiter whose context is cancelled returns `ctx.Err()`.
- `TestFetchSharedErrorNotCached`: a failure is shared by current waiters, but a later call fetches again.
- `internal/servecmd`: N concurrent `planExists` calls make one fetch with no error. A missing plan is rechecked with maxAge 0. Concurrent `dependencies` hooks each read their own SHA.
- `internal/reviewer`: N concurrent claims of one PR make one fetch of its branch. A SHA that differs from the PR head causes one re-fetch before `head_moved`.
- Edge cases: `commonDir` failure falls back to `repoDir`. `maxAge` below the window starts a new flight.

The serve.log burst check (10 or more issues) is manual, after merge.

### Risk
Medium. This is concurrency code in a shared package. A wrong freshness choice could park an issue on a stale main, so `planExists` rechecks and `dependencies` always asks for a new fetch. No public CLI, migration or security-sensitive change. No protected path in `merge.protected_paths` is touched (`.github/` only).

### Size
L (about 500-800 changed lines, mostly tests). Files: `internal/gitx/gitx.go`, `internal/gitx/local.go`, `internal/gitx/fetchshared.go` (new), `internal/gitx/fetchshared_test.go` (new), `internal/servecmd/triage.go`, `internal/servecmd/reaping.go`, `internal/servecmd/serve.go`, `internal/reviewer/loop.go`, `internal/reviewer/run.go`, `internal/reviewer/harness_test.go`, plus tests in `internal/servecmd` and `internal/reviewer`.
