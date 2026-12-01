---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found three exported methods on the HTTP client in internal/github with no Go doc comments: UpdateIssue, UpdateLabel and UpdatePR, all in internal/github/http.go. The fix adds those comments and changes no behaviour, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm what each method does and write the doc-comment steps, with the make lint test run as the check.
- worker engineer: add the three doc comments in internal/github/http.go.

## Open issues
None.
