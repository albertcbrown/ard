---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change raises the certifi floor to 2026.11.20 in docs/site/requirements.txt, exactly as plan.md describes. The advisory comment, which is still true, and the sibling idna and pymdown-extensions lines are untouched. Approved.

## Checks
- Version existence: certifi 2026.11.20 exists on PyPI, confirmed with a PyPI JSON fetch.
- Lint and diff coverage: skipped; the change is a single version string in a requirements file with no code lines.
