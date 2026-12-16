---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The owner narrowed this issue to two parts: the 1m default for the triage interval and the `loop.overrun` watchdog. Both are already implemented in the open PR 1129. The mirror-only tick refactor has moved to three follow-up issues. The engineer should refresh the plan to cover only that scope, and the engineer worker should finish the existing PR against it.

## Routing
- triage:engineer: cut the plan down to the narrowed scope (the 1m default, the overrun watchdog with its command-center indicator, docs and tests). It should check what PR 1129 already covers and drop the mirror-only steps that now belong to the follow-ups.
- worker engineer: finish PR 1129 for the narrowed scope (Go changes in config, controller, snapshot and UI, plus doc updates) and stop it claiming to resolve the mirror-only work.

## Open issues
- The issue body changed after it was admitted, which paused the worker. This run routes the narrowed text. A maintainer should confirm the narrowed scope before approving the refreshed plan.
- The defaults comment in .ard/config.yaml still says 15m. Agents may not edit that file, so a maintainer must change it by hand.
- No product-manager, architect, designer or documentation-planner roles exist. The engineer plans the small user-visible change to the command-center loop row and the doc updates.
- Open issues touching internal/ui or internal/config (for example the unused-code lint issue for internal/ui) may conflict slightly with this PR.
