---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only change. It adds the lts starter scanner to the existing scanners page in docs/site/roles/, and the scanner's behaviour has to be checked against internal/roles/scanners/lts/ and docs/proposal.md. Only the engineer triage role exists besides lead, so it plans the change and the engineer worker writes it.

## Routing
- triage:engineer: read the lts scanner sources (scan script, jq filters, products.json) and the proposal paragraph, then list the verified facts the page should state: finding shape, severity, fail-closed behaviour, registries contacted, and that it runs no project code.
- worker engineer: edit docs/site/roles/scanners.md in the house style of docs/site/. It edits mkdocs.yml only if a new page turns out to be needed.

## Open issues
- The issue's checklist comes from an audit that nobody checked against the code. Where the audit and the code disagree, the code should win and the PR should say so.
- Other open docs issues also touch docs/site/roles/ pages (#949), so changes may overlap and need rebasing.
