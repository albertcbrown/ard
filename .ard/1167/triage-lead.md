---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The missing-tests scanner found that the unexported Linux-only helper peekChild in internal/jobexec is never run by tests. The fix is a test-only change in one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan a Linux-only test (build-tagged, or in a _linux_test.go file) that starts a child process, lets it exit, and checks that peekChild returns its pid without reaping it. Also cover the case with no exited child.
- worker engineer: add the test file. No production code should change.

## Open issues
- peekChild is in reap_linux.go, so its coverage only counts when tests run on Linux. The scan must run on Linux for this finding to clear, and the test must not break the build on other platforms.
- The waitid call sees every child of the test process. The test should not run in parallel with other tests that start subprocesses, and it should reap its own child afterwards.
