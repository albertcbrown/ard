---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/detail.go"
    line: 380
    severity: low
    blocking: false
    message: |
      descLines returns up to h body lines plus one "↑ n more / ↓ n more" marker line, so the panel can be h+1 rows tall.
      When pack has little spare room (for example 80x24) the marker may be the line that gets cut. Consider reserving one row for the marker when the text overflows.
  - file: "internal/ui/detail.go"
    line: 409
    severity: info
    blocking: false
    message: |
      plan.md asked for the start time as `15:04Z`. The code prints `15:04`, and the panel does not say the time is UTC. Optional: add the Z or a header note.
---
The change follows plan.md. The body is copied from the cache to OpenIssue and truncated at 16,000 runes. Timeline gains start and duration. The detail page shows labels (`ard:` first), a cleaned, scrollable description and a newest-first job table with selection. The new tests cover the untrusted-text path, label order, job selection clamps, scrolling, edge sizes and the golden frames. Approved.

## Checks
- Lint: `make lint` printed only a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a fixture file the change did not touch. Nothing was reported on the changed files.
- Tests and coverage: `go test -cover ./internal/ui ./internal/snapshot ./internal/servecmd` passed (ui 93.5%, snapshot 94.3%, servecmd 82.3%). I did not run a per-line diff coverage profile. The new helpers (`sortLabels`, `descLines`, `jobRows`, `detailJobMove`, `detailScrollBy`) are all exercised by the new tests.
- Plan test names differ a little: there is no separate `TestDetailLabelsCleaned` or `TestDetailEnterInert`. The label escape case is folded into `TestDetailBodyCleaned` and the enter and esc cases into `TestDetailOpenURLEnterEsc`. The behaviour is covered.
