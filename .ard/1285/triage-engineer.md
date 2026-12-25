---
role: engineer
status: done
attempt: 1
---
Explicitly discards the Close error on the read-only file in the controller-log tail helper, which clears the one errcheck finding. The plan was rechecked against current main and has one step and no new tests. Size S, risk low.

## Open issues
- Other open issues (1335, 1295 and 1251) also name internal/ui, but none of them touch this function, so a conflict is unlikely.
