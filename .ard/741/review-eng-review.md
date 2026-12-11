---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 232
    severity: info
    message: |
      The footer for a card with an issue now reads `enter detail  w why`. The issue only asked that `enter detail` stay true, so `w why` is a small addition. It is useful and harmless, and the line is cut by the ellipsis at 80 columns.
---
The change matches the issue. `enter` opens the detail from every issue card, and `esc` reselects the card by issue number, searching the current stage first and then every stage. Cards with no issue do nothing and the footer says so. The inline why moved to `w`. Tests cover each case in the issue's test list.

## Checks
- Lint: `make lint` printed only an error from `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change does not touch. Nothing was reported on the changed files.
- Tests: `go test ./internal/ui` passes. The new tests are the enter table over all six stages, the why toggle on `w`, esc to the same card, an issue that moved stage, the `j` jump to another blocked issue, an issue that is gone, and the job page round trip.
- Diff coverage: not measured. Reading the code, every added branch in `selectCardIssue`, `stageKey` and the footer has a test.
- Docs: `docs/proposal.md` has the new keys sentence, and the column hint was updated and its goldens regenerated.
