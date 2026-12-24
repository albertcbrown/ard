---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A lint scanner finding asks for a one-line simplification in the config renderer: replace a field-by-field struct literal with a direct type conversion. It changes no behaviour or interface, so only the engineer needs to plan it.

## Routing
- triage:engineer: confirm the two struct types have identical fields so the conversion compiles, and list the lint and test run.
- worker engineer: one-line code change in internal/config/render.go.

## Open issues
- Two other open issues name the internal/config package in their plans. Neither names render.go, so a conflict is unlikely.
