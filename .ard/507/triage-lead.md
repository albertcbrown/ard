---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A docs scanner found three exported methods on the test fake in internal/executor/kube/api/fake that have no doc comments. The fix is to add Go doc comments in a single file, with no change in behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the methods to document (CreatePod, DeletePod, CreateSecret in fake.go) and the check to run.
- worker engineer: add the doc comments.

## Open issues
- Other exported methods in the same file, such as GetPod, ListPods and DeleteSecret, may also lack doc comments. The engineer can document them too so the scanner does not file them later.
