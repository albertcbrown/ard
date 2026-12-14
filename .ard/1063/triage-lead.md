---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns from Close and Chmod calls across the internal/state package, in production files and their tests. Each fix is local, changes no behaviour or public interface, and stays inside one package, so only the engineer needs to plan it.

## Routing
- triage:engineer: choose a consistent way to handle or explicitly discard each unchecked error, and confirm that the lint and test runs pass.
- worker engineer: mechanical errcheck fixes in internal/state and its tests.

## Open issues
- Sibling lint issues 1064 and 1065 cover the subpackages internal/state/scannerdb and internal/state/sqlitex. They touch different files, but using the same Close-error idiom in all three would keep the code consistent.
