---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/help.go"
    line: 355
    severity: info
    message: |
      The detail help lists exactly the keys in the detail switch in keys.go, plus the common keys (r, ctrl+l, ctrl+c, q). It notes the j/k difference from view 2 and that a is absent here. No action needed.
---
The change adds issue-detail help, a 4-5 key footer, a table test that checks listed keys against the key handler, regenerated goldens and the proposal update. It matches the issue, and I found no blocking problems.

## Checks
- Lint: `make lint` stopped on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error). That file is not in this change, so I treated it as pre-existing. `gofmt -l internal/ui` reported nothing.
- Tests: `go test ./internal/ui/ -cover` passed with 94.3% statement coverage. The new `TestDetailKeyConsistency`, `TestDetailFooterWidths`, `TestDetailHelpGroups` and `TestDetailHelpGolden` cover `detailHelp`, the `helpLinesFor` branch and the footer change.
