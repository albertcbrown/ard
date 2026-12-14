---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a new operator-facing docs page on labels and issue states under docs/site/, with a nav entry in mkdocs.yml and links from related pages. It is a docs-only change with no code, so the engineer plans it and verifies each claim against the label definitions and the proposal.

## Routing
- triage:engineer: list the labels, status words and transitions to verify in internal/labels and docs/proposal.md, and name the pages that should link to the new one.
- worker engineer: write docs/site/labels.md, add the mkdocs.yml nav entry and cross-links.

## Open issues
- Only the engineer triage role exists in this repository, so no product or documentation planner reviews the page's scope.
- The page must describe only merged behaviour; open issue 971 (mirror) also edits docs and UI status code and could change the status words shown, so the engineer should check its state before writing that section.
