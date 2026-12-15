---
role: engineer
status: done
attempt: 1
---
Makes the ignored errors in internal/scanner explicit (`_ = x.Close()`, `_ = os.Remove(tmp)`), so errcheck no longer reports them. No behaviour changes.

## Changes
- engine_agent.go: four deferred Close calls (rc, root twice, f) discard the error explicitly.
- engine_exec.go: deferred rc.Close discards the error explicitly.
- logredact.go: best-effort os.Remove of the temp file is discarded explicitly.
- harness_test.go, loop_test.go, pipeline_test.go: test cleanup and deferred Close calls discard the error explicitly.

## Testing
Re-grepped all eight sites: all are now explicit discards. `go vet ./internal/scanner/` and `go test ./internal/scanner/` pass. No new tests, since behaviour is unchanged.

## Open issues
None.
