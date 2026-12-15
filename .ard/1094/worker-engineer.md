---
role: engineer
status: done
attempt: 1
---
Raises the pymdown-extensions lower bound in the docs requirements to 14.0, as the issue asks.

## Changes
- docs/site/requirements.txt: `pymdown-extensions>=14.0` plus a comment line; the GHSA comments are unchanged since 14.0 covers all those fixes.

## Testing
Not run: no docs build or venv install was done here. The plan's `make docs-check` should be run in CI.

## Open issues
- mkdocs.yml's superfences custom fence was not verified against 14.0; edit it or cap the version if the strict build fails.
