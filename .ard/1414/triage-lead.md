---
role: lead
status: blocked
attempt: 1
---
This is the last stage of the needs-human reports split from #1375. It adds release, retry, hold, approve and open actions to the "Waiting on you" screen, so it cannot start until that screen exists. Stage 4 (#1413) builds the screen and is still open with no plan.

## Routing
None. Once #1413 lands, route this to triage:engineer, triage:designer (y/N prompts and new screen keys), triage:documentation-planner (command-center.md, keys.md and the proposal) and triage:architect (actions through the controller's effect layer with dry-run ledger records), with worker engineer.

## Open issues
- Waits on #1413, the "Waiting on you" screen. That stage depends on the stored reports and shared ordering from #1411 and #1412, which build on #1410.
- Other open issues also edit docs/site/command-center.md and docs/site/keys.md: #1378, #1388, #1393, #1394, #1395 and #1406. Expect rebase conflicts.
- The actions must go through the controller's effect layer and honour dry-run, as .ard/PRODUCT.md and .ard/VISION.md (principles 1 and 6) require. The issue already asks for this, so there is no conflict.
