---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This is a bug fix in the reviewfix loop. A resolved conflict round is capped as unresolved when ard commits on top of the merge, because the check only looks at the PR head. The fix stays in `mergeIncludes` in `internal/reviewfix/loop.go` and its tests, so the engineer can plan it alone.

## Routing
- triage:engineer: plan the change to the merge detection (search the first-parent range back to the recorded head, and allow later commits only if they touch `.ard/<n>/`), plus the three new conflict-round test cases.
- worker engineer: code change in `internal/reviewfix` with unit tests, checked by `make lint test`.

## Open issues
- The new check needs to list the commits in a range and the files each commit changed. If the git interface used by reviewfix cannot do this yet, the change may add a small helper there. That fits the controller's own git layer and is not a new dependency.
- The three affected PRs that are already capped as needing a human will not clear on their own once this lands. A maintainer may need to re-queue them by hand.
