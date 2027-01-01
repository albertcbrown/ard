---
role: engineer
status: done
attempt: 1
size: S
risk: low
---
Adds a new in-package test file in internal/operator. It calls NeedsHumanAdded by name and runs opError's Error and Unwrap, both directly and through a failed Append on a closed writer. There are no production changes. I checked the existing plan against current main and kept it. Size S, risk low.

## Open issues
None.
