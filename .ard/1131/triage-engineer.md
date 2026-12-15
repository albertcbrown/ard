---
role: engineer
status: done
attempt: 1
---
Rewrites one untagged switch in the kube role-image token lookup as a tagged switch on the response status code, with no behaviour change. Size S, risk low.

## Open issues
- Issue #1144 covers lint findings in the same package and may conflict with this change.
