---
role: engineer
status: done
attempt: 1
---
Raises the idna lower bound in the docs site requirements from 3.15 to 3.22, the latest release, as the plan describes.

## Changes
- docs/site/requirements.txt: `idna>=3.15` is now `idna>=3.22`. The advisory comment is unchanged, since the new floor still covers the fix.

## Testing
Checked the diff: one line changed. I did not run the pip dry-run or `mkdocs build`, and the Go tests are unaffected by this docs-only change.

## Open issues
- #1094 and #1095 edit neighbouring lines of the same file, so merge conflicts are possible.
