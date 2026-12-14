---
role: engineer
status: done
attempt: 1
---
Plans a new operator-facing command center page in the docs site, with a nav entry and short cross-links from related pages. Every claim is to be checked against the UI code, serve flags and goldens. Size S to M, risk low.

## Open issues
- The audit differs from the code on one point already found: the `--ui` help text calls the UI read-only, but operators act from it. That text is a separate open issue; the page should not repeat it.
- Header alert thresholds and views 4 and 5 were not detailed in the audit; the worker must take them from the code.
- Other open issues change key handling, log viewing and the configuration page, so the page should avoid key tables and link a keys page only if it has merged.
- The planned link in the configuration page may conflict with another open docs change to that page.
