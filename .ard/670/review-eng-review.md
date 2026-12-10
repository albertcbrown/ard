---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 137
    severity: low
    message: |
      `expand` is only cleared by `esc`. Switching view or moving the selection leaves it set, so the detail panel stays expanded when you return to view 1 or change issue.
      Consider clearing `expand` on view switch.
  - file: "internal/ui/dashboard.go"
    line: 217
    severity: info
    message: |
      Small branches in tickBar, everyText, hjoin and detailRows are not covered. Package coverage is 92.5%. No action needed.
---
The dashboard follows plan.md: the renderer, ASCII fallback, goldens at three sizes, key handling and view renaming are all there, and the tests pass. Only minor polish findings remain, so this is approved.

## Checks
- `make lint`: it fails on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error). That file is not in this change, so I treated it as an existing problem. Nothing was reported for the changed files.
- `go test ./internal/ui -coverprofile`: passes, 92.5% coverage. Every function in dashboard.go is at least 66.7% covered. The gaps are minor branches.
