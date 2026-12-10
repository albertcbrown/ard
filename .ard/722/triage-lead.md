---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds an issue detail page to the `ard serve` command center. The page shows the issue link, labels, a cleaned and scrollable description, and the issue's jobs. It also adds a body field to the open-issue snapshot, filled from the serve command's open-issues cache. Part 1 (box focus) has already merged, so nothing blocks this work, and it goes to the engineer for a plan and implementation.

## Routing
- triage:engineer: plan the changes in `internal/snapshot` (new body field), `internal/servecmd/snapshot.go` (fill it from the cache) and `internal/ui/detail.go` (page layout, keys, job list). Also plan the untrusted-text tests and the golden-frame tests.
- worker engineer: Go code change with unit and golden tests, checked with `make lint test`.

## Open issues
- The change spans three packages and adds a key that opens the browser. This repository has no architect, designer or documentation-planner triage role, so the engineer's plan must also cover the layout and the key help.
- Selecting a job with `enter` depends on part 3 of the parent issue, which has not landed. Until then the plan should leave `enter` inert or as a stub.
- The browser-open side effect for `o` should follow the existing pattern for injected side effects in `internal/ui` and honour dry-run, so the UI stays free of direct process or network calls.
