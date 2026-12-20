# Plan for #1286

## Implementation

### Steps
1. In `internal/executor/local/local_test.go` (new test, existing file, build tag `unix`), add `TestWorkEntriesAndRemoveWorkEntry`. Reuse `newFixture(t)` and `mustOK`. Reason: the scanner wants both methods called by name in this package and executed.
   - Create two entries under `filepath.Join(f.root, "work", "o", "r")`: a directory `01M83ZSXRK7C28932RRA96PGNE` containing a read-only subdirectory (`os.MkdirAll` then `os.Chmod 0o555`), and a plain file or directory `keep`.
   - Call `f.l.WorkEntries(ctx)` and check both names are returned, each with `Path` equal to `<root>/work/o/r/<name>`.
   - Call `f.l.RemoveWorkEntry(ctx, entry)` for the ULID entry. Check `os.Stat` reports it gone and `keep` still exists. Call `WorkEntries` again and check only `keep` remains.
   - Register `t.Cleanup(func(){ _ = workspace.RemoveAllWritable(dir) })` for the read-only tree. `workspace` is already imported in the file; if it is not used elsewhere there, check the import still resolves.
2. In the same file add `TestWorkEntriesEmptyRoot`: on a fresh fixture with no `work/` directory, `WorkEntries` returns no entries and no error.
3. Add `TestRemoveWorkEntryRejectsOutside`: build `executor.WorkEntry{Name: filepath.Base(victim), Path: victim}` with `victim := t.TempDir()`. Check `f.l.RemoveWorkEntry` returns an error and the directory still exists.
No production code changes.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/executor/local/ -run 'WorkEntr|RemoveWorkEntry' -v`, then `make lint test`.
- `TestWorkEntriesAndRemoveWorkEntry`: two entries in, both listed; remove one, only the other remains (file: local_test.go).
- Edge case: a read-only subtree is still removed (RemoveAllWritable).
- Edge case: no work directory gives an empty list and nil error.
- Failure case: a path outside `<root>/work` is rejected and left intact.
- After the change, `go test -coverpkg=./... ./...` should show both `Local.WorkEntries` and `Local.RemoveWorkEntry` run and named.

### Risk
Low. Test-only change. No protected paths, interfaces, migrations or concurrency. Tests use temp dirs only. Issues 1288 and 1289 touch `internal/executor/workspace` tests, a different package, so there is no file overlap.

### Size
S (about 60 lines, near the S/M boundary). Files: `internal/executor/local/local_test.go`.
