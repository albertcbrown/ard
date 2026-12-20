---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This change corrects factual errors on seven user docs pages so they match the current code. It doesn't change any code or behaviour. Each item names its source of truth, so the engineer can plan it directly and no design or architecture input is needed.

## Routing
- triage:engineer: check each listed line against the cited code, write one edit per item, and include a `make docs-check` run.
- worker engineer: docs-only edits under docs/site/.

## Open issues
- Open issue 1256 (Kubernetes roles_repo support) also plans edits to docs/site/configuration.md and docs/site/kubernetes.md. Whichever change merges second may need a rebase.
- Open issues 1260, 1262 and 1263 cover operations.md, the roles pages and install.md. This issue leaves those pages out, so the work should stay on the pages it lists.
