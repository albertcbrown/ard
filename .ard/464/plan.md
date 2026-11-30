# Plan for #464

## Implementation

### Steps
1. `internal/initcmd/lock.go`, `withLock`: also set `n.Files[path] = hashOf(o.File.Data)` when `o.Act == actUnchanged` and the path is not in `ContextPaths()`. `plan` already marks a file `actUnchanged` only when content and exec bit equal the starter, except present context docs, which also get `actUnchanged`, hence the exclusion. Edited files still get no entry. Update the doc comment (the lock records every matching starter file) and the `LockPath` comment.
2. `internal/initcmd/lock.go` (new helper): `func (l Lock) sameFiles(o Lock) bool` comparing `Files` maps only (ignoring `Version`), so a version bump alone never causes a write.
3. `internal/initcmd/initcmd.go` (step 6, around line 218): replace `if len(toWrite) > 0 { ... }` with: compute `nl := withLock(lock, ops, o.Version)`; `if len(toWrite) > 0 || !nl.sameFiles(lock)`, marshal `nl` and append the `LockPath` InitFile. Then `len(toWrite) > 0` also covers the lock-only case, so `Propose`, `printOps` and the PR are reached. Print a line when only the lock is written, for example `recorded N unchanged starter files in .ard/ard-init.lock` (count = new keys). Make sure the "nothing to propose" message only appears when the lock is also unchanged. The committer already accepts `LockPath` (check `committer.CheckInitPath`).
4. `internal/initcmd/local.go` (lines ~71-77): same change as step 3. The final switch prints `wrote %d files under .ard/` for a lock-only write, which is accurate, and `nothing to change` only when the lock is unchanged too.
5. Docs: `docs/site/getting-started.md` line 39 and `docs/proposal.md` line 525 ("hash of every file init created or updated") should say the lock also records starter files already identical to the starter. Make the smallest wording edit.

### Network inputs
None.

### Test plan
Command: `go test ./internal/initcmd/...` (then `go test ./...`).
- `TestWithLock` (plan_test.go): extend. An `actUnchanged` op `.ard/n` now gets an entry, so `len == 4`. Add an unchanged context doc (`.ard/PRODUCT.md`) with no entry, and an edited file keeps its old entry or none.
- `TestWithLockSameFiles` (plan_test.go, new): equal maps with different versions are the same; an added key is different.
- `TestInitLockUnchangedNoLock` (initcmd_test.go, new, modelled on `TestInitLockEndToEnd`): main is identical to the starter with no lock. Expect a PR containing only `.ard/ard-init.lock` with an entry per starter file and none for context docs. No "nothing to propose".
- Follow-up in the same test: run `plan` with that lock against a changed starter file; expect `actUpdate`, not `actEdited`.
- Edited file case: main has one edited file and no lock. It gets no entry, and the others do.
- Local mode (local_test.go): same lock-only write; a second run prints `nothing to change`.
- Idempotence: the lock is already complete and only the version differs, so nothing is written (existing `TestInitNothingToPropose` must still pass; adjust its fixture if it relied on no lock).
- Dry-run: nothing is written in either mode.

### Risk
Low to medium. It changes the visible behaviour of `ard init`: it may now open a PR or write a file where it printed "nothing to propose" or "nothing to change". It touches no protected paths in the repo, the lock's format is unchanged, and there are no migrations or concurrency concerns. `ard init --pr` still writes only `LockPath` through the existing committer lane.

### Size
S to M (about 100 changed lines, mostly tests). Files: `internal/initcmd/lock.go`, `initcmd.go`, `local.go`, `plan_test.go`, `initcmd_test.go`, `local_test.go`, `docs/site/getting-started.md`, `docs/proposal.md`.
