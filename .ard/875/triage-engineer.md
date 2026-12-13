---
role: engineer
status: done
attempt: 1
---
Fixes the 11 unchecked-error lint findings in the kube REST client package. Production code gets an explicit ignored close on two deferred body closes, and the tests check or explicitly discard each error. Size S, risk low.

## Open issues
None.
