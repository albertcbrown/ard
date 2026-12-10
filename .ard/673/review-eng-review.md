---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/timeline.go"
    line: 386
    severity: medium
    message: |
      tlSel is only clamped in tlMove. When a new snapshot has fewer items than tlSel, tlList highlights nothing and enter opens no why line.
      Clamp tlSel to len(items)-1 at render time (or when the snapshot is replaced), and add a test that shrinks the list while an item is selected.
  - file: "internal/ui/timeline.go"
    line: 174
    severity: low
    message: |
      The ticks panel draws one diamond per loop, not the repeats at the loop interval that plan.md step 3 describes. TickView has no interval field, so this is a reasonable deviation, but the PR should say so.
      An active tick shows "next running" in the right column.
  - file: "internal/ui/timeline.go"
    line: 237
    severity: low
    message: |
      At 80x24 the narrow layout leaves the Not-workable list room for about one row, so three of four items are only reachable by scrolling with j/k. The housekeeping and legend rows use up the vertical space.
---
The change adds view 4 with its keys, goldens and the planned tests, and it matches plan.md. The remaining findings are non-blocking, so I approve.

## Checks
- `make lint`: `go vet ./...` stopped on `internal/roles/testdata/docs/skips/src/_x.go` (expected ')', found 'EOF'). That file is a test fixture the change does not touch. The gofmt step did not run because vet failed.
- `go test ./internal/ui -run Timeline`: passes.
- Diff coverage: every function in timeline.go is executed, and the lowest is `isUTF8` at 75%. The keys.go branch is covered by TestTimelineKeys.
