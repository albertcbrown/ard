# Plan for #1074

## Implementation

### Steps
1. `internal/roles/lint_scan_test.go`: add a new test-file constant `const nl = "//" + "nolint"` (name it e.g. `nolintMark`; check it does not clash within package `roles`). The scanner (`internal/roles/scanners/lint/scan`, line ~122) greps `//[[:space:]]*nolint` per line, so no source line of the test file may contain the contiguous directive text. Splitting the literal at compile time keeps the fixture bytes identical.
2. Same file, `TestLintScanStubbed` "success" (about lines 171 and 177): replace the `files:` fixture with `"package x\n\nfunc f() {\n\tg() " + nolintMark + ":errcheck\n}\n"` and the expected fingerprint with `` `"fingerprint":"lint:nolint:b.go:g() ` + nolintMark + `:errcheck"` ``.
3. Same file, "no go.mod with nolint" (about lines 297-300): build the four fixtures as `"var _ = f() // " + "nolint:unused"` style strings, i.e. `"package m\n\nvar _ = f() // no" + "lint:unused\n"` for the spaced form (the `//` plus space plus `nolint` must not appear together on one source line), and `nolintMark + "\n"` for the testdata, vendor and node_modules entries. Behaviour unchanged: only m.go is reported.
4. `internal/roles/lint_integration_test.go` (line ~52): change `os.Remove("b") //nolint:errcheck` inside the raw-string fixture to a concatenation: close the raw string, add `+ nolintMark +`, reopen it. The fixture still needs the directive at runtime so the integration test keeps exercising it. Both files are in package `roles`, so the constant is shared. Check the build tags on the integration file: if its tag differs and the constant is not visible, define a small helper in the integration file instead.
5. Run `grep -rnE '//[[:space:]]*nolint' internal/roles --include=*.go` and confirm only the constant's comment-free definition is clean (the definition `"//" + "nolint"` does not match). Avoid writing the contiguous text in comments too.

### Network inputs
None.

### Test plan
- Existing `TestLintScanStubbed/success` (lint_scan_test.go): same stdout, the nolint finding for b.go is still reported with fingerprint `lint:nolint:b.go:g() //nolint:errcheck`.
- Existing "no go.mod with nolint": exit 0, exactly one finding (m.go), testdata, vendor and node_modules still skipped.
- Existing integration test in lint_integration_test.go (build tag per file): still expects the nolint finding.
- Command: `make lint test`; also `go vet -tags integration ./internal/roles/` to confirm the integration file compiles.
- Failure case: if a fixture lost its directive the existing count assertions would fail.

### Risk
Low. Test-only edits, no production code, no protected paths, no interface change. The only risk is altering fixture bytes, which the existing assertions catch.

### Size
S. Files: internal/roles/lint_scan_test.go, internal/roles/lint_integration_test.go.
