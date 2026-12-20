---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lts scanner reported that the direct dependency modernc.org/sqlite is two minor releases behind (v1.62.0, latest v1.64.0). This is a narrow version upgrade within the same major version, already on the approved tech stack, so it needs only an engineer plan and an engineer worker.

## Routing
- triage:engineer: confirm the target version, the go.mod/go.sum updates (including any modernc.org/libc or related indirect bumps) and the test run with CGO off.
- worker engineer: dependency upgrade with go mod tidy and make lint test.

## Open issues
- The upgrade jumps minor versions, so the bundled SQLite release may change. The engineer should check the release notes for behaviour changes that affect the controller and scanner state databases.
- Issue 1295 also edits go.mod and go.sum. If both land at once, expect a merge conflict.
