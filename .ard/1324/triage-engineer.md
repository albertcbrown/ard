---
role: engineer
status: done
attempt: 1
---
Replaces the field-by-field struct literal in the config renderer with a direct type conversion, which clears the lint finding. The two struct types have identical fields, so it compiles and behaviour is unchanged. Size S, risk low.

## Open issues
None.
