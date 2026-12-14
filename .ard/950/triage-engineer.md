---
role: engineer
status: done
attempt: 1
---
Adds the lts scanner to the starter list and a new lts section in docs/site/roles/scanners.md, with the facts checked against the scanner's script, jq filters and the proposal paragraph. Size S to M, risk low since only docs change and no mkdocs.yml entry is needed.

## Open issues
- The issue gives no severity detail. In the code, Go outdated findings are always low, other languages are medium only on a new major, and end-of-life findings are high, medium or low by days left. The PR should say that the code was followed.
- Issue #949 also edits pages under docs/site/roles/, so a rebase may be needed.
