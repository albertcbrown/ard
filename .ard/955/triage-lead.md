---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only change: the existing operator security page gains coverage of the local config file, the advisory network setting, fetched-input records and their checksum check, the agent image variable, and the host-executor warning. The engineer triage role must check each claim against the code before the engineer worker writes the page.

## Routing
- triage:engineer: find where each claimed behaviour lives in the code or the proposal, flag any claim the code does not support, and list the sections to add.
- worker engineer: edit the existing security page under docs/site; no code changes.

## Open issues
- The listed claims come from an audit that was never checked against the code. Some may be wrong, and the PR should say which ones were.
- Other open docs issues (948, 949, 950, 951, 958) edit nearby pages. No overlap with the security page is expected, but mkdocs.yml should only change if a new page is added.
