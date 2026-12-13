---
role: engineer
status: done
attempt: 1
---
Fixes the four errcheck findings in the fake Kubernetes API test file by checking every previously ignored error. Test-only change.

## Changes
- internal/executor/kube/api/fake/fake_test.go: new `mustCreate` helper that fails the test when CreatePod errors, used at all unchecked CreatePod calls; SetContainer and ListPods results are checked with t.Fatal; `readAll` checks the error from `rc.Close` and reports it with t.Errorf.

## Testing
Ran `go vet` and `go test` for the fake package (pass), and `golangci-lint run` on it (0 issues). Existing tests are unchanged in behaviour, including the Calls() assertion.

## Open issues
None.
