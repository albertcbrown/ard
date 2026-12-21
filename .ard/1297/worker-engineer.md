---
role: engineer
status: done
attempt: 1
---
Bumps the exact mkdocs-material pin in the docs site requirements from 9.8.2 to 9.8.3, as the lts scanner reported.

## Changes
- docs/site/requirements.txt: `mkdocs-material==9.8.3`. Nothing else changed.

## Testing
Checked PyPI metadata for 9.8.3: it requires `mkdocs>=1.6,<2` and `pymdown-extensions>=11.0.1`, so it is compatible with the pinned mkdocs 1.6.1 and the `pymdown-extensions>=14.0` floor. Confirmed the pin line changed. I did not run the docs build or `make lint test` (no code changed).

## Open issues
- Issue #1298 also edits this file (a different line), so whichever merges second may need a rebase.
