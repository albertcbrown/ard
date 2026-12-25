---
role: engineer
status: done
attempt: 1
---
Adds unit tests that execute three previously uncovered servecmd helpers: hasARDLabel, wantPRDetail and wiring.diskDenied. Production code is unchanged.

## Changes
- internal/servecmd/helpers_test.go (new): table-driven TestHasARDLabel and TestWantPRDetail, and TestWiringDiskDenied (nil gate, plus a low-disk case with a fake probe).

## Testing
Ran `go test ./internal/servecmd/ -run 'TestHasARDLabel|TestWantPRDetail|TestWiringDiskDenied' -v`; all pass. I did not rerun `make lint test`; the branch already held this implementation from an earlier run.

## Open issues
None.
