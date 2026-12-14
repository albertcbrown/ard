---
role: engineer
status: done
attempt: 1
---
Plans a new docs page for the command center's issue detail and job pages, placed in a command-center/ subdirectory beside the existing overview, with a nav section and links from the overview. Size M, risk low.

## Open issues
- The Related panel and back navigation are on main, so the page documents them.
- The audit is wrong about two job-page messages. `withheld: not redacted` and `log expired (7-day retention)` appear only on the scanner page's run log (internal/ui/scannerpage.go), not the job page. The plan has the worker correct this and say so in the PR.
- Other open docs PRs also edit mkdocs.yml, so a nav merge conflict is possible.
