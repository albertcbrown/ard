---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/github/fake/fake.go"
    line: 691
    severity: low
    message: |
      The ListPRs and ListPRFiles doc comments are single very long lines.
      Wrapping them at about 80 columns would match the rest of the file. This is optional.
---
The change adds the three doc comments the issue asks for, each starting with the method name. I checked them against the code and they are accurate: ListLabels sorts by name, ListPRs defaults to open PRs and clears MergedBy, and ListPRFiles returns a copy or an error wrapping ErrNotFound. Approved.

## Checks
- Lint: the repository lint entry point was not run. `go build ./internal/github/fake/` succeeded and `gofmt -l` reported nothing.
- Diff coverage: skipped; the change adds only comments.
