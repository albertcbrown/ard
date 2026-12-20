# Plan for #1293

## Implementation

### Steps
1. `internal/starterdrift/drift_test.go`: add `TestParseLock` (table-driven, package `starterdrift`, existing imports plus `strings`/`reflect` as needed). It calls `ParseLock(data []byte) (Lock, []string)` directly. Cases below. Use `hash("x")` (existing helper) for valid sha256 values. Assert `Version`, `Files` (non-nil map in every case) and the warning count or substrings.
2. `internal/starterdrift/origin_test.go`: add `TestCheckSnapshot`. Build a snapshot dir with `commitRepo(t, map[string]string{scanPath: old, LockPath: lock})` (it is a plain directory with files, which is all `os.DirFS(res.Repo)` needs). Call `CheckSnapshot(&config.Resolved{Repo: dir}, "dev")`, and assert with the existing `scanState` helper. Add the `internal/config` import. Check that `EnabledFrom(res)` accepts a `Resolved` with only `Repo` set; if it needs more fields, set the minimum.
3. Run `go test ./internal/starterdrift/` then `make lint test`.

### Network inputs
None.

### Test plan
File `drift_test.go`, `TestParseLock`:
- empty input: empty Lock, no warnings.
- valid: `version: v0.1.1`, one entry `.ard/scanners/cve/scan: <hash>`: Version set, one file, no warnings.
- invalid YAML (`{{{ not yaml`): empty Lock, one warning.
- version not a string (`version: [1]`): Version empty, one warning.
- files not a mapping (`files: [a]`): no files, one warning.
- bad entries dropped, with a warning each, valid entry kept: non-string value, hash that is not 64 lowercase hex, key `.gitignore`, key failing `committer.CheckInitPath` (e.g. `../x` or `.ard/../x`). Warnings come out in sorted key order.
- missing `files` key with a valid version: empty non-nil map.
File `origin_test.go`, `TestCheckSnapshot`:
- snapshot with a lock matching the file but starter content differing: `scanState` is `StateStarterUpdated` (same as the "with lock" case in `TestCheckRef`).
- snapshot without a lock: `StateEditedAndStarterChanged`.
- snapshot path with nothing in it (`t.TempDir()`): returns a Result and does not panic.
Command: `make lint test` (quick: `go test ./internal/starterdrift/`).

### Risk
Low. Test-only changes in one package; no protected paths, no public interface change. Other open issues name other packages, so there is no file overlap.

### Size
S. Files: `internal/starterdrift/drift_test.go`, `internal/starterdrift/origin_test.go`.
