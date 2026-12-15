---
role: engineer
status: done
attempt: 1
---
Makes every unchecked Close and os.RemoveAll return in internal/worker an explicit discard, so errcheck no longer reports them. Behaviour is unchanged.

## Changes
- cleanmerge.go, run.go: the temp-dir cleanup copies the path before EvalSymlinks reassigns it and defers `_ = os.RemoveAll(tmp)`, so the original path is still removed.
- conflict.go, facts.go, run.go: read-only file, directory, os.Root and snapshot closes use `_ = x.Close()`.
- conflict_test.go, harness_test.go: same discard for test closes.

## Testing
Ran `go test ./internal/worker/` (ok) and golangci-lint on internal/worker: zero errcheck findings. The branch already held this implementation from the earlier run; no further code edits were needed.

## Open issues
- The earlier run was flagged for a write outside the worktree during tests; I used a TMPDIR inside /tmp and removed it afterwards. The code itself needs no change for that.
