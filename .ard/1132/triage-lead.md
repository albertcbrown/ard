---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The lint scanner reported two staticcheck QF1002 findings in internal/ui, one in keys.go and one in view.go. Each fix turns an untagged switch into a tagged switch inside one function and does not change behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: list the two switch rewrites and how to confirm them with make lint test.
- worker engineer: small refactor in two files, checked by the linter.

## Open issues
None.
