---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: it replaces the field-by-field sidecar and roles_repo copies in the config renderer with a direct type conversion, and adds a comment tying the two types together. Size S, risk low.

## Open issues
- The conversion couples the field sets of the two sidecar types; the compiler catches any divergence, so the plan accepts this.
