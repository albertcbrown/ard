---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner reported three exported methods on the GitHub test fake that lack doc comments. The fix is adding Go doc comments in one file with no behaviour change, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the three declarations in internal/github/fake/fake.go and plan comments that start with each method name.
- worker engineer: add the doc comments and run the configured lint and test targets.

## Open issues
None.
