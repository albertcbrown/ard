# Plan for #893

## Implementation

### Steps

1. `internal/closeout/rolefile.go`, `fetchedOf` (~line 419): make `sha256` optional. In `rawFetched` it is already a pointer; replace the `case r.SHA256 == nil: missing sha256` with "absent means empty string". Keep the check `isSHA256` only when a value is present (a present but malformed value is still a parse error, so it gets the retry). Document on `Fetched.SHA256` (~line 144) that empty means "controller computes". Keep the `fetchedTypes` scalar check unchanged. Reason: the controller, not the agent, is the source of the hash.
2. `internal/closeout/rolefile.go` (new, exported): `func IsFetchedError(err error) bool` — true when `errors.Is(err, ErrMalformed)` and the message starts with `closeout: malformed role file: fetched ` or `... fetched entries`. Simplest robust form: add an unexported `fetchedErr` wrapper type returned by `fetchedOf` and the `fetched is allowed only on a worker` path is excluded; `IsFetchedError` uses `errors.As`. Reason: only `fetched` parse errors are retried; other malformed files keep today's behaviour.
3. `internal/closeout/fetched.go` (new): `func VerifyFetched(worktree string, fs []Fetched) ([]Fetched, error)`. For each entry open `path` with `os.OpenRoot(worktree)`, require a regular file (Lstat, no symlink), cap reading at 512 MiB, compute lower-case hex SHA-256 with `crypto/sha256`. Empty `SHA256` is filled in; a non-empty value that differs returns a new `ErrFetchedMismatch` (`errors.New("closeout: fetched sha256 does not match the landed file")`, wrapped with entry number and path, no hash echo from the agent beyond the first 12 chars); a missing/non-regular file returns `ErrFetchedMissing` wrapped the same way. Returns a copy; does not mutate input.
4. `internal/worker/run.go`:
   - Replace `peekRole`'s `(RoleFile, bool)` with `(rf closeout.RoleFile, perr error, ok bool)` (or add `peekRoleErr`) so `round` can see the parse error. Keep all other callers' behaviour.
   - In `round` (~line 619), after the `Status == done` check, call `closeout.VerifyFetched(s.h.Worktree, rf.Fetched)`. On `ErrFetchedMismatch`: log `worker.fetched_mismatch`, `jb.finishWithPR(ctx, s, "", jb.cause(closeout.CauseNoProcess, "a fetched file's sha256 does not match the landed file", false))`, return done (fail closed, no retry). On `ErrFetchedMissing` treat as a fetched format error (step below). On success replace `rf.Fetched` with the verified copy before `setFetched`.
   - Retry once: add `fetchRetried bool` on `job`. When `peekRole` fails with `closeout.IsFetchedError(err)` (or `ErrFetchedMissing`) and `!jb.fetchRetried` and `jb.remaining() >= minStepTime` and the job budget is not exhausted (`agentStep` already checks it): set `jb.fetchRetried = true`, log `worker.fetched_retry`, write the error text (the parse error only, clipped to 1 KiB, plus the format reminder) as untrusted input `fetched-error.md` via `agentStep(ctx, id+"r1", head, []executor.File{{Path: agentjob.InputDir(n)+"/fetched-error.md", Data: ...}})` on the same ref the failed step used, then re-run `round` once on the new step. A second malformed result falls through to the existing `finishWithPR` path, which sets `ard:executor:failed` as today. Because `fetchRetried` is per job and a retry step is an in-job step (not a new job), it adds no attempt count, never loops (at most one extra step per job; fix-round and test-fix steps share the same flag so the total extra is one), is bounded by the job deadline and `max_budget_usd`, and a failed job that a human retries starts a new job with a fresh flag. State this in the doc.
   - For the first step the retry `ref` is the original `ref` (no commit has been pushed yet since `round` fails before `push`); in a test-fix round it is the current `head`. Pass the ref into `round` or keep it on `step`; prefer adding `ref string` to `step` (new field) set in `agentStep`.
