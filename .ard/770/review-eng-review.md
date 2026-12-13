---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/dashfocus.go"
    line: 243
    severity: low
    message: |
      The footer offers `h human` but never `H hold`, and with `n run now` in the Next tick box the cap of five drops `a approve`.
      This is acceptable, because `? all keys` lists everything, and the cap is tested. Plan step 2 mentioned `H hold` as optional, so no change is needed.
---
The change adds view 1 page-specific help, a width-capped footer, a key-consistency table test, footer width tests, new goldens and the docs update. It follows plan.md and the tests pass. Approved.

## Checks
- `make lint`: the full run hit an existing parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change did not touch. I ran `go vet ./internal/ui` and `gofmt -l internal/ui` separately, and both were clean.
- `go test ./internal/ui`: passes, including `TestDashKeyConsistency`, `TestDashFooterWidths`, `TestHelpForViewOneGroups` and `TestDashHelpGolden`.
- Diff coverage: not run with a coverage profile. The added functions `dashHelp` and `dashFooter` are exercised by the new tests across all boxes, widths and wiring combinations.
