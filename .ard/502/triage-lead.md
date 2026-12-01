---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner reported three exported methods on the Live type in internal/effects that have no doc comments. The fix adds Go doc comments to one file and changes no behaviour, so only the engineer plans it.

## Routing
- triage:engineer: confirm what each of the three methods does and plan doc comments that start with the method name.
- worker engineer: add the doc comments in internal/effects/live.go and run the configured lint and tests.

## Open issues
None.
