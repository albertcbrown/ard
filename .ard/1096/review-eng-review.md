---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The change raises the idna floor from 3.15 to 3.22 in docs/site/requirements.txt. This is the single line plan.md describes. No other lines changed, and the advisory comment is kept as planned. Approved.

## Checks
- Lint: skipped. The change is one line in a pip requirements file, which the repository's Go lint does not cover.
- Diff coverage: skipped. The change adds no code.
- I did not run `pip install --dry-run` and did not confirm that idna 3.22 exists on PyPI. I relied on plan.md and the issue for that.
