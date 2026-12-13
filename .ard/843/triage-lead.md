---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found three functions in internal/ui with no direct test: Model.View, OpenBrowser and PRURL. Fixing it only means adding tests inside internal/ui. Production behaviour does not change, so the engineer alone plans it.

## Routing
- triage:engineer: plan tests that call Model.View, OpenBrowser and PRURL by name and run their statements.
- worker engineer: add the tests to internal/ui test files.

## Open issues
- OpenBrowser starts a real process (open on macOS, xdg-open elsewhere). The test must not launch a browser on a developer machine or in CI. One way is to put a stub opener first on PATH in a temporary directory. The plan should name the approach it picks.
- Open issue #844 is another missing-tests issue for the same package, presumably with different findings. Both may edit the same test files (for example open_test.go or ui_test.go), so their branches could conflict.
- Open issue #776 plans changes to internal/ui/keys.go. It should not overlap with these test-only changes.
