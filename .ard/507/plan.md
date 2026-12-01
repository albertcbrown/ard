# Plan for #507

## Implementation

### Steps
1. Edit `internal/executor/kube/api/fake/fake.go` only; add comments, no code change. Each comment sits directly above the method and starts with its name (Go doc convention):
   - `Fake.CreatePod` (line 77): "CreatePod stores a copy of p in ns with phase Pending and a fresh UID, and returns a copy; it returns api.ErrConflict if the pod already exists."
   - `Fake.DeletePod` (line 153): "DeletePod removes the pod; deleting a missing pod is not an error. The grace period is ignored."
   - `Fake.CreateSecret` (line 163): "CreateSecret stores a copy of s in ns with a fresh UID; it returns api.ErrConflict if the secret already exists."
2. Also document the other undocumented exported methods so the scanner does not file them later: `GetPod` (copy, api.ErrNotFound when missing), `ListPods` (pods in ns whose labels match every k=v pair of the equality selector; selector parse errors are returned), `DeleteSecret` (removes; missing is not an error), `ListEvents` (events in ns, filtered by involvedObject.name and involvedObject.uid in the field selector). Each also notes that injected errors are returned first (see `enter`).

### Network inputs
None.

### Test plan
- No behaviour change, so no new tests. Run `gofmt -l internal/executor/kube/api/fake`, `go vet ./internal/executor/kube/api/...`, `go test ./internal/executor/kube/...`, then `make lint test`.
- Optionally run `go doc -all ./internal/executor/kube/api/fake` to confirm every exported method has a comment.

### Risk
Low. Comment-only change in a test fake; no protected paths, interfaces or concurrency affected.

### Size
S. Files: `internal/executor/kube/api/fake/fake.go`.
