---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/view.go"
    line: 361
    severity: low
    message: |
      The new help section is titled "View 2 (Pods)", and the docs/proposal.md bullet says "Pods" too. The issue notes that #740 renames the view to Issues, so this wording will need to change then. This is naming only and is consistent with the current `viewNames`.
  - file: "docs/proposal.md"
    severity: low
    message: |
      The filter paragraph is inserted in the middle of the `H` sentence. It splits "...the labels change through the effect layer, so `--dry-run` only logs", so the sentence is now hard to follow. Consider moving the view-2 filter text into its own bullet.
---
The change adds the four filters, `/` search, the header display and the shared `labels.HasArd` and `labels.Workable` helpers. It matches the issue and passes the targeted tests, so I approve. The remaining notes are low severity and do not block.

## Checks
- Lint: `make lint` runs `go vet ./...`. It reports only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')'`, a testdata file the change does not touch, so it was there before.
- Tests: `go test ./internal/ui ./internal/labels ./internal/snapshot -cover` passes. Coverage is ui 92.7%, labels 100% and snapshot 93.9%.
- Diff coverage: I did not run a per-line profile. The new filter, search, key and header code has dedicated tests in `stagesfilter_test.go`, and there are goldens for the workable and search views.
