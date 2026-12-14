---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds the shared full-screen toggle to the three log views. It also gives the view 3 layout maths one source of truth, so the log works below 100 columns. Parts 1 and 2 of the split have landed: the shared viewport, the indicator, logPrefs and wrap are on main. The design was already reviewed under the parent issue, so this needs only the engineer's plan.

## Routing
- triage:engineer: implementation steps for the full-screen state in logPrefs, the single layout source shared by logWidthRows and renderMasterDetail, the esc order, key map registration, help, footer, proposal and goldens at 80, 120 and 160 columns.
- worker engineer: UI code change in internal/ui and internal/keymap with golden and key tests.

## Open issues
- Only the engineer triage role exists. The product, design and docs review that this user-visible key change would otherwise get happened on the parent design issue.
- Several open issues also edit internal/ui and docs/proposal.md, including the mirror work and the labels docs page. Merge conflicts are possible but nothing blocks this one.
