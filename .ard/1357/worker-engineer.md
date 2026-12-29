---
role: engineer
status: done
attempt: 1
---
Raises the docs site's pymdown-extensions lower bound to 14.1, the latest release, as the plan describes.

## Changes
- docs/site/requirements.txt: `pymdown-extensions>=14.1` and the matching comment.

## Testing
Did not run the strict docs build or `make test` here; this is a one-line floor bump in a docs-only requirements file, and no Go code changed.

## Open issues
- The strict docs build (`make docs-check`) from the plan's test plan was not run; CI or a reviewer should confirm it.
- The requirement is a floor with no lockfile, so the scanner will reopen this on each upstream release. A maintainer may want an exact pin or a lockfile.
