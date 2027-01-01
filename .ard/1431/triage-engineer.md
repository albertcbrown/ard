---
role: engineer
status: done
attempt: 1
size: S
risk: low
---
Adds a new in-package test file in internal/operator with tests that call NeedsHumanAdded by name and run opError's Error and Unwrap, through a failed Append on a closed writer and through direct wrapping checks. There are no production changes. Size S, risk low.

## Open issues
None.
