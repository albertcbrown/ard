---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds one display time zone, set by an environment override, then a new config key, then the system zone, then UTC, and uses it for every user-facing time: UI times, GitHub comments, the digest, reaper notes and serve.log. The daily "today" boundary and the repo cap also move to the display zone's midnight. The change is clear and the owner has settled the open questions in the comments, so it goes to the engineer planner and then the engineer worker.

## Routing
- triage:engineer: plan the shared time-zone package and the resolution order. Also plan the config key, its default and validation in internal/config, and the call-site sweep across internal/ui, closeout, the digest, reaper and the log handler. The budget day-boundary change with DST-safe tests, UI goldens pinned to a fixed zone, and the docs/proposal.md and docs/site/configuration.md updates are part of the plan too.
- worker engineer: code, tests and docs change. The only worker role that exists.

## Open issues
- The ideal routing would also include product-manager (user-visible behaviour), architect (several packages, a change to how budget days are computed), designer (UI and comment formats) and documentation-planner (new config key). None of these triage roles exist in this repository, so the engineer planner must cover those concerns.
- The worker must not edit .ard/config.yaml (protected and human-owned). The issue asks only for the key, its default and validation in code and in the init template. The owner sets the value in a separate human PR.
- Moving the daily cap to a local-midnight rollover changes budget semantics and overlaps with #750 and #751 (spend windows and the "today" boundary). The engineer planner should check for conflicts or ordering with those issues.
- Stored, frontmatter, marker and DB timestamps must stay UTC. Only rendering changes. Digest marker keys in particular must keep their current format so deduplication does not break.
