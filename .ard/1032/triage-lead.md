---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The docs scanner found two missing doc comments in internal/keymap/keymap.go: a package comment and a comment for the exported Screen const block. This is a narrow change that only adds comments, so the engineer plans it and the engineer worker makes it.

## Routing
- triage:engineer: write the package comment and const-block comment steps, and confirm the build and vet still pass.
- worker engineer: add the two Go doc comments to one file. No behaviour changes.

## Open issues
None.
