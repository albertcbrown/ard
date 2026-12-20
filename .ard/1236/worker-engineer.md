---
role: engineer
status: done
attempt: 1
---
Adds a per-scanner `exclude` config key, passed to executable scanners as `SCAN_EXCLUDE` and honoured by the cve scanner, so excluded directories are configurable instead of hard-coded.

## Changes
- Config, executor policy, scanner engine, cve scan script and merge.jq, and docs: as in the plan (unchanged by this round).

## Conflicts
- internal/scanner/engine_exec_test.go: kept both sides. Imports are merged (os, path/filepath, reflect). The exclude test (TestExecEngineScanExclude) and main's log-tail tests (TestScanErrorCarriesLogAndTail and its helpers) are both present.

## Testing
Ran `go test ./internal/scanner` after the merge; it passes. gofmt is clean and no conflict markers remain. I did not rerun the full suite.

## Open issues
None.
