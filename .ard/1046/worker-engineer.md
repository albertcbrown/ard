---
role: engineer
status: done
attempt: 1
---
Handles the two unchecked Close errors in the reviewfix test harness cleanups, reporting real close failures via t.Errorf instead of ignoring them.

## Changes
- internal/reviewfix/harness_test.go: the store and dry-run effects cleanups now check the Close error and call t.Errorf.

## Testing
The previous run failed in internal/roles (TestMissingTestsScanFailures): the sandbox temp directory vanished mid-test ("creating work dir: no such file or directory"). That is unrelated to this change. Rerunning that test alone passes, and the reviewfix tests passed in the earlier full run. No new tests, since this is a test-helper change.

## Open issues
- The roles failure was a flaky environment issue with the temp dir, not caused by this change. I did not change anything for it.
