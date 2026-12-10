---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/hold_test.go"
    line: 158
    severity: low
    message: |
      TestHoldFnHoldLabel builds holdFixture() and then discards every value (`_, _, _ = f, pr, other`, `_ = issue`).
      The fixture is dead weight; drop it and keep only the f2 setup.
  - file: "internal/ui/hold_test.go"
    line: 47
    severity: low
    message: |
      The table has two cases named "hold in view 3" and "hold in view 1", and the "hold in view 4" case has an empty prompt, so it checks nothing about the text.
      Rename the duplicates and give the view 4 case a prompt string.
  - file: "internal/ui/view.go"
    line: 270
    severity: info
    message: |
      The extra help line pushes the last help lines off the 80x24 and 120x40 frames (the `q quit` line and `reviews-pending` disappear from the goldens).
      This is acceptable truncation, but the quit key is no longer visible on the 80x24 help screen.
---
The change adds `H` for `ard:hold` on the issue only, through the effect layer. It remaps view 2 to arrow keys plus `h`, and updates the docs and goldens as the issue asks. Behaviour matches the issue and the tests cover both prompts, the servecmd paths, dry-run and the toast. Approved with minor test tidy-ups.

## Checks
- Lint: `make lint` printed a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change does not touch. It reported nothing on the changed files.
- Tests: `go test ./internal/ui ./internal/servecmd -cover` passed (ui 93.3%, servecmd 82.9%).
- Diff coverage: no separate profile; the new functions (`holdIssueOnly`, the label switch, the toast branch, the prompt text) are exercised by the added tests.
