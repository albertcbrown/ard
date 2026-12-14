---
role: engineer
status: done
attempt: 1
---
Adds a transcript view of agent stream-json logs, extends the shared display line and both adapters to keep full text and plain-text output, and makes transcript the first mode of the view toggle. The plan has seven steps, tests and goldens at 80 and 120 columns. Size L, risk medium because the shared displayer interface and the toggle key change.

## Open issues
- The plan has the viewer infer the controller output section from the first non-JSON line after the final result, so no controller code changes. A step marker with the test command in the header would need a controller change.
- Step 4 keeps controller events in the Log tab's transcript as dim rows, which the issue does not specify. A maintainer may prefer to drop them.
- docs/proposal.md overlaps open issues #944, #952 and #971, and internal/ui/jobpage.go overlaps #944, so rebase conflicts are likely.
