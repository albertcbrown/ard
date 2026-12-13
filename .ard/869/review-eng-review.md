---
role: eng-review
status: done
attempt: 1
verdict: changes
findings:
  - file: "internal/ui/keys_remap_test.go"
    line: 443
    severity: high
    blocking: true
    message: |
      TestRemapIssueDetailOpenEnterInert cannot fail on the remapped `open` key, and plan.md's `open` tests are missing.
      It never asserts that the new key (`l`) opens a job. Its final check `m.detail && m.jobPage` is only an "inconsistent state" check. Rebuild it as plan.md's TestRemapIssueDetailOpenAndPrompt: after `open: ['l']`, `l` opens the job (needs a model with a job) and `enter` does nothing. Also add the test for the confirm remap, where the new key confirms a hold prompt opened from detail.
  - file: "internal/ui/keys_remap_test.go"
    line: 344
    severity: high
    blocking: true
    message: |
      Two test-plan cases from plan.md were not written. TestIssueListEnterCancelsPrompt (a prompt opened from the list, `enter` cancels) does not exist.
      TestRemapIssueListOpenAndMove is only half covered: nothing checks that a remapped `open` opens the detail from the list, or that `enter` stops opening it. Add both.
  - file: "internal/ui/issuelist.go"
    line: 311
    severity: low
    message: |
      ilFooter still hardcodes the default key names (j/k, enter, /, f, l, s). With remapped keys the footer is now wrong.
      Build the hints from the key map, or note in the PR that this is left for a follow-up.
---
The dispatch change in issuelist.go and keys.go follows plan.md and the existing tests pass. Two of plan.md's test-plan cases are missing, though (open and confirm remaps, and the list prompt-cancel test), and the open test that was written cannot fail on the remap. That needs changes.

## Checks
- `go build ./...` and `go vet ./internal/ui`: clean.
- `go test ./internal/ui ./internal/keymap`: pass.
- Lint (`make lint`) and coverage: not run, to stay within budget. The changed code is mostly switch arms, which the new tests exercise except for the `open` arms noted above.
