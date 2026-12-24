# Plan for #1326

## Implementation

### Steps
1. Edit `internal/github/fake/fake_test.go` (package `fake_test`, existing file): add `TestPeekBlockedBy`, a new test. No production code changes. It calls `Fake.PeekBlockedBy` (`internal/github/fake/fake.go:676`) by name, so the scanner finding is fixed.
   - Seed a blocker with `f.SeedIssue(github.Issue{Title: "blocker"})` and a blocked issue with `SeedIssue`. Call `f.SetBlockedBy(blocked, github.IssueRef{Number: blocker})`.
   - Case "live state": `f.PeekBlockedBy(blocked)` returns one ref with `Number == blocker` and `State` equal to the blocker's current state. Close the blocker if the fake has a close path (check `UpdateIssue` or similar), then peek again and expect the closed state and `StateReason`.
   - Case "no counting": `f.BlockedByCalls(blocked) == 0` after the peeks. Then call `f.BlockedBy(ctx, blocked)` and expect the count to be 1. A later `PeekBlockedBy` leaves it at 1.
   - Case "unknown or unset issue": `f.PeekBlockedBy(9999)` returns an empty or nil slice.
   - Case "foreign repo ref": `SetBlockedBy(blocked, github.IssueRef{Number: 5, Repo: "o/r", State: github.StateOpen})` is returned as given.
   - Case "copy": mutating the returned slice does not change a second `PeekBlockedBy`.

### Network inputs
None.

### Test plan
- Cases are listed in step 1, in `internal/github/fake/fake_test.go`. Run `go test ./internal/github/fake/ -run TestPeekBlockedBy -race`, then `make lint test`.
- Confirm that the test names the method and the package tests still pass.

### Risk
Low. The change is test-only. Open issues 1279 and 1269 plan to edit `fake.go`. If they change `PeekBlockedBy` semantics, this test may need updating. No protected paths are touched.

### Size
S. One file touched: `internal/github/fake/fake_test.go`, about 50 lines.
