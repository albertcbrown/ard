---
role: engineer
status: done
attempt: 1
size: L
risk: medium
---
Adds per-ref fetch serialisation, a lock-error retry and an opt-in shared fetch returning the SHA in the git package. It then switches the triage gate, deps close-out and reviewer to it. The plan has ten steps with concurrency tests. Size L, risk medium because it is shared concurrent code.

## Open issues
- The architect's narrowing means a burst can make more than one fetch when a plan is missing or a PR head differs.
- Only `serve.go` overlaps with the plans for #1393 and #1394, as a one-line edit, so no dependency link is suggested.
- The serve.log burst check is manual after merge.
