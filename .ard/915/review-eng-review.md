---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change checks every unchecked error the issue lists (CreatePod, ListPods, SetContainer, rc.Close) in fake_test.go. It adds a small `mustCreate` helper and changes no production code. Approved.

## Checks
- Lint: `golangci-lint run ./internal/executor/kube/api/fake/...` reported 0 issues. `make lint` failed on a parse error in an unrelated testdata file (`internal/roles/testdata/docs/skips/src/_x.go`), so I ran the package-scoped command instead.
- Tests: `go test ./internal/executor/kube/api/fake/` passes.
- Diff coverage: skipped. The change only touches test code.
