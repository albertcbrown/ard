---
role: engineer
status: done
attempt: 1
---
Clears the errcheck findings in the kube API client package: deferred response-body closes in the REST client and unchecked errors in its tests.

## Changes
- internal/executor/kube/api/rest.go: both `defer resp.Body.Close()` become `defer func() { _ = resp.Body.Close() }()`.
- internal/executor/kube/api/rest_test.go: handler writes and closes use `_, _ =` / `_ =`; handler JSON decode/unmarshal/encode errors call `t.Errorf` (EOF tolerated for the possibly empty bodies); `os.WriteFile` and `CreateSecret` failures call `t.Fatal`; the header-checking `GetPod` calls discard results.

## Testing
`go test ./internal/executor/kube/api/` passes; gofmt and go vet clean. golangci-lint reports no findings in rest.go or rest_test.go.

## Open issues
- golangci-lint still reports 7 errcheck findings in internal/executor/kube/api/fake (fake_test.go), a separate package not in this issue's file list; left unchanged.
