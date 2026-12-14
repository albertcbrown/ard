---
role: engineer
status: done
attempt: 1
---
Makes every unchecked error return in internal/redact explicit, so the errcheck linter is clean. Cleanup-path calls are discarded with `_ =` and a comment; test setup calls now fail the test on error.

## Changes
- gitleaks.go: `os.RemoveAll` defer and the `f.Close` on the io.Copy error path are explicit best-effort discards.
- redact.go: cleanup-path `Close` and `Remove` calls in `Log` and `piiPass` are discarded explicitly with comments. Write-side Close and Flush error returns are unchanged.
- pii_test.go: `sec.Add` and `os.WriteFile` errors now call `t.Fatal`.
- redact_test.go: the `os.Chmod` restore and the probe `f.Close` are discarded explicitly. The large-write `f.Close` is checked.

## Testing
- `go test ./internal/redact/...` passes.
- `golangci-lint run ./internal/redact/...` reports no errcheck findings.
- No new tests. I did not run `make lint test`.

## Open issues
- The linter still reports 3 staticcheck QF1001 findings in rules.go, truncate.go and truncate_test.go. They are not part of this issue and I left them alone.
