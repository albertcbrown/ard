---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/model.go"
    line: 84
    severity: low
    message: |
      The doc comment "New returns a Model..." now sits above the viewNames var instead of above New.
      Move viewNames above that comment so the comment documents New again.
  - file: "internal/ui/view.go"
    line: 130
    severity: info
    message: |
      The key-hint footer is 85 cells wide, so at 80 columns it is cut with an ellipsis and "q quit" is lost. Consider a shorter hint line.
---
The change implements the frame, view switcher, brand/version plumbing, Running heading, full-screen help and redraw keys as the issue asks. It has tests for each, and I found no correctness problems.

## Checks
- `go test ./internal/ui ./internal/cli ./internal/servecmd`: all pass.
- `make lint`: `go vet ./...` stopped at a parse error in `internal/roles/testdata/docs/skips/src/_x.go`. That is a testdata file this change did not touch. I did not get further lint output, and I did not run a separate format check.
- Diff coverage: not measured with a profile. The new key handling, heading, frame, help, shrink and resize paths each have a named test in `ui_test.go`, and the version path has `TestServeVersion`.
- Network checks: none needed, since the change fetches no files.
