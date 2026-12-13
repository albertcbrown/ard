---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 114
    severity: low
    message: |
      The Move row `1-5  tab/shift+tab   switch view / next or previous view` is hard to read as plain words.
      Consider two rows (`1-5` switch view, `tab / shift+tab` next / previous view). The key-consistency test only checks substrings, so it would still pass.
---
The change adds Calm page help, a view-5 footer, regenerated goldens and the proposal update, all as the issue asks. The key-consistency test checks both directions (listed keys have an effect, handled keys are listed), and the ui package tests pass. Approved.

## Checks
- Lint: `make lint` stopped at `go vet` on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is not in the change and the failure was there before it. No problems were reported on the changed files.
- Tests: `go test ./internal/ui/` passes.
- Diff coverage: not measured separately. The new `calmFooter` and `calmHelp` are exercised by `TestCalmFooterWidths`, `TestCalmFooterOverrides`, `TestHelpForViewFiveGroups`, `TestCalmKeyConsistency` and `TestCalmHelpGolden`.
