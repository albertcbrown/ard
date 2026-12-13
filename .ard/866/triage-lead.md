---
role: lead
status: blocked
attempt: 1
---
This is stage 2 of the key map split from #795. It adds a `keyboard:` block to `internal/config` and a per-user `~/.ard/config.yaml` that may hold only that block. Validation must use stage 1's key parser and resolver, and those are not on main yet: no key map, key parser or resolver code exists under `internal/`. The issue stays blocked until stage 1 merges.

## Routing
None while blocked. Once stage 1 merges, route to triage:engineer for the implementation steps and test plan, with worker engineer for the code and tests.

## Open issues
- Waits for stage 1 of the #795 split (the key-name parser and conflict resolver) to merge. Re-run triage after that.
- A per-user file outside the repository is new for ard. The owner decision recorded in the issue limits it to `keyboard:` only, so it does not conflict with the PRODUCT.md non-goals. The plan should still make sure tests never read the real home directory.
- The change adds `ard init` template text and config check behaviour, so user docs under docs/site probably need an update. No documentation-planner role exists, so triage:engineer should cover that in the plan.
