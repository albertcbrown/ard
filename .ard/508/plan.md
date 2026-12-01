# Plan for #508

## Implementation

### Steps
1. `internal/executor/kube/api/fake/fake.go`: add a doc comment directly above `func (f *Fake) GetPod` (line 95) starting "GetPod returns a copy of the stored Pod, or the not-found error from the api package when it does not exist; it records the call and honours injected errors via `enter`." Check the body for the exact error before wording it.
2. Same file, above `func (f *Fake) DeleteSecret` (line 181): "DeleteSecret removes the stored Secret; deleting a missing Secret is not an error." Records the call via `enter`.
3. Same file, above `func (f *Fake) ListEvents` (line 204): "ListEvents returns the events recorded in ns with AddEvent, filtered by the involvedObject.name and involvedObject.uid terms of fieldSelector; a malformed selector returns an error."
4. Comments only; no code changes.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (or `go test ./internal/executor/kube/...` and `go vet ./internal/executor/kube/api/fake`); both must pass.
- Confirm the docs scanner no longer reports the three findings, and that each comment begins with the method name.

### Risk
Low: comments in an internal test fake; no protected paths, interfaces or behaviour touched.

### Size
S, about 6 changed lines in `internal/executor/kube/api/fake/fake.go`.
