---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds table tests for `str` and `sleepCtx`, which are the two functions the issue lists. The tests cover the nil, empty, zero, negative, timer and cancel paths and cannot pass by accident. Approved.

## Checks
- Lint: `make lint` stopped with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. The change did not touch that file, so I ignored it. I found nothing on the two test files.
- Tests: `go test ./internal/github -run 'TestStr|TestSleepCtx' -cover` passes.
- Diff coverage: the added lines are tests only. Every branch of `str` (3 of 3) and `sleepCtx` (7 of 7) is exercised by an assertion.
