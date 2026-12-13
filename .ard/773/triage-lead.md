---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds page-specific help and a matching footer for the Calm view (view 5). It reuses the existing `helpFor`/`helpSection` machinery in `internal/ui/help.go` and needs a key inventory of `calm.go` and `keys.go`, a table test, regenerated goldens and a docs update. The change stays inside the UI package and its docs, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: work out which keys the Calm view handles today, then plan the help sections, the footer within 80 cells, the table test against the key handler, the golden updates and the `docs/proposal.md` edit.
- worker engineer: UI code, tests, goldens and doc change in `internal/ui` and `docs/proposal.md`.

## Open issues
- Sibling issues for views 1, 3 and 4 and the detail and config pages (#770, #771, #772, #774–#777) edit the same files (`internal/ui/help.go`, `help_test.go`, `view.go`, goldens and `docs/proposal.md`). Expect merge conflicts if these land in parallel. Landing them one after another avoids that.
- No product-manager, architect, designer or documentation-planner triage roles exist in this repository. The engineer's plan therefore also covers the help wording and the docs edit.
