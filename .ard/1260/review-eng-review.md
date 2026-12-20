---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The docs-only change covers all six items in the issue, and the parts I spot-checked match the code and configuration docs. Approved.

## Checks
- Lint: the repository has no lint target for this docs-only change. I read the change by hand.
- `make docs-check` could not run here because `mkdocs` is not installed. The mkdocs strict build and drift test are unverified. The new `#janitor` anchor and the `configuration.md` link look valid.
- Diff coverage: skipped; no code lines were added.
- Spot-checked against the code: janitor retention (90 days), interval (daily) and period (30 days); the new Reaper cause names; and the `stale.*` and `max_review_rounds` keys.
