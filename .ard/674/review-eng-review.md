---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 124
    severity: low
    message: |
      The expanded card state (`calmOpen`) is not reset when `j`/`k` change the selected item, when the view changes, or when a refresh removes the item.
      The next item then opens already expanded, and `enter` with no items flips an invisible flag. Reset `calmOpen` in `move` and on view switch, and make `enter` do nothing when there are no items.
  - file: "internal/ui/calm_test.go"
    line: 117
    severity: low
    message: |
      plan.md's edge cases "zero tick times" and "selected item vanishing after a refresh" are only weakly covered. The vanish case ends in an assert that `selectedIssue() != 0`, and no test uses zero `NextAt` values.
      Also, the golden test sits in calm_test.go where plan.md names ui_test.go; this is harmless.
  - file: "internal/ui/calm.go"
    line: 291
    severity: info
    message: |
      The ordering by issue number is a heuristic for "oldest". The code comment states it, which is fine.
---
The calm view matches plan.md: it has the three breakpoints, the Do next card, j/k/enter/esc/o handling, the ASCII fallback and all six goldens. Tests pass and I found no blocking bugs; only minor state-reset and coverage gaps remain.

## Checks
- `go test ./internal/ui -cover`: ok, 91.2% statement coverage for the package.
- `make lint`: stops at `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`, a file this change does not touch, so it was already failing. The `go vet` step ran before it.
- Diff coverage by line was not examined beyond the package total.
