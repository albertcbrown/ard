---
role: engineer
status: done
attempt: 1
---
Makes the unchecked error returns in the init command package explicit. Console writes and best-effort cleanup (closes, removes) are discarded with `_ =`, following the existing convention in the config command. Size S, risk low, with no behaviour change.

## Open issues
- Sibling lint issues 976 and 978 cover the same check in other packages and could use the same handling.
