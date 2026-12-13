---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/issuelist.go"
    line: 561
    severity: medium
    blocking: false
    message: |
      ilBarRows (the filter bar drawing) and checkbox have 0% coverage; no test or golden renders the open filter bar.
      A drawing bug (wrong width, unclean label, overflow at 80x24) would go unnoticed. Add a golden or a width test with the bar open.
  - file: "internal/ui/issuelist.go"
    line: 306
    severity: low
    blocking: false
    message: |
      ilFooter (50%) and ilTitleLine (67%) have untested branches, such as the chips for status, label and search. Add a case that sets those filters and checks the title line.
---
The change matches plan.md: view 2 is renamed, view 6 is added with search, filters, sort, enter/esc and help, and the snapshot carries the data. The only gap is an untested filter-bar rendering, which does not block.

## Checks
- Lint: `make lint` printed only dependency downloads and a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That file is a testdata fixture the change did not touch. Nothing was reported on the changed files.
- Tests with coverage: `go test -cover` on ui (93.8%), snapshot (92.9%) and github (88.8%) pass.
- Diff coverage: the added code in `internal/ui/issuelist.go` is mostly executed. The exceptions are `ilBarRows`, `checkbox` and parts of `ilFooter` and `ilTitleLine`.
- Not run: the 400-issue cost lookup performance (the plan accepted the per-issue `issueCost` cache).
