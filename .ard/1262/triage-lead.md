---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
A documentation-only change: describe each starter scanner and reviewer on the roles pages, complete their override lists against the config loader, document the license reviewer's allowlist file, and add a scanner page section to the command center docs. No code, role or default changes, so the engineer can plan it directly against the sources the pages describe.

## Routing
- triage:engineer: list each page to edit, the source files to check each fact against (starter roles, config loader, keymap), and the docs check to run.
- worker engineer: edit the docs pages and run the docs check.

## Open issues
- Overlaps with open issues 1261 (command-center page fixes) and 1266 (starter upgrade docs), which edit nearby docs pages; the plans should avoid conflicting edits to the same command-center sections.
- Only triage:engineer exists as a triage role, so no separate documentation-planner section will be written.
