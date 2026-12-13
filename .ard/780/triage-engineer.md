---
role: engineer
status: done
attempt: 1
---
Adds command-center view 6, an issue table with search, filters and sort that opens the issue detail page. It renames view 2 to Agents, adds assignees and all labels to the issue cache, and updates help, goldens and the proposal. Size L, risk medium.

## Open issues
- The branch holding the earlier view-2 filter helpers is not in this checkout, so the plan writes them new; a maintainer can point the worker at the branch if reuse is wanted.
- Closed issues stay limited to the 7-day window and 200-issue cap already in the cache; view 6's help will say older closed issues are not shown. Say so if a configurable window is wanted instead.
- The filter-bar key is not fixed by the owner's decisions; the worker picks an unused letter and documents it.
