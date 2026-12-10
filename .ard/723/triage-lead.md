---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a job detail page to the `ard serve` command center. The page shows a job's facts from the state DB and lists its output files, and a read-only file view shows the close-out, the committed redacted log and the costs record. Part 2, the issue detail page with its job list, has merged (#728), so nothing blocks this work. The engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: plan the new job-facts interface in `internal/servecmd`, backed by `state.Job` and `JobUsage`. Also plan the UI job page and file view in `internal/ui`, which go through `Clean` and keep selection on `esc`, and the way committed redacted logs under `.ard/<n>/logs` and the costs record are found. The test plan covers the planted-token redaction test, untrusted-text tests, golden frames including the "no redacted copy yet" state, and `make lint test`.
- worker engineer: Go code, tests and golden frames in `internal/servecmd` and `internal/ui`, plus the command-center docs and help updates.

## Open issues
- The repository has only the engineer triage role. The engineer's plan must therefore also cover the page layout, the key help and footer, and the `docs/proposal.md` command-center update.
- Invariant 7, on redacted logs, is a hard constraint. The UI must read only the committed redacted copy, never a raw log, and must never run the redactor. The plan should name the exact path it reads and how it shows that no redacted copy exists yet.
- The `internal/ui` package must stay free of direct state DB and file system access. The data should come through an interface injected from servecmd, following the pattern the earlier parts used.
