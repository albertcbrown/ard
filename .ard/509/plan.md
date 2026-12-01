# Plan for #509

## Implementation

### Steps
1. In `internal/executor/kube/api/fake/fake.go`, add a doc comment directly above `func (f *Fake) ListPods(_ context.Context, ns, labelSelector string) ([]api.Pod, error)` (currently line 124, after `parseSelector`). Suggested text: `// ListPods returns copies of the pods in ns whose labels match labelSelector. The selector is "k=v,k2=v2" (equality only); an empty selector matches every pod in ns, and an unsupported selector returns an error.` It must start with `ListPods`, per the Go doc comment convention. No code changes. This clears the scanner finding.

### Network inputs
None.

### Test plan
- No new tests; behaviour is unchanged.
- Run `make lint test` (per CLAUDE.md). Check with `go doc ./internal/executor/kube/api/fake Fake.ListPods` that the comment appears.
- Failure case: if lint reports a gofmt or comment-format problem, run `make fmt`.

### Risk
Low. This is a comment-only change in a test fake. It touches no protected paths, public interfaces, migrations, security-sensitive code or concurrency.

### Size
S (about 2 changed lines). File touched: `internal/executor/kube/api/fake/fake.go`.
