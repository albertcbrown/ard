---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner flagged one nolint directive in a merger test. In that test, a first harness tick's error result is thrown away. The fix stays in that one test file: handle or explicitly discard the result and drop the directive. It needs only engineering planning.

## Routing
- triage:engineer: decide how the first tick's result should be handled. If the error is expected to be nil, check it. If it may vary by case, discard it explicitly. Either way the directive goes, and the plan confirms the merger tests still pass.
- worker engineer: test-only edit in one file, verified with the configured lint and test run.

## Open issues
- The finding is in internal/merger/loop_test.go. No other open ard issue names that file, so this issue should not collide with any of them.
- If the first tick's error can't be handled cleanly, a maintainer can add the finding's fingerprint to the lint baseline instead.
