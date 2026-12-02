---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner reports that the exported `Command` handler in `internal/labels/labelsync/cmd.go` is never run by the module's tests. The fix is test-only and stays inside one package, so it needs just an engineering plan and the engineer worker.

## Routing
- triage:engineer: plan a test in `internal/labels/labelsync` that calls `Command` by name and runs its statements without touching the network. For example, the test can make it fail early through a bad config path or missing GitHub auth, or run it in dry-run mode against a temporary repo. The plan should also give the test command.
- worker engineer: add the test in `cmd_test.go`. No production code or user-visible behaviour changes.

## Open issues
- `Command` builds real GitHub auth and effects clients. The test must reach its statements without real credentials or network calls, for example by taking error paths or using dry-run mode. If that can't be done, a small refactor that lets the test inject the opener may be needed, and it should stay inside this package.
