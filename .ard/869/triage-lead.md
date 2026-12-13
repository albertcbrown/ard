---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This stage is no longer blocked. Stage 1 (#865) and stage 2 (#866, merged as #920) are both on main: the action registry is in internal/ui/keymap.go, and the keyboard config block and local config file are in internal/config/keyboard.go. The work is a refactor of the issue list and issue detail key handlers inside internal/ui, with UI tests, and #795 already settles its design. It goes to the engineer.

## Routing
- triage:engineer: implementation steps for moving the issue list (internal/ui/issuelist.go) and issue detail (internal/ui/detail.go) handlers onto actions, keeping input mode and the y/N prompt keys fixed, plus the remap UI tests.
- worker engineer: refactor inside internal/ui with unit tests; the existing goldens must pass unchanged.

## Open issues
- Sibling stage-3 issues #867 and #868 already have plans that touch the same package, including internal/ui/keys.go and internal/ui/issuelist_test.go, and #870 will too. Landing them one after another keeps merge conflicts small.
- No product-manager, designer or documentation-planner triage roles exist. User-visible behaviour does not change while no keyboard block is set, so none is needed here.
