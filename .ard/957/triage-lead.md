---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only change. It moves the owner-specific Gate 2 runbook out of the published site and into docs/runbooks/, drops it from the mkdocs.yml nav, and fixes the links that point to it. The scope is small and clear, so only the engineer needs to plan it.

## Routing
- triage:engineer: plan the move, including where the file goes, the nav removal and the link fixes, plus a check that it holds no secrets. Three places link to the file today: mkdocs.yml (nav), docs/site/operations.md and docs/proposal.md (Rollout section).
- worker engineer: move the markdown file and edit the links. No code changes.

## Open issues
- The mkdocs build's strict or link checks (internal/docscheck, if it covers docs/site) need to pass once the page is out of the site. The new link from docs/site/operations.md points outside docs/site, so the engineer should decide whether to point it at a repository URL or remove it.
- Open issues 956, 954 and 953 also edit mkdocs.yml, and 956 also edits docs/site/operations.md. The overlap is small but may cause merge conflicts. It does not block this issue.
