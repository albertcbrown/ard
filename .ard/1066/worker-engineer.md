---
role: engineer
status: done
attempt: 1
---
Clears the 12 errcheck findings in internal/tarball without changing behaviour: unchecked closes on read-only or already-failing paths are explicitly discarded, and test setup calls now fail the test on error.

## Changes
- pack.go, unpack.go: `defer func() { _ = x.Close() }()` for the read-only file, gzip reader and root, with comments; error-path `f.Close()` in writeFile becomes `_ = f.Close()`. The success-path close still returns its error.
- pack_test.go, unpack_test.go: check os.Chmod, os.MkdirAll, os.Symlink, os.WriteFile, filepath.WalkDir, Pack, gz.Write and gz.Close, calling t.Fatal on error.

## Testing
`go test ./internal/tarball/` passes; `golangci-lint run ./internal/tarball/...` reports 0 issues; gofmt clean.

## Open issues
None.
