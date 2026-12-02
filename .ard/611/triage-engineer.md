---
role: engineer
status: done
attempt: 1
---
Rewrites one assertion in the ui escape-sequence test so it checks the raw 0x9b byte with a byte-level search and the C1 rune by its Unicode escape, which clears the staticcheck finding. Size S, risk low.

## Open issues
None.
