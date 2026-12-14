---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Part C of the issue-detail split. On the TUI job page, the log of a running job is tailed live through the existing agent log source. A new prompt file is added, and the log view starts with that prompt as a header. The design is already settled and reviewed in the parent issue, and the engineer is the only triage role in this repository, so it goes straight to the engineer for plan steps.

## Routing
- triage:engineer: implementation steps across internal/ui (job page, log tab reuse) and internal/servecmd (agentlog, jobinfo prompt entry, config-snapshot blob read), the fake log source tests, goldens, and the docs/proposal.md amendment.
- worker engineer: code, tests, goldens and the proposal update.

## Open issues
- The parent design asks for product, design and documentation input (a new job-page file, a collapsible header, new keys in the view, and a proposal amendment). Only the engineer triage role exists, so the plan relies on the design that was already reviewed in the parent issue.
- The plan must keep the existing invariant: tail text never reaches toasts, events, the clipboard or committed files, and the prompt is read from the bare clone's committed blob, never from the host.
- Parts A, B, D and E of the split touch the same detail and job pages, so expect rebase overlap. Part C does not depend on them.
