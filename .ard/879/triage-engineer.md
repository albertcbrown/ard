---
role: engineer
status: done
attempt: 1
---
Refreshes the plan for the Python stage of the lts scanner against main, where the Go, JavaScript and Ruby stages now exist. It adds jq programs for manifests, lockfiles and PyPI comparison, a new step in the scan script, fixtures and a docs update. Size L, risk medium.

## Open issues
- PyPI fixtures are recorded by the worker with no publisher checksum, so they need a manual review.
- The plan makes a small additive change to the shared outdated.jq (an optional note for range lower bounds).
- Sibling lts stages (#881 to #884) edit the same scan script, tests, CAPTURE.md and proposal, so merge conflicts are likely.
- A maintainer must copy the built-in role to the protected live scanner directory after merge.
