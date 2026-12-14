---
role: engineer
status: done
attempt: 1
---
Removes one dead assignment to the title variable in the issue detail header code in internal/ui/detail.go; the variable is never read afterwards, so output is unchanged. Size S, risk low.

## Open issues
None.
