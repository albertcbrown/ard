---
role: engineer
status: done
attempt: 1
---
Refreshed the documentation-only plan against main: it adds a section for each starter scanner, completes the override lists on the scanner and reviewer pages, documents the license reviewer's allowlist, and adds a scanner page section to the command center docs. Size M, risk low.

## Open issues
- The worker should limit command-center edits to the scanner sections, since other open docs issues edit nearby pages.
- `make docs-check` needs mkdocs on the worker's host; without it, run the docscheck Go tests and say so.
