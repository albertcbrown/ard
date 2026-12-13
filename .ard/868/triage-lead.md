---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage is no longer blocked. Stage 2 (#866) is now on main: `internal/keymap` holds the registry and resolver, and the config loader builds `Resolved.Keyboard` from `.ard/config.yaml` and `.ard/config.local.yaml`. The work is a refactor inside internal/ui (the agents view in `stages.go`, `masterdetail.go` and `logtab.go`) with UI tests. #795 already settles the design, so the engineer plans it and the engineer worker implements it.

## Routing
- triage:engineer: plans how the effective key map reaches these handlers, which `case "<key>":` arms become action lookups, how input mode and y/N prompts stay fixed, and the remap tests and golden checks.
- worker engineer: changes the internal/ui handlers and adds the UI tests.

## Open issues
- internal/ui does not use `internal/keymap` or `Resolved.Keyboard` yet. Whichever stage-3 issue lands first (this one or #867, #869 or #870) has to pass the map into the UI model. The plan should either add that wiring here or say that it reuses #867's. Landing the sibling stage-3 issues one after another will keep merge conflicts in internal/ui small.
- No designer or documentation-planner triage role exists. The design in #795 already covers user-visible behaviour, and existing goldens must stay unchanged, so neither is needed for this stage.
