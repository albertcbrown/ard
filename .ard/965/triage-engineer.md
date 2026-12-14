---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main: the symbols it names still exist. It adds a transcript view of agent logs (new display kinds and full-text fields in both adapters, a transcript renderer, a three-way view toggle) and a docs update. Size L, risk medium because the shared displayer interface and the toggle key change.

## Open issues
- The controller output section is inferred from the first non-JSON line after the final result, so no controller change; a step marker with the test command in the header would need one.
- Controller events stay in the Log tab's transcript as dim rows, which the issue does not specify.
- docs/proposal.md and internal/ui/jobpage.go overlap open issues #944, #952 and #971, so rebase conflicts are likely.
