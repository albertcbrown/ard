---
role: engineer
status: done
attempt: 1
---
Re-checked the existing plan against current main: it adds lts to the starter list in docs/site/roles/scanners.md and a short lts section, with facts taken from the scanner's script and filters. The plan is unchanged. Size S to M, risk low because only docs change.

## Open issues
- The issue gives no severity detail. In the code, Go outdated findings are always low, other languages are medium only on a new major, and end-of-life findings are high, medium or low by days left. The PR should say the code was followed.
- PHP without a lock file is compared against Packagist directly, and Python without a lock or pin uses the range's lower bound; the page should say so.
- The docs-overlap issues that blocked this one have closed, but other docs issues touching docs/site/roles/ or mkdocs.yml may still need a rebase.
