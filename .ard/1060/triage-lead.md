---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported 19 low-severity errcheck findings, all in the internal/servecmd package: Close and Release calls whose errors are dropped, mostly in defer statements and test cleanups. This is a narrow fix inside one package, with no new interface, dependency or user-visible behaviour, so it only needs the engineer's plan.

## Routing
- triage:engineer: pick a consistent way to handle each dropped error (check it, log it, or discard it explicitly in deferred cleanup and tests), and confirm that `make lint test` passes.
- worker engineer: code change limited to the internal/servecmd source and test files.

## Open issues
- One finding concerns a deferred print of the log path to stderr in serve.go. Whatever fix is chosen should keep that output exactly as it is now.
