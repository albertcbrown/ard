---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 163
    severity: low
    blocking: false
    message: |
      `return m, m.stageWake()` mutates m (the toast) inside the call while m is also a return operand.
      Go leaves the order of reading m versus the call unspecified. It works today (the Done-column test sees the toast), but assign the cmd to a variable first, then return m, cmd.
---
View 2 help, footer, hold prompt, `n`/`o`/`a` behaviour and goldens follow plan.md, and every added function is covered by tests. Approved with one low-severity clarity note.

## Checks
- Lint: `make lint` exits 0. It prints a parse error for `internal/roles/testdata/docs/skips/src/_x.go`, a fixture the change did not touch.
- Diff coverage: `go test ./internal/ui -coverprofile` passes at 92.7%. helpFor, helpLines, PRURL, openURL, cardPR, stageWake, stagesFooter and holdPromptLine are all 100%.
