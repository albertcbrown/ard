---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help_test.go"
    line: 220
    severity: low
    message: |
      The "every key the help names works" loop omits `t`, which the view 2 help lists.
      Add `t` (on a card with ard:executor:failed) so the help and the key handling cannot drift for it.
---
The change follows plan.md: view 2 gets page-specific help, a shorter footer, PR/issue open toasts, `n` wake per column, the no-plan approve toast, and new hold prompt wording. All planned tests exist and pass. Approved; one non-blocking test gap.

## Checks
- Lint: `make lint` runs `go vet ./...`, which stops on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a testdata file this change did not touch). Nothing was reported on the changed files.
- Tests: `go test ./internal/ui` passes, including the new goldens.
- Diff coverage: not run with a profile. The new functions (`helpFor`, `helpLines`, `cardPR`, `stageWake`, `stagesFooter`, `PRURL`, `openURL`) are each exercised by the new tests.
