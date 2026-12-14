# Plan for #915

## Implementation

### Steps
1. Edit `internal/executor/kube/api/fake/fake_test.go` only. Add a small helper after `pod` (new):
   `func mustCreate(t *testing.T, f *Fake, ns string, p *api.Pod) { t.Helper(); if _, err := f.CreatePod(ctx, ns, p); err != nil { t.Fatal(err) } }`.
   Reason: one place to check CreatePod errors.
2. Replace the unchecked `f.CreatePod(...)` calls with `mustCreate(t, f, ...)` in TestEvict (line 65), TestSetContainer (77), TestLogsResume (96), TestInjectedErrAndCalls (121) and TestListSelector (134-136). Keep the call recorded as "CreatePod" (the helper calls the real method, so the `Calls()` assertion in TestInjectedErrAndCalls still holds).
3. TestSetContainer (78, 79): wrap each `f.SetContainer(...)` as `if err := f.SetContainer(...); err != nil { t.Fatal(err) }`.
4. TestInjectedErrAndCalls (125): `if _, err := f.ListPods(ctx, "ns", ""); err != nil { t.Fatal(err) }` (only GetPod has an injected error).
5. `readAll` (line 88): replace `defer rc.Close()` with `defer func() { if err := rc.Close(); err != nil { t.Errorf("close: %v", err) } }()`. Optionally also check the `io.ReadAll` error with t.Fatal (not flagged; keep minimal if unsure).
No production code changes.

### Network inputs
None.

### Test plan
- Command: `go test ./internal/executor/kube/api/fake/` then `make lint test`.
- Existing tests TestRoundTrip, TestSecrets, TestEvict, TestSetContainer, TestLogsResume, TestInjectedErrAndCalls and TestListSelector must still pass unchanged in behaviour; `Calls()` must still equal "CreatePod,GetPod,ListPods".
- Expected: golangci-lint reports no errcheck findings for this file.
- Failure case: none new; the helpers only fail on errors that never occur with the fake.

### Risk
Low. Test-only edit; no protected paths, public interfaces, migrations or concurrency touched.

### Size
S (about 20 changed lines). Files: internal/executor/kube/api/fake/fake_test.go.
