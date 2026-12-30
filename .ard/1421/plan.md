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
