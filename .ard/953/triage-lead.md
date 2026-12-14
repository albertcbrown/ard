---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A docs-only update to steps 2, 6 and 7 of the getting-started page, covering what init writes, the command center opening on serve, and how a new issue shows up in the Intake column or as waiting. Each claim must be checked against the code and the proposal before it is written, so the engineer plans that verification and the engineer worker makes the edit.

## Routing
- triage:engineer: find the code paths for init's outputs and dry-run flag, the command center opening, the Intake column and the waiting label, and list which claims hold and which do not.
- worker engineer: edit the getting-started page and add links to the existing command-center and labels pages.

## Open issues
- The labels page already exists under docs/site, so the conditional link in step 7 can be added now.
- Open issues 954 and 956 also update docs/site pages. They touch different files, but their wording about waiting issues and the command center should stay consistent with this one.
