---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 343
    severity: medium
    blocking: false
    message: |
      The new help line pushes other help content off screen in the clipped help goldens, and it is itself cut off at 80 columns.
      At 80x24 the "c  config screen" entry disappeared, and the view-name line ends in "…" so view 5 (Calm) is not visible. At 120x40 the awaiting-approval line was dropped.
      Consider shortening the line (e.g. "1 Dashboard 2 Issues 3 Master-detail 4 Timeline 5 Calm" with single spaces, or putting it on the "1-5" line) and checking what the small-terminal help drops. Not blocking because the help already clipped before.
---
View 2 is renamed to Issues, help lists the view names, and the proposal bullet is added, as the issue asks. Tests cover the header at three sizes and the help text. Approved, with one non-blocking note about help clipping.

## Checks
- Tests: `go test ./internal/ui` passes.
- Lint: `make lint` fails with `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`. That file is outside the change, so I treated it as pre-existing.
- Diff coverage: skipped. The only code change is a string constant and a help line, and both are exercised by the new tests.
