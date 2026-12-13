---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A test-only reliability fix: two tests that exec a freshly written temp script use 5 s deadlines that fail under load on macOS. The engineer plans longer test deadlines, an injectable executor timeout for the servecmd test, and a sweep for similar tests; there is no user-visible change, so only engineer planning is needed.

## Routing
- triage:engineer: pick the new deadlines, decide how to make the executor's docker timeout injectable without changing production behaviour, and list any other tests with the same pattern.
- worker engineer: test changes in internal/setupcmd and internal/servecmd, plus a small test seam if needed.

## Open issues
None.