5. `internal/roles/workers/engineer/prompt.txt` (built-in starter; ~line 78 and the frontmatter list ~line 212): document the entry format with an example:
   ```
   fetched:
     - url: https://example.org/tool-1.2.3.tar.gz
       date: 2026-12-13
       status: 200
       sha256: <output of sha256sum <path>, 64 lowercase hex, no prefix>
       verified_by: https://example.org/tool-1.2.3.sha256
       path: testdata/tool/tool-1.2.3.tar.gz
   ```
   and say `verified_by` is exactly `none` or one bare https URL (no spaces, backticks or angle brackets; any explanation goes in the body summary), `path` is a clean repo-relative path of the landed file, and the controller verifies or computes `sha256` from `path` so a mismatch fails the run. Mention that a fix input `fetched-error.md` carries a format error to correct. Do NOT touch `.ard/workers/engineer/prompt.txt` (protected); a maintainer copies it after merge. Check `internal/roles/network_prompts_test.go` for asserted prompt phrases and keep them.
6. `docs/proposal.md`, "Fetched inputs (#300)" paragraph (line ~134) and the starter-worker paragraph (~378): `sha256` is optional and controller-computed or verified from the landed path (mismatch fails closed, cause no_process); a `fetched` parse error (or missing landed file) gets exactly one in-job retry with the error as `fetched-error.md`, then fails as before; the retry shares the job's deadline and budget, adds no attempt, cannot loop. Update the frontmatter sketch at line ~167 comment.

### Network inputs

None.

### Test plan

Command: `make lint test` (targeted: `go test ./internal/closeout ./internal/worker ./internal/roles`).

- `internal/closeout/rolefile_test.go`: `fetched` entry with no `sha256` parses (SHA256 empty); entry with `sha256: abc` still errors; `IsFetchedError` true for a bad `verified_by` (`"see notes"`, a space), false for a bad `status` key at top level and for `fetched` on a reviewer role file.
- `internal/closeout/fetched_test.go` (new, table, `t.TempDir()`): missing value is computed (compare to known sha256 of "hello"); matching value passes; mismatching value returns `ErrFetchedMismatch`; missing file, directory, symlink and `../` path (through `os.Root`) return `ErrFetchedMissing`; input slice not mutated.
- `internal/worker/unit_test.go` (fake executor/agent, existing helpers): (a) first step writes malformed `verified_by`, second step (given `fetched-error.md` as input) writes a valid entry: job ends done, one retry logged, attempt count unchanged; (b) both steps malformed: job ends `ard:executor:failed` path as today, exactly two agent steps; (c) mismatching sha256: fails closed with no retry and one agent step; (d) missing sha256: PR body's Fetched inputs shows the computed value; (e) retry skipped when `remaining() < minStepTime`.
- `TestBodyFetched`/`TestFetchedPII` still pass.
- `internal/roles/network_prompts_test.go`: prompt contains the format example and `sha256sum`.

### Risk

Medium. Touches close-out parsing (the strict contract of #300) and the worker step loop, but no protected paths: `.ard/workers/engineer/prompt.txt` is untouched and only the built-in starter copy changes. Security-sensitive: file read of an agent-chosen path (confined by `os.OpenRoot`, regular files only, size capped), and a hash the controller now vouches for. Concurrency: none new (steps are sequential). Loop risk covered by the per-job one-retry flag.

### Size

M to L (about 350–500 changed lines including tests). Files: `internal/closeout/rolefile.go`, `internal/closeout/fetched.go` (new), `internal/closeout/fetched_test.go` (new), `internal/closeout/rolefile_test.go`, `internal/worker/run.go`, `internal/worker/unit_test.go`, `internal/roles/workers/engineer/prompt.txt`, `internal/roles/network_prompts_test.go`, `docs/proposal.md`.
