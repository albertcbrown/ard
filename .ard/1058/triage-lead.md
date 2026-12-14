---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported unchecked error returns (deferred Close calls, a test cleanup and one temp-file removal) in the internal/scanner package. The fix is narrow, local to one package and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: decide per site how to handle each ignored error (check it, wrap it, or discard it explicitly) and confirm the lint and test runs.
- worker engineer: small code change in internal/scanner and its tests.

## Open issues
- Sibling errcheck issues for other packages are open separately; this plan should stay within internal/scanner so the fixes do not overlap.
