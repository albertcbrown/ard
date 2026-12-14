# Plan for #1066

## Implementation

### Steps
1. `internal/tarball/pack.go`, `packFile` (line ~164): `defer f.Close()` is a read-only file, so a close error cannot lose data. Replace with `defer func() { _ = f.Close() }()` and a one-line comment saying why the error is safe to drop.
2. `internal/tarball/unpack.go`, `Unpack` (line 91): `defer root.Close()` and `defer gz.Close()` are on read paths or on a root whose files `writeFile` already closes and checks. Use `defer func() { _ = root.Close() }()` and `defer func() { _ = gz.Close() }()` with a short comment. Do not change the return signature.
3. `internal/tarball/unpack.go`, `writeFile` (~line 246, 250): the two error-path `f.Close()` calls come after an error that is already being returned, so replace them with `_ = f.Close()`. The success-path close (`if err := f.Close(); err != nil { return err }`) already returns its error, so write errors are not hidden. The lead asked for Close errors on written files to be returned: that is already true, so keep it as is.
4. `internal/tarball/pack_test.go`: check every flagged call and fail the test on error.
   - `write` helper (line 25): `if err := os.Chmod(p, mode); err != nil { t.Fatal(err) }`.
   - `lstatView` (line 51): `if err := filepath.WalkDir(...); err != nil { t.Fatal(err) }`.
   - `TestRoundTrip` (lines 75-77): check `os.MkdirAll` and both `os.Symlink` calls with `t.Fatal`.
   - Line 88: `if _, err := Pack(&again, ...); err != nil { t.Fatal(err) }`.
   - Line 152 (`TestPackSymlinkToSecret`): check `os.Symlink`.
5. `internal/tarball/unpack_test.go`:
   - `TestUnpackDest` (lines 198, 207): check both `os.WriteFile` calls with `t.Fatal`.
   - Fuzz body (lines 265-266): `if _, err := gz.Write(data); err != nil { t.Fatal(err) }` and `if err := gz.Close(); err != nil { t.Fatal(err) }`. Writes to a bytes.Buffer cannot fail, so this is safe for the fuzzer.
6. Run `make lint test`, or at least `golangci-lint run ./internal/tarball/...` and `go test ./internal/tarball/...`. Confirm that none of the 12 findings is reported and that no new ones appear (for example, `defer func` wrappers must not be flagged).

### Network inputs
None.

### Test plan
- Existing tests in `internal/tarball` (`TestRoundTrip`, `TestPackSymlinkToSecret`, `TestUnpackDest`, the fuzz seed corpus) must still pass: `go test ./internal/tarball/...`, then `make lint test`.
- No new behaviour, so no new test cases. Failure case: the helpers now fail loudly if setup (chmod, symlink, mkdir) fails, instead of silently continuing.
- Edge: the fuzz target runs with seeds only in `go test`; confirm it still passes.

### Risk
Low. The change is confined to one package, changes no signature or behaviour, and touches no protected paths or migrations. The `writeFile` success-path close was already checked.

### Size
S. Files: internal/tarball/pack.go, internal/tarball/unpack.go, internal/tarball/pack_test.go, internal/tarball/unpack_test.go.
