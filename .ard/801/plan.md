# Plan for #801

## Implementation

### Steps
1. Add `internal/setupcmd/convert_test.go` (new) with `TestConversionGoString`: build `Conversion{ID: 7, Slug: "app", PEM: testPEM}` (`testPEM` is in `createapp_test.go`), call `c.GoString()` by name, and also check `fmt.Sprintf("%#v", c)`. Expect `Conversion{id=7 slug=app pem=[redacted]}`, equal to `c.String()`, with no PEM text. Reason: covers `Conversion.GoString` in `convert.go:29`.
2. Add `internal/setupcmd/keyfile_test.go` (new) with `TestDefaultKeyPath`. Use `t.Setenv("HOME", dir)`, then expect `filepath.Join(dir, ".ard", "keys", "slug.pem")`. Error case: `t.Setenv("HOME", "")` makes `os.UserHomeDir` fail on darwin and linux, so expect an error mentioning `--key-file`. Reason: covers `DefaultKeyPath`, `keyfile.go:13`. If `keyfile_test.go` appears by then, append to it instead.
3. In `internal/setupcmd/createapp_test.go`, add `TestCreateAppExported` that calls the exported `CreateApp` (zero-value deps, so no injection) offline. Pass an already-cancelled context (`ctx, cancel := context.WithCancel(...); cancel()`) with `testEnv(false)` and `github.Repo{Owner: "acme", Name: "r"}`. `lookupOwnerIsOrg` calls `hc.Do`, which returns the context error before any dial, so `CreateApp` returns an error containing "look up owner acme". Assert the error is non-nil, and that stdout is empty and no key file or listener is created. No production refactor is needed. Do not use dry-run with `CreateApp`, because that would call api.github.com.

### Network inputs
None.

### Test plan
- `TestConversionGoString` (`convert_test.go`): input above; output is redacted and `%#v` matches.
- `TestDefaultKeyPath` (`keyfile_test.go`): HOME set gives the expected path; HOME empty gives an error. Do not use `t.Parallel` with `t.Setenv`.
- `TestCreateAppExported` (`createapp_test.go`): cancelled context gives an owner-lookup error, with no network.
- Command: `make lint test` (or `go test ./internal/setupcmd/`). Check coverage with `go test -coverpkg=./... ./internal/setupcmd/`.
- Edge: on a machine where `os.UserHomeDir` succeeds with an empty HOME, skip the error case rather than fail.

### Risk
Low. Test-only change, with no production code, protected paths, interfaces, migrations or concurrency touched. The only caution is that `CreateApp` tests must stay offline.

### Size
S. Files: `internal/setupcmd/convert_test.go` (new), `internal/setupcmd/keyfile_test.go` (new), `internal/setupcmd/createapp_test.go`.
