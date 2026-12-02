# Plan for #614

## Implementation

### Steps
1. `internal/github/auth_test.go` (existing, package `github`): add `TestAppAuthDiscoverInstallation`. Reuse `newAppStub(t, 77)` and `testKeyPEM`. Build `&AppAuth{AppID: 12, PrivateKey: []byte(testKeyPEM(t))}`, call the exported `a.DiscoverInstallation(ctx, Repo{"o","r"}, stub.URL)` and require id 77 and `stub.discovers == 1`, `stub.mints == 0`. This calls the method by name (existing tests only use the unexported `configure`/`discover` path). Add a trailing-slash base URL case (`stub.URL + "/"`) and an error case: unknown repo `Repo{"x","y"}` against the stub (404 from mux) expects a non-nil error; a zero `Repo{}` expects the "cannot discover installation without a repo" error.
2. Same file: add `TestDefaultAPIBaseURL` asserting `DefaultAPIBaseURL() == "https://api.github.com/"`.
3. Same file: add table-driven `TestIsTransientToken` (add imports `io`, `net` as needed). Cases: nil -> false; `io.ErrUnexpectedEOF` (wrapped with `fmt.Errorf("%w")`) -> true; a `net.Error` such as `*net.OpError{Err: errors.New("x")}` -> true; `*ghinstallation.HTTPError{Response: &http.Response{StatusCode: 502}}` -> true, with 401 -> false, with nil Response -> false; `*gogh.ErrorResponse` (go-github alias used in auth.go, check the import name) with 503 -> true, 404 -> false, nil Response -> false; a custom error type with `StatusCode() int` returning 500 -> true, 400 -> false; plain `errors.New("boom")` -> false. This covers the 4 uncovered statements.
No production code changes.

### Network inputs
None.

### Test plan
Cases named above, all in `internal/github/auth_test.go`, no network beyond httptest on loopback. Run `go test ./internal/github/ -run 'DiscoverInstallation|DefaultAPIBaseURL|IsTransientToken'`, then `make lint test`. Edge cases: nil error, wrapped errors, nil Response, trailing slash base URL. Failure cases: repo not installed, empty repo.

### Risk
Low. Test-only change, no protected paths, public interfaces, migrations or concurrency touched.

### Size
S. Files: `internal/github/auth_test.go`.
