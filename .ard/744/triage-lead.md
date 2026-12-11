---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds filters on f/F (ard, workable, open, all) and a live / search to the command center's view 2 stage board, and shows the active filter in the header. The work stays inside the TUI package (internal/ui) plus docs/proposal.md, and the owner has already settled the key bindings. So the engineer plans it and the engineer worker builds it. The ard and workable filters and search can ship now. The open and all filters stay partial until the full issue list lands.

## Routing
- triage:engineer: steps for a pure card-filter function, search-mode key handling, keeping the selection valid, the header and column-count display, goldens, and the docs/proposal.md update.
- worker engineer: TUI code change with table, key and golden tests.

## Open issues
- The open and all filters depend on issue #745 (the full open list and recent closed issues). Until that lands they can only cover what the cache holds, and the help text must say so. The plan should ship ard, workable and search now, and label open and all as limited.
- The shared ard-label helper from issue #739 is not on main yet. The plan should build it here or reuse it once #739 lands, so the two views never use different rules.
- The view is renamed to Issues in issue #740 and the footer is redone in issue #743. Whichever PR lands later will need to rebase over the other's header, help and footer text.
- Only one triage role (engineer) exists, so no product, design or documentation planner was routed even though the change affects visible behaviour.
