---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 63
    severity: low
    blocking: false
    message: |
      The "Choose what you see" group holds only `n`, which wakes a loop and does not change what you see.
      This is a temporary state until #744 and #745 land and add f/F, / and R. Consider moving `n` to "Look" or renaming the group if those issues are delayed.
  - file: "internal/ui/model.go"
    line: 263
    severity: low
    blocking: false
    message: |
      The approve toast is rebuilt from `msg.role` and ignores the controller's own line whenever the role is non-empty and the line is not a dry-run line.
      That matches the issue's wording. If the controller line ever carries extra detail, it is dropped here.
---
The change matches the issue and plan: view-2 help via `helpFor`, a footer that fits 80 cells, prompts drawn over the board, per-column `n`, `o` on PR cards, `w` for why and the new toasts. Tests cover each of these. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. It stops on a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch. `gofmt -l internal/ui` and `go vet ./internal/ui/` are clean.
- Tests and coverage: `go test ./internal/ui/ -cover` passes, with 92.7% coverage. The new functions (`helpFor`, `stageWake`, `stagesFooter`, `cardPR`, `openURL`, `PRURL`) are exercised by the new tests.
- The key-consistency test checks every key in the help, and every a-z and A-Z key that has an effect, against the help text.
