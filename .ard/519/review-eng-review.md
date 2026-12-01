---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change adds the three doc comments the issue asks for, with the wording plan.md specifies. It touches comments only, and each comment matches the code beneath it. Approved.

## Checks
- Lint: I did not run `make lint`. `gofmt -l internal/github` printed nothing.
- Diff coverage: skipped, because the change adds no code lines.
