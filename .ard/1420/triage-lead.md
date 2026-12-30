---
role: lead
status: done
attempt: 1
next: [triage:architect, triage:product-manager, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
This changes how close-out handles a triage role that ends blocked. When the issue already has open Blocked-by links, close-out parks it as waiting and ard re-runs that role on its own once the blockers close, instead of escalating to a human. The change touches close-out, the approvals watch and release path in servecmd, possibly the triage claim, and the documented meaning of the waiting label, so it gets a full planning pass before the engineer implements it.

## Routing
- triage:architect: the change spans internal/closeout, the unblock and release hook in internal/servecmd and possibly the triage claim. It also widens a label's meaning and adds an event type. The architect must choose between adding a missing link and falling back to needs-human, and decide on the optional skip-claim for split stages.
- triage:product-manager: behaviour users can see changes (which issues reach a human and which wait). The acceptance criteria and the scope of the optional part need settling.
- triage:designer: the close-out comment wording for a waiting triage result, and how the command center and digest show a triage-waiting issue compared with a worker-waiting one.
- triage:documentation-planner: docs/proposal.md (status table, Dependencies, label table) and the site's labels and operations pages describe the current behaviour.
- triage:engineer: implementation steps, the GitHub fake test, a dry-run ledger test and the re-request on unblock.
- worker engineer: a Go change to the controller, with tests.

## Open issues
- The plan touches the same areas as open plans for the needs-human report stages (internal/closeout/comment.go in the first stage), and the test-first stages also edit close-out and docs/proposal.md. The engineer should check whether this issue should wait for or come before those.
- The optional skip-claim for split stages is not required by the acceptance criteria. Planners should say clearly whether this issue includes it.
- docs/proposal.md currently defines the waiting label as a worker-start gate only (label table and Dependencies). This issue extends it on purpose, so it is not a conflict with the owner-maintained context files.
