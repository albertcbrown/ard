---
role: engineer
status: done
attempt: 1
---
Refreshes the plan for a marker-bounded summary in the status issue body, now with a running and stale indicator, start time, last checkpoint, slots used of total, and issues and PRs closed in the last 24 hours, and no host name. It is written by a non-claiming loop through the effect layer, only on change and at most every 5 minutes. Size M to L, risk medium-low.

## Open issues
- A static body cannot mark itself stale, so staleness is shown as a refreshed time plus a written rule (older than 15 minutes means ard is stopped or stuck); a maintainer should confirm that is enough.
- Closed counts come from one search of recently updated closed items, capped at 300 and shown as `N+` if capped; the GitHub fake has no `closed:` qualifier, so filtering is done in code.
- Several open issues (1171, 1226, 1236, 1251, 1252) touch the same files, so rebase conflicts are likely.
- Scanner rows carry name and streak only, so the failure detail work in issue 1254 can extend them.
