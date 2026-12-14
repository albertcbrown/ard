---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only change: it adds operator-facing troubleshooting entries to the existing troubleshooting page on the docs site. Each entry has to be checked against the code and the proposal before it is written, so the engineer plans that check and the worker writes the page.

## Routing
- triage:engineer: find where each listed state or error comes from in the code (or the proposal), note any item where the audit is wrong, and write the steps for editing the page.
- worker engineer: edit docs/site/troubleshooting.md (and mkdocs.yml or cross-links only if needed) and run the docs checks.

## Open issues
- The other docs issues (#953, #956) also edit docs/site/ pages, but on different files. Overlap is unlikely, but they may want cross-links to the new entries.
- Keyboard config errors are near the log-control work in #909, which edits docs/site/keys.md. Document only behaviour that has already merged.
