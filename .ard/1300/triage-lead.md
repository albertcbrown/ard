---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The triage engineer gains structured size, risk and areas fields, and the fan-in gate escalates to needs-human based on new config thresholds. The earlier blockers are gone. The scope now leaves out everything under .ard/ and changes only the starter prompt, controller code, config schema and docs. The overlapping issue 1299 is closed. Only the engineer triage role exists here, so it plans the whole change and the engineer worker builds it.

## Routing
- triage:engineer: implementation steps and a test plan. The change covers config parsing and validation, role-file frontmatter parsing, the fan-in gate, events, digest and status counts, the ard init template and drift check, the starter prompt, and docs.
- worker engineer: Go code change with table-driven tests, plus the docs updates in the same PR.

## Open issues
- This is a large, cross-package change: config, close-out parsing, triage gate, events, digest, starter drift and docs. Normally it would get an architect and a documentation planner, but neither role exists in this repository. The engineer plan should settle the config schema and the frontmatter vocabulary up front.
- The change adds controller logic that applies labels from agent-reported values. This fits PRODUCT.md (Non-goals, agents acting on GitHub) and VISION.md principle 1, because code, not the agent, sets the label. Code that parses agent-reported values must still validate them strictly, as the issue asks.
- The worker must not edit anything under .ard/, including this repository's triage engineer prompt and config.yaml. The owner updates those with ard init after merge.
- Possible file overlap: open issue 1293 names internal/config and internal/starterdrift tests. Its changes are tests only, so the risk of conflict is low.
