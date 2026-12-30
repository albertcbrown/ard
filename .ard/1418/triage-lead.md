---
role: lead
status: done
attempt: 1
next: [triage:product-manager, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
This is a command-center change on the issue page. It makes the Description panel a focus stop that can be scrolled, adds a full-page reader for it, and updates the key hints, help and docs to match. It is user-visible keyboard and screen behaviour within the UI and keymap packages, so product, design and documentation planning come before the engineer writes the steps.

## Routing
- triage:product-manager: a new user-visible behaviour on the issue page; the acceptance criteria and scope need confirming (which keys, and what is kept on return).
- triage:designer: new focus order, panel title position indicator, more-below marker, full-page view and key hints at 80x24 and 160x40.
- triage:documentation-planner: the keyboard reference and the issue-and-job-pages page change.
- triage:engineer: implementation steps across the detail view, keymap and help, plus key tests and goldens.
- worker engineer: UI code change with key tests and golden files.

## Open issues
- Open issue 1393 (operator docked pane, focus and zoom keys) plans changes to the same files: internal/keymap/keymap.go, internal/ui, docs/site/keys.md and docs/site/command-center/issue-and-job-pages.md. The engineer should check for key collisions (for example f, enter and the focus cycle) and say whether one issue should wait for the other.
- The full-page view must keep showing issue text as cleaned, neutralised plain text. This is untrusted input (PRODUCT.md, Goals, quality bar).
