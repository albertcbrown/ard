---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Docs-only change: a new operator-facing page in the published site describing the command center, plus its nav entry in mkdocs.yml and links from related pages. The engineer plans the page from the UI code, its goldens and the proposal, verifying each claim against the code.

## Routing
- triage:engineer: map each requested section to the code and goldens under internal/ui/ and the serve flags in cmd/ard, note where the audit list differs from the code, and plan the page, nav entry and cross-links.
- worker engineer: write the page and update mkdocs.yml and linking pages; no code changes.

## Open issues
- Only the engineer triage role exists here, so no product-manager, designer or documentation-planner section will be added.
- Several open issues touch the same UI behaviour or docs: #907 (log viewport and autoscroll), #941 (run-now on the scanner page), #959 (serve --ui help text) and #872 (key map and its docs). The page should describe only behaviour that has merged and avoid key details that those issues will change. It should link to the keys reference only once that page exists.
- #948 also edits docs/site/configuration.md, which already mentions the command center. Any cross-link added there may conflict with that change.
