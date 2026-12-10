---
role: lead
status: blocked
attempt: 1
---
The request is clear: an `n` key in the command center that wakes a selected loop now, or forces a selected scanner to run once after a confirmation prompt. It is blocked because selecting rows inside the dashboard's "Next tick" box needs box focus from issue #718, and nothing in internal/ui on main has that focus model yet.

## Routing
None.

## Open issues
- Waits for #718 (moving focus between boxes on the dashboard) to merge. After that, re-run triage. The expected routing is triage:engineer and worker engineer. The change spans internal/scanner (a one-shot run-now set and a `scanner.forced` event), internal/servecmd (wiring `runNow`) and internal/ui (expanded scanner rows, the key and prompt, golden frames), and it updates docs/proposal.md.
- A forced scanner run can spend money. The architecture scanner, for example, is capped at `max_budget_usd: 2` in .ard/config.yaml. The proposed confirmation prompt and the existing pause, limits and `max_open` gates cover that risk.
