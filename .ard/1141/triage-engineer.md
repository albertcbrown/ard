---
role: engineer
status: done
attempt: 1
---
Replaces the field-by-field sidecar copies in the config renderer with a direct type conversion, which clears the staticcheck finding, and adds a comment tying the two types together. Size S, risk low.

## Open issues
- The conversion couples the field sets of the two sidecar types. The compiler catches any divergence, so the plan accepts this. The roles_repo line is changed to match.
