---
role: engineer
status: done
attempt: 1
---
Adds unit tests that run `checkbox`, `ilBarRows` and `jobName` in internal/ui, which the missing-tests scanner reported as never executed. No production code changes.

## Changes
- internal/ui/issuelist_bar_test.go (new): `TestChecked`, `TestIlBarRows` (row content, checkbox state, width limit) and `TestIlBarRowsScroll` (scroll window, h=1 clamp, selection past the end).
- internal/ui/detail_jobname_test.go (new): `TestJobName`.

## Testing
Ran `go test -coverpkg=./... -coverprofile=... ./internal/ui` and it passed. Coverage of `checkbox`, `ilBarRows` and `jobName` is 100% each. gofmt reports nothing. I did not run `make lint test`.

## Open issues
None.
