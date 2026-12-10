---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This slice of the command-center work from issue 664 adds the full-screen issue drill-in to the `ard serve` terminal UI. `enter` opens it and `esc` goes back. It shows why ard stopped, ard's last comment (cleaned), the owner's next steps with the next tick and an ETA, labels, the timeline, jobs and cost, and plan and PR links. The frame, countdown, issue-state and cost/ETA data it uses are already merged (#686, #687, #688, #689), and the work stays mostly in `internal/ui`. The engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: implementation steps for the drill-in view, entering it and returning with the view and selection restored, cleaning the quoted comment, and goldens at 80x24 and 160x45 for the six fixtures.
- worker engineer: UI code change with golden and key tests.

## Open issues
- Views 1 to 4 (670 to 673) are still in progress. The plan should hook `enter` into whatever views exist on main when the worker starts, and leave a single hook the remaining views can call.
- The re-run (`R`) and clear needs-human (`U`) keys are out of scope, as the issue says. The plan should not bind them. It should also leave them out of the key hints, or mark them as unavailable there.
- The last ard comment is untrusted text. The plan should strip control and escape sequences from it before rendering.
