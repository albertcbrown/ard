---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The command center should show when a scanner is held at its max_open or global cap, plus counts of filed issues, open issues and held-back findings. The change is specified in detail and the owner has already made the design decisions. It needs a new migration, changes in four packages, new goldens and doc updates. The only triage role in this repository is engineer, so it writes the plan and the engineer worker builds it.

## Routing
- triage:engineer: turn the proposal into ordered steps across scannerdb (migration 0004, run fields), scanner pipeline recording, the snapshot fields, servecmd scanner info and the UI layout and facts. It also plans the tests and goldens the acceptance criteria name, and the doc updates.
- worker engineer: code, migration, tests, goldens and doc changes, verified with make lint test.

## Open issues
- No product-manager, architect, designer or documentation-planner triage role exists here. The engineer plan has to cover the stored-data change (a new migration on the runs table), the user-visible layout of the scanner row and scanner page, and the docs updates in docs/proposal.md and docs/site.
- The change overlaps files named by other open plans: the lint cleanup for internal/scanner (#1219), which touches pipeline.go, and the one for internal/ui (#1220). Merge conflicts are possible but should be minor.
- No conflict with PRODUCT.md or VISION.md. No protected paths are touched.
