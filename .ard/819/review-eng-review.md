---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds Live.AddBlockedBy to the forwarding table test and to the synthetic-number rejection test, covering both the n and blocker guards. This is what the issue asks for, and the tests pass. Approved.

## Checks
- Lint: no repository lint entry point was run. I used `gofmt -l internal/effects` as the fallback, and it reported nothing.
- Tests: `go test -cover -run TestLiveForwarding ./internal/effects` passes.
- Diff coverage: the test calls AddBlockedBy on the success path, the error-wrapping path, and the invalid n and invalid blocker paths, so all 5 statements in live.go:99-107 run. I did not produce a coverage profile.
