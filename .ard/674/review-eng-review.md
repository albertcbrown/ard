---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 159
    severity: low
    message: |
      `calmOpen` is still not reset when `j`/`k` move the selection, when the view changes, or when a refresh removes the item, so the next card opens already expanded.
      `enter` with no items still flips an invisible flag. Reset `calmOpen` in `move` and on view switch, and make `enter` a no-op when there are no items.
  - file: "internal/ui/calm_test.go"
    line: 492
    severity: low
    message: |
      Zero tick times and a selected item that vanishes after a refresh are still only weakly covered; the vanish case ends in a loose `selectedIssue() != 0` check.
      Add a case with zero NextAt values and one that asserts the exact selection after the list shrinks.
  - file: "internal/ui/calm.go"
    line: 320
    severity: low
    message: |
      In the 100-139 column layout the left column is cut to half the width, so the golden frames show "…" where the "→ clear" action should be (calm-idle-120x40.golden lines 14-15). The action is the useful part of the row.
      Drop the title or text first and keep the action visible.
---
The calm view still matches plan.md and the previous round's findings are unchanged low-severity items; none block. Approved.

## Checks
- `go test ./internal/ui -cover`: ok, 93.2% statement coverage for the package.
- `make lint`: stops at `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`, a file this change does not touch, so it was already failing.
- Diff coverage by line was not examined beyond the package total.

## Previous findings
- internal/ui/keys.go (calmOpen not reset): still present.
- internal/ui/calm_test.go (weak edge-case coverage): still present.
- internal/ui/calm.go (oldest-by-issue-number heuristic, info): no longer applicable; the code comment states it and it needs no action.
