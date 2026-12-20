---
role: lead
status: blocked
attempt: 1
---
This docs-only change explains starter drift states, the starter row in the setup and config checks, and the command center notice and update key. That behaviour comes from issues 1264 and 1265, which are both still open with no plan, and the pages have to match the code as shipped. It cannot start until both have merged.

## Routing
None while blocked. Once it is unblocked: triage:engineer for the page-by-page steps checked against the merged code, then worker engineer for the docs edits and a passing make docs-check.

## Open issues
- Waits for issue 1264 (drift detection and reporting) and issue 1265 (command center notice and update key) to merge.
- Open issues 1260 and 1261 also edit docs/site/operations.md, docs/site/command-center.md and docs/site/troubleshooting.md. Expect merge conflicts if they land around the same time.
