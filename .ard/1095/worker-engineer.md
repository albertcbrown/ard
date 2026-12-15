---
role: engineer
status: done
attempt: 1
---
Raises the certifi floor in the docs site requirements from 2026.10.18 to 2026.11.20, the latest release.

## Changes
- docs/site/requirements.txt: `certifi>=2026.11.20`. The advisory comment is unchanged, since the new floor still covers it.

## Testing
Confirmed 2026.11.20 exists on PyPI (HTTP 200 on its JSON page). Ran `go test ./internal/docscheck/...` (the docs drift test): passes. The full `make test` exceeded the 2-minute tool timeout here, so it was not completed.

## Open issues
- Full `make lint test` was not run to completion; the one-line change affects only the docs requirements file.
