---
role: engineer
status: done
attempt: 1
---
Brings docs/site/operations.md in line with the code: the paused-loop list, the Reaper causes, the janitor, and short descriptions of the stale, reviewfix and prwatch loops.

## Changes
- `docs/site/operations.md`: dropped the "help lists fewer names" remark; added one line each for `stale`, `reviewfix` and `prwatch`; paused list now includes digest and disk, and says the approvals watch skips its poll; Reaper table gains `outside_write`, `push_transient`, `push_protected`, `inputs_too_large` and `pr_create_failed`; `usage_limit` is "Not a failure; retried when the limit resets" and the lead-in no longer says every cause sets the failed label; new "Janitor" section; the Logs bullet and Backups line now point to it. The status-issue sentence and costs/disk names are untouched.

## Testing
`go test ./internal/docscheck/...` passes. `make docs-check` could not run here because `mkdocs` is not installed, so the strict build (including the `#janitor` anchor links) is unverified. Wording was checked against closeout.go, janitor.go, the reviewfix, prwatch and stale package comments, approvals.go and disknotice.go.

## Open issues
- `mkdocs build --strict` was not run; please check it in CI.
- The plan's cited `digest.go:79-80` was not re-read; the digest loop was already documented as running while paused, per the issue.
