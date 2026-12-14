---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change discards the `fmt.Fprintf` results on both hash writes (lines 850 and 886), which fixes the errcheck findings in the issue. `hash.Hash` writes never return an error, so ignoring the result is safe, and nothing else changed.

## Checks
- Lint: the Makefile `lint` target is `go vet` plus `gofmt -l`. I ran both on `internal/github/fake` and they were clean. `golangci-lint run ./internal/github/fake/...` reported 0 issues.
- Diff coverage: skipped. The change only discards return values, so it adds no new logic to cover.
