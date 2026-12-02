---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a reliability fix in the controller's push path. When a push fails, git's porcelain rejection reason should be kept (scrubbed) in the returned error and the logs, and GitHub's server-side pack and quarantine failures should be classified as transient so close-out retries instead of failing the job. The work sits mainly in `internal/gitx` (`write.go`, `gitx.go`), with knock-on effects checked in the committer and close-out paths and a matching update to the retry text in `docs/proposal.md`. The engineer triage role can plan it.

## Routing
- triage:engineer: implementation steps for keeping and scrubbing porcelain stdout in push errors, new transient markers with table tests on real samples, the classification order, and the proposal doc update.
- worker engineer: Go change in the gitx push path with unit tests, plus the doc edit.

## Open issues
- The optional semaphore or jitter for concurrent pushes per repo is out of scope here unless a maintainer wants it in this issue; the issue itself suggests a separate one.
- Scrubbing stdout before it goes into an error touches the redaction invariant (PRODUCT.md, Quality bar). The plan should make sure push secrets never appear in the new error text.
- No architect, product-manager or documentation-planner triage roles exist in this repository, so the engineer plan must also cover the behaviour change (more failures become automatic retries) and the docs/proposal.md text.
