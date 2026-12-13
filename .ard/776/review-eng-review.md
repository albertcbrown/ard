---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 45
    severity: info
    message: |
      The scanner page help lists Move, Look and Other only. The issue's other groups (Change the issue, Filter, Run) are left out on purpose, because no key does anything there. This matches the plan.
  - file: "docs/proposal.md"
    severity: info
    message: |
      The proposal said `n` runs the scanner from the scanner page, but the handler does nothing on `n`. The change now documents that `n` does nothing here, which matches the code. A maintainer may still want to decide whether `n` should work on this page.
---
The change adds a scanner-page help (`scannerHelp`), a `helpLinesFor` dispatch and an updated footer, as plan.md and the issue ask. The table test checks the keys both ways against the real handler, and the goldens and `docs/proposal.md` are updated. Approved.

## Checks
- Lint: `make lint` runs `go vet ./...` and a gofmt check. I ran `go vet ./internal/ui` and `gofmt -l internal/ui`, both clean on the changed package.
- Tests: `go test ./internal/ui` passes. This includes the new help-key consistency test, the footer width test, the goldens and the help-return test.
- Diff coverage: the new help functions and the footer change are exercised by the new tests. I did not produce a per-line profile.
