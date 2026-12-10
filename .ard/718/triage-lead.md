---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds box-to-box focus, enter drill-down and two new read-only pages (issue detail and job detail with its output files) to the command-center dashboard. The work spans internal/ui, the data feed in internal/servecmd and the snapshot, plus docs/proposal.md. The engineer is the only triage role in this repository, so it plans the whole change and the engineer worker implements it.

## Routing
- triage:engineer: plan the focus model, the navigation stack (esc restores focus and selection), the issue and job detail data sources (snapshot or open-issues cache, the state DB and the job's local files) without internal/ui importing internal/github, Clean on all untrusted text, redacted log display, and the key, golden-frame, untrusted-text and redaction tests.
- worker engineer: UI, servecmd data plumbing, tests and the docs/proposal.md key list.

## Open issues
- This is a user-visible UI change that crosses several packages and would usually also get product, architecture, design and documentation planning. Those triage roles do not exist here, so the engineer plan has to cover them.
- The change is large: two new pages, a focus model, file viewers and many golden frames. A maintainer may want to split it, for example focus and navigation first, then the detail pages.
- Log display must use redacted content only (CLAUDE.md invariant 7). The plan should say whether it reads the committed redacted copy or runs the redactor before display, and how it handles logs that have no redacted copy yet.
