# Plan for #785

## Implementation

### Steps

1. `internal/worker/guard.go`: add `import "path"` and a new unexported helper `backupName(p string) bool` that takes `path.Base(p)` and returns true when it ends in `-e`, `.bak`, `.orig` or `~` (`strings.HasSuffix`). New symbol. Reason: one pure, testable predicate; `internal/node`, `make-e2e.sh`, `backup.go` and `origin.go` do not match.
2. `internal/worker/guard.go`, `checkOne`: after the `if c.Deleted { return nil }` early return (so deletions stay allowed) and before the `switch c.Kind`, add `if backupName(c.Path) { out = append(...) }`. Because the Kind switch returns early, put the check into the `var out []Reject` block (after the Binary check), or declare `out` earlier. The reject is `Reject{Path: c.Path, Why: "editor/sed backup file; delete it (on macOS use sed -i '' or avoid in-place sed)"}`. `Check` and `holdReason` already turn it into `diff guard: <path>: <why>`, so no other change.
3. `internal/worker/unit_test.go`, `TestCheck`: add table rows (see Test plan). Rejected paths use `rc(...)`; deleted ones use `Change{Path: ..., Deleted: true}`.
4. `docs/proposal.md`, step 5 "Guard the diff": in the list of rejections ("any symlink, nested repository or other non-regular file, a file over 1 MiB, a binary file, ...") add "an added or modified file whose base name ends in `-e`, `.bak`, `.orig` or `~` (editor, `patch` and BSD `sed -i -e` backups; deleting one is allowed)". Edit that one line only.
5. Do NOT edit `.ard/workers/engineer/prompt.txt`: it is under `.ard/workers/` (human-owned, in merge.protected_paths, rejected by `committer.CheckCodePath`). A maintainer adds the sed line by hand.

### Network inputs

None.

### Test plan

Run `make lint test` (or `go test ./internal/worker/...` for the quick check). Rows in `TestCheck`, file `internal/worker/unit_test.go`:
- Rejected, hold contains `<path>: editor/sed backup file`, commit 0: `docs/proposal.md-e`, `a.go.bak`, `x.orig`, `notes.txt~`.
- Hold message names the fix: contains `sed -i ''`.
- Deleted (`Deleted: true`) with the same four paths: no hold, commit 1.
- Near misses pass, no hold, commit 1: `internal/node`, `make-e2e.sh`, `backup.go`, `origin.go`.
- Edge: a nested path (`dir/sub/file.bak`) is rejected; a directory named `x.bak/file.go` passes (only the base name is checked).
- Failure case: the rejected path combined with a clean file gives commit 1 and a hold.

### Risk

Low. Pure function change in one package, no migration, no public interface change, no concurrency. Behaviour change: steps that add files named like backups, including legitimate fixtures such as `foo.orig`, are now held for a human (accepted in the issue). `docs/proposal.md` is not in merge.protected_paths. The prompt edit is a protected path and is excluded.

### Size

S (about 40 changed lines). Files: `internal/worker/guard.go`, `internal/worker/unit_test.go`, `docs/proposal.md`.
