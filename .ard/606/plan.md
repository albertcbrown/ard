# Plan for #606

## Implementation

### Steps
1. `internal/gitx/write.go`, `Push` (existing): after `g.run` fails, build `out := scrub(stdout, secrets...)` and a capped `reason` string via a new helper `pushReason(stdout, stderr string) string`. The helper keeps trimmed lines that start with `!` or contain `[remote rejected]`/`[rejected]`, plus lines starting with `remote:`, joined with `; ` and capped at 1 KiB (cut on a rune boundary, append `...`). Reason: `run` scrubs stderr but not stdout, and `Push` currently drops stdout from the returned error.
2. `internal/gitx/write.go`, `Push`: put `reason` in every failure return. Unclassified: `fmt.Errorf("gitx: push %s: %w (git said: %s)", op.Ref, err, reason)`. Transient: add it to the existing `%v` part. Typed non-transient errors (`ErrStaleLease`, `ErrNonFastForward`, `ErrProtected`) keep their text, with the reason appended after the sentinel, so `errors.Is` still works and the committer's checks are unchanged. Omit the suffix when `reason` is empty. Classify on `scrub(stdout)+stderr` (stderr is already scrubbed).
3. `internal/gitx/write.go`: add a new `pushTransientMarkers` list (lowercase, case-insensitive match): `unable to write file`, `unable to rename temporary`, `remote unpack failed`, `unpacker error`, `failed to update ref`, `cannot lock ref`. Make `classifyPush` check them in its transient case, after stale, non-fast-forward and GH006/protected, so those keep priority. Keep `transientMarkers`/`classifyTransient` as they are, because fetch uses them. Do not treat a bare `[remote rejected]` as transient (a rule or hook rejection is permanent). Update the `classifyPush` doc comment.
4. `internal/gitx/gitx.go` (optional, small): add a `stdout` field to `runError` only if `Push` needs it. Prefer not to, to keep the change small. Do not change `run`'s signature.
5. Check the logging path: `internal/effects` `Live.Push` and `internal/committer` `failed` log `err.Error()` already, so the longer error reaches the logs. Read them and change nothing unless something truncates the message. Check `internal/closeout`: `ErrTransient` already maps to `push_transient`. Confirm with `grep -rn ErrTransient internal/committer internal/closeout`.
6. `docs/proposal.md`, "Retries are explicit" and "Close-out is resumable": add a sentence saying that a close-out push failing for a server-side GitHub cause (pack or quarantine write failure, unpack error, ref lock failure) is a named transient cause. The committer lane retries it up to `maxTransient`. When that is exhausted the job takes the automatic retry, not `ard:executor:failed`, and the error keeps git's rejection reason with secrets scrubbed. Check `docs/layout.md` and `CLAUDE.md` for matching text.
7. Tests (below). Run `make lint test`.

### Network inputs
None.

### Test plan
Test command: `make lint test` (or `go test ./internal/gitx/... ./internal/committer/... ./internal/closeout/...`).
- `TestClassifyPush` table in `internal/gitx/transient_test.go` (or `write_test.go`), no network:
  - porcelain `!\tHEAD:refs/heads/x\t[remote rejected] (failed to update ref)` gives `ErrTransient`.
  - `remote: error: unable to write file /data/repositories/x/objects/ghq_1/pack/pack-abc.pack: No such file or directory` plus `remote: fatal: unable to rename temporary '*.pack' file` gives `ErrTransient`.
  - `[remote rejected] (unpacker error)`, `remote unpack failed` and `cannot lock ref` each give `ErrTransient`.
  - `(stale info)` gives `ErrStaleLease`, even when a transient marker is also present.
  - `[rejected] (non-fast-forward)` gives `ErrNonFastForward`.
  - `GH006` gives `ErrProtected`, even when a transient marker is also present.
  - `!\t...\t[remote rejected] (hook declined)` gives nil (unclassified).
- `TestPushKeepsReason`: use a local bare repo with a `pre-receive` hook that rejects. `run` sets `core.hooksPath` only on the client side, so the server hook still runs. Check that the error contains the `[remote rejected]` line and the hook text, and is not transient.
- `TestPushScrubsStdout`: unit-test `pushReason` and the error with a token inside stdout. The error must contain `[REDACTED]` and never the token or its base64 forms.
- `pushReason` edge cases: empty stdout returns "" and adds no suffix; input over 1 KiB is capped; multi-line input is joined; non-rejection lines such as `To https://...` are dropped.
- Committer: an existing or new lane test showing a transient push error is retried (the pending path), if one does not exist yet. Search `internal/committer` tests first.

### Risk
Low to medium. The change is in the push path of `internal/gitx`, which every close-out uses. It is not under `merge.protected_paths`. The public typed errors do not change. The behaviour change is that more push failures retry automatically, so a mis-matched marker could hide a permanent failure for a few retries (bounded by `maxTransient`). Security: stdout must pass through `scrub` before it is put in an error (the redaction invariant). There is no migration or concurrency change.

### Size
M. Files: `internal/gitx/write.go`, `internal/gitx/transient_test.go` (or a new `internal/gitx/write_test.go`), `docs/proposal.md`. Possibly a committer test.
