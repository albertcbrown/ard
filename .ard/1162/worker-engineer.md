---
role: engineer
status: done
attempt: 1
---
Adds tests for the three workspace-package findings: `ChmodReadOnly`, `MakeHome` and `defaultSidecarURL`. No production code changes.

## Changes
- remove_test.go: `TestChmodReadOnly` covers write bits cleared, exec bit kept, symlink target untouched, and an error for a missing root.
- populate_test.go: `TestMakeHome` covers success (paths and 0700 modes), an existing config dir, and a home that is a file.
- sidecar_test.go: `TestDefaultSidecarURL` and `TestNewDefaultsSidecarURL` check the default URL, directly and through `New`.

## Testing
Ran `go test ./internal/executor/workspace/ -cover` and `make lint test`; all pass.

## Open issues
None.
