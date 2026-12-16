---
role: engineer
status: done
attempt: 1
---
Reorders the return values of a test closure so the error comes last, clearing the staticcheck ST1008 finding.

## Changes
- internal/configcmd/config_test.go: in TestCheckAgentImage, `run` now returns (string, string, error); both call sites updated.

## Testing
Ran `go test ./internal/configcmd/`; passes. Behaviour unchanged.

## Open issues
None.
