---
role: engineer
status: done
attempt: 1
---
Adds a Go outdated-direct-dependency check to the built-in lts scanner: a shared jq program that builds findings, a Go parser for go list output, and fail-closed handling per go.mod directory. The plan has seven steps with fixture-based tests and a proposal update. Size L, risk low to medium.

## Open issues
- `.ard/config.yaml` sets `group_size: 1` for the lts scanner, so one-issue-per-directory batching only takes effect after a maintainer raises it; agents may not edit that file.
- The live copy `.ard/scanners/lts/` is protected, so a maintainer must copy the built-in role there after merge.
- The worker must confirm that `go list -u -m` with `-mod=mod` works on a read-only worktree; the plan gives a fallback of running in a temporary copy of `go.mod` and `go.sum`.
- Go reports only same-major updates, so Go findings are always low severity.
