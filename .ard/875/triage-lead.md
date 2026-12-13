---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns in the kube REST client package, one in rest.go and the rest in its test file. The fix is narrow and changes no behaviour, so only the engineer needs to plan it before the engineer worker makes the change.

## Routing
- triage:engineer: decide how to handle each unchecked error (deferred body close in rest.go, test helpers in rest_test.go) and confirm that make lint test passes.
- worker engineer: small lint fix in one package, with no change to the public interface.

## Open issues
- Open issues #873 and #874 cover errcheck findings in the parent package internal/executor/kube. They are a different scanner group, not duplicates, but they touch neighbouring code, so their pull requests may need to land one after another.
