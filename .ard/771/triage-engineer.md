---
role: engineer
status: done
attempt: 1
---
Refreshed the plan against main, where the per-view help already covers the dashboard and issues views. It adds page-specific help and a shorter footer for the master-detail view in internal/ui, with a key-handler table test, regenerated goldens and the docs/proposal.md update. Size M, risk low.

## Open issues
- The view has no filter or run keys today, so those groups are left out until the filter work lands.
- Sibling help issues (772 to 777) touch the same help, footer and docs paragraph; expect conflicts and rebase before the PR.
- Left/right and esc do nothing on this page, unlike view 2; the help says so.
