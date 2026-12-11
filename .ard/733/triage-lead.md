---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a scanner detail page and a run log view to the command center, reached from scanner rows in the dashboard's Next tick box. The work spans the UI, servecmd, the per-scanner database (a new migration and list query), the scanner pipeline, and controller-side log handling (a redacted marker and a rolling tail file). The owner's two decision comments settle the open log-display questions, and the job page and navigation stack it builds on are already in the tree, so it can go to the engineer.

## Routing
- triage:engineer: implementation steps across internal/ui, internal/servecmd, internal/state/scannerdb (migration adding runs.job_id and a Runs query), internal/scanner (job_id recording, redacted marker, controller-written tail file), docs/proposal.md, and the golden, redaction and table tests.
- worker engineer: code, tests and docs change. No protected paths are involved.

## Open issues
- Only engineer triage and worker roles exist. No architect, designer, product-manager or documentation-planner role is configured, so the engineer's plan must also cover the cross-package design (the new ui.ScannerSource interface and the scannerdb schema change), the key bindings and footer text, and the docs/proposal.md updates.
- Log display follows the owner's later comment, which amends the earlier one: running runs show a controller-written, unredacted, host-local tail file; finished runs show only logs the controller has positively marked redacted. This is an owner-approved exception to the job page's committed-redacted-only rule. The fail-closed principle in VISION.md (Principles 4) and the committed-log quality bar in PRODUCT.md (Goals) cover committed output, so I read this as an interpretive conflict and not a blocking one. docs/proposal.md must record the exception, and eng-review should check that the unredacted tail is never committed, posted or sent anywhere and is deleted when the run ends.
- The issue is large. If the plan becomes too big for one worker run, the engineer may split the controller-side tail into a second step, but the owner asked for it to ship in this issue.
