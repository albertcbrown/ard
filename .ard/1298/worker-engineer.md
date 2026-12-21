---
role: engineer
status: done
attempt: 1
---
Raises the pymdown-extensions lower bound to 14.0.1 in the docs site requirements, so the scanner no longer reports it as outdated.

## Changes
- docs/site/requirements.txt: `pymdown-extensions>=14.0.1`, comment updated; GHSA comment lines and the mkdocs-material pin are untouched.

## Testing
Checked the diff only. I did not run the strict docs build (`make docs-check`) or `make test`, and no Go code changed.

## Open issues
- The strict docs build was not run here; CI should confirm it passes with 14.0.1.
- The bound is open-ended, so the scanner will report each new release.
