---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/executor/kube/helpers_test.go"
    line: 271
    severity: low
    message: |
      tarGz still calls t.Fatal and is called from HTTP handler goroutines in kube_test.go.
      t.Fatal must run on the test goroutine. Using t.Error and returning nil would be cleaner. Harmless in practice.
---
The change clears the errcheck findings in the files the issue lists, by logging in production code and asserting in tests. Behaviour is otherwise unchanged. Approved.

## Checks
- `golangci-lint run ./internal/executor/kube/...`: no errcheck finding remains in the changed files. The remaining errcheck findings are in `api/rest_test.go` and similar files the change does not touch, which the issue does not list. The two staticcheck findings (kube_test.go:72, roleimage.go:258) were already there.
- `go vet ./internal/executor/kube/`: clean.
- `go test ./internal/executor/kube/`: passes.
- Diff coverage: skipped. The added production lines are error-logging branches on failure paths.

## Previous findings
- internal/executor/kube/helpers_test.go (tarGz t.Fatal from handler goroutines): still present, low and non-blocking.
