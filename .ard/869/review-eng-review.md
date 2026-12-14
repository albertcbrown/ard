---
role: eng-review
status: done
attempt: 2
verdict: approve
findings:
  - file: "internal/ui/issuelist.go"
    line: 314
    severity: low
    message: |
      ilFooter still hardcodes the default key names, so the footer is wrong once keys are remapped. Build the hints from the key map in a follow-up.
---
The dispatch change in issuelist.go and keys.go matches plan.md. The new tests cover the open and confirm remaps and the list prompt-cancel case, so the previous blocking findings are fixed. Approved.

## Checks
- `go test ./internal/ui ./internal/keymap`: pass.
- `go vet ./internal/ui`: clean.
- `make lint` and coverage: not run, to stay within budget.

## Previous findings
- internal/ui/keys_remap_test.go (open and confirm remap tests): resolved. TestRemapIssueDetailOpenAndPrompt asserts that the new `open` key opens the job, that `enter` does nothing and that the new confirm key confirms.
- internal/ui/keys_remap_test.go (list prompt-cancel and open tests): resolved. TestIssueListEnterCancelsPrompt and TestRemapIssueListOpenAndEnter now exist.
- internal/ui/issuelist.go (ilFooter): still present, low, non-blocking.
