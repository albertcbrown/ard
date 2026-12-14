---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds two remappable dashboard keys that, with Budget & limits focused, raise or lower today's repo-wide spend cap by $10 through an in-memory override. The override follows the existing slot override pattern. The change touches the key map, the dashboard UI, the serve loop and the budget gate, and the proposal doc, so the engineer plans it end to end; engineer is the only triage role this repository has.

## Routing
- triage:engineer: plan the override (modelled on internal/servecmd/slots.go), the claim gate in internal/budget, the keymap entries, the dashboard and config screen display, the structured event, dry-run behaviour, goldens and tests, and the docs/proposal.md update.
- worker engineer: Go code change with unit and golden tests plus the proposal doc edit.

## Open issues
- The issue leaves two choices for review: the ceiling (2× the configured cap or a fixed value), and whether the override also clears at local midnight. The plan should pick one of each and state it so a maintainer can confirm.
- Principle 5 in .ard/VISION.md (Principles) and invariant 3 say humans own the config. The override never writes .ard/config.yaml and is set by a human operator, so I read this as consistent, but it does let the runtime cap differ from the committed one. A maintainer may want to confirm that.
- Overlap: open issue 958 also plans edits to docs/proposal.md and the budget package (tokens.go), so the two may conflict when they merge.
