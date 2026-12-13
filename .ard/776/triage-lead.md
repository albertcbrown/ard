---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds page-specific help and an updated footer for the scanner detail page in the command center. It builds on the `helpFor` helper from #743, which is already in `internal/ui/help.go`, so the work can start now. Only the engineer triage role exists here, so it plans the key inventory, the table test and the golden updates.

## Routing
- triage:engineer: list the keys `scannerKey` in `internal/ui/scannerpage.go` and `internal/ui/keys.go` handle, plan the help sections, the footer, the test that checks the help list matches the handler both ways, the golden regeneration and the `docs/proposal.md` update.
- worker engineer: UI help and footer change in `internal/ui`, with tests, goldens and docs.

## Open issues
- Sibling issues #770–#775 and #777 also edit `internal/ui/help.go`, `help_test.go`, `view.go` and `docs/proposal.md`. Expect merge conflicts if more than one of them is in flight at a time.
- No product-manager, architect, designer or documentation-planner roles exist, so the engineer's plan has to cover the user-facing wording and the docs update too.
