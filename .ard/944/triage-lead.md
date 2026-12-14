---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a docs-only change: a new operator page on the command center's issue detail and job pages, plus a nav entry in mkdocs.yml and links from related pages. The engineer plans it against internal/ui/detail.go, internal/ui/jobpage.go, the goldens and docs/proposal.md, and the engineer worker writes it.

## Routing
- triage:engineer: check each listed claim against the code and the proposal, settle where the page goes, and decide whether the Related panel section belongs.
- worker engineer: write the Markdown page, add the mkdocs.yml nav entry and add links from existing pages.

## Open issues
- docs/site/command-center/ does not exist yet; only docs/site/command-center.md does. The plan must choose between creating the subdirectory (and how it relates to the existing page and its nav entry) and some other placement. It should also check whether another open docs issue is creating the same directory.
- internal/ui/related.go exists, but the git history shows #904's worker job orphaned by a controller restart. The plan must confirm whether the Related panel and back navigation are on main before documenting them.
- No product-manager, designer or documentation-planner triage roles exist, so only the engineer plans this. The eng-review reviewer runs on every PR by default.
