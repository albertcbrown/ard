# Plan for #875

## Implementation

### Steps
1. `internal/executor/kube/api/rest.go` lines 150 and 179: replace `defer resp.Body.Close()` with `defer func() { _ = resp.Body.Close() }()`. Closing a read-only response body has no recoverable failure, and the file already uses `_, _ =` for ignored returns. No behaviour change.
2. `internal/executor/kube/api/rest_test.go`, handler writes (lines 59, 113, 193, 223, 260): `w.Write` and `io.WriteString` become `_, _ = ...` (handlers can't usefully fail the test). Line 135 `json.NewEncoder(w).Encode(p)`: check the error and call `t.Errorf` in the handler (`t.Errorf` is safe off the test goroutine).
3. Same file, decoding in handlers (lines 130, 132, 178, 221): check errors from `json.Unmarshal` and `json.NewDecoder(r.Body).Decode(&body)` with `t.Errorf`. Line 221 (`TestDeletePropagation`) may get an empty body on DELETE, so tolerate `io.EOF` there (`err != nil && !errors.Is(err, io.EOF)`), and add the `errors` import if it is missing.
4. Same file, client calls and setup: lines 61 and 63 `e.c.GetPod` become `_, _ = e.c.GetPod(...)` (the test checks the seen headers); line 180 `e.c.CreateSecret` gets `if err := ...; err != nil { t.Fatal(err) }`; lines 62 and 281 `os.WriteFile` get `if err := ...; err != nil { t.Fatal(err) }`; lines 201 and 207 `rc.Close()` become `_ = rc.Close()`.
5. Run `make lint test` and confirm the 11 findings are gone, with no new ones.

### Network inputs
None.

### Test plan
- Existing tests in `internal/executor/kube/api/rest_test.go` (TestTokenReread, TestErrors, TestCreatePodBody, TestSecretDataBase64, TestPodLogsQuery, TestDeletePropagation, TestListSelectors, TestInClusterErrors) must still pass unchanged in outcome.
- Command: `go test ./internal/executor/kube/api/...`, then `make lint test`.
- Edge case: DELETE with an empty body in TestDeletePropagation must not fail on EOF.
- Failure case: a handler decode or encode error now fails the test visibly (checked by reading the code only).

### Risk
Low. Test code plus two deferred closes, no public interface, migration, security or concurrency change, and no protected paths. Issues #873 and #874 cover the parent package `internal/executor/kube`, so merge conflicts are unlikely, though their PRs touch neighbouring code.

### Size
S (about 30 changed lines). Files: `internal/executor/kube/api/rest.go`, `internal/executor/kube/api/rest_test.go`.
