---
role: engineer
status: done
attempt: 1
---
Replaces one WriteString(Sprintf) call in the closeout cause test with a direct Fprintf call. The plan has one step and a test run plus lint run to verify it. Size S, risk low.

## Open issues
- Issue 1145 (a different lint finding in the same package) may conflict when merged.
