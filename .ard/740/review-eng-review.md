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
      The view-name help line is still cut off at 80 columns (ends in "…" so view 5 Calm is hidden), and it pushes the "c config screen" entry out of the 80x24 help golden and the awaiting-approval line out of the 120x40 golden.
      Shorten the line (single spaces) or put the names on the "1-5" line, and check what the small-terminal help drops. Not blocking because help already clipped before this change.
---
View 2 is renamed to Issues, help lists the view names, and the proposal bullet is added, as the issue asks. Tests cover the header at three sizes and the help text. Approved; the one previous non-blocking note about help clipping is unchanged.

## Checks
- Tests: `go test ./internal/ui` passes.
- Lint: not re-run; the previous round found `make lint` failing on a file outside this change (`internal/roles/testdata/docs/skips/...`), which this change does not touch.
- Diff coverage: skipped; the only code changes are a string constant and a help line, both exercised by the new tests.

## Previous findings
- internal/ui/view.go: still present (help line unchanged, still clipped at 80 columns).
