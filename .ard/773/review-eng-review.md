---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/calm.go"
    line: 366
    severity: info
    message: |
      The footer's 80-cell limit is checked by a test but not enforced in code. Today's longest footer is well under 80, so no action is needed.
---
The Calm page help and footer match the issue. The table test checks both directions against the key handler: every listed key has an effect, and every key in the ASCII sweep that has an effect is listed. Approved.

## Checks
- Lint: `make lint` stops on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error). That file is a test fixture the change did not touch, so I ignored it. `gofmt` printed nothing for the changed files.
- Tests: `go test ./internal/ui -cover` passes at 94.1% coverage. The new calmHelp, calmFooter and the view.go branch are all executed by the new tests and goldens.
