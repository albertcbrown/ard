---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a transcript rendering of agent stream-json logs to the command center's job page and Log tab, keeps the text of plain-text controller output, and adds transcript as the first mode of the view toggle. The log-controls work it builds on, the shared viewport (#907) and wrap with horizontal scroll (#908), has landed on main, so the engineer can plan it now.

## Routing
- triage:engineer: implementation steps across the shared agent displayer (internal/agent/claude/display.go, the kimi adapter, DisplayLine fields) and the UI log viewport (internal/ui/logview.go, logtab.go, the job page), plus the recorded stream-json fixture, goldens at 80 and 120 columns, and the docs/proposal.md update.
- worker engineer: Go code change with golden and unit tests and a docs edit.

## Open issues
- This repository has only the engineer triage role. The change is user-visible and touches the UI, the shared adapter interface and documented behaviour, which product-manager, architect, designer and documentation-planner roles would normally cover. The engineer's plan has to cover those concerns.
- The issue leaves one choice to the plan: whether the controller writes an explicit step marker into the log for the tests section, or the viewer infers the section from the first non-JSON line after the final result. Having the controller write a marker would also change controller code.
- Files overlap with open issue #944 (internal/ui/jobpage.go, docs/proposal.md) and with #971 and #952 (docs/proposal.md). Expect rebase conflicts if those land first.
- Redaction must stay as it is today: the transcript must not show unredacted text from a running job's log.
