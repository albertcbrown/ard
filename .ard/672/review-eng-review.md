---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/model.go"
    line: 122
    severity: medium
    blocking: false
    message: |
      Selection is a row index, so when a snapshot refresh regroups issues the highlighted row can silently become a different issue.
      View 3 re-sorts rows by group every second. An issue that moves from approve to waiting shifts every row below it, and the selection follows the index, not the issue. The approve confirm names the issue, so nothing is approved by mistake, but the detail pane jumps under the user. Remember the selected issue number and re-find its row after each snapMsg.
  - file: "internal/ui/masterdetail.go"
    line: 398
    severity: medium
    blocking: false
    message: |
      The Plan and Labels tabs of detailLines have no test, and the Log tab is only exercised for matching on the busy fixture.
      Coverage shows detailLines at about 67% and rows() at 33%. plan.md describes these tabs. Add a case that selects the queued row with a PlanURL and renders the Plan tab, and one that renders Labels.
  - file: "internal/ui/masterdetail.go"
    line: 392
    severity: low
    blocking: false
    message: |
      eventMatches compiles a regexp for every event on every render (once a second).
      Compile once per call to the Log tab, or avoid the regexp and match on the number with a boundary check.
  - file: "internal/ui/masterdetail.go"
    line: 152
    severity: low
    blocking: false
    message: |
      m.selected keeps its numeric value when the user switches view, but rows() differs between view 3 and the other views, so the same index can point at another issue.
      This is clamped on the next refresh, and a/o act on sel() for the active view only. Consider resetting or re-mapping the selection when the view changes.
---
The change adds view 3 as plan.md describes: grouped list, tabbed detail, three breakpoints, an ASCII fallback, and goldens at the requested sizes. Tests pass and the logic is sound. The findings are non-blocking: selection follows the row index across refreshes, and some detail tabs are untested.

## Checks
- Lint: `make lint` fails in `go vet ./...` on `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That file is not part of this change, so I treated it as an existing problem. `gofmt -l internal/ui` and `go vet ./internal/ui/` are clean.
- Tests and coverage: `go test ./internal/ui/ -coverprofile` passes with 90.1% of statements covered. Uncovered added code: the non-view-3 branch of `rows()`, the Plan and Labels cases of `detailLines`, and small branches of `bar`, `rowWord`, `etaText`.
- Network checksums and fetched files: the change fetches nothing.
