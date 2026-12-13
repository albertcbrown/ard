---
role: engineer
status: done
attempt: 1
---
Gives command center view 1 its own page-specific help and a footer capped at five keys plus `? all keys`, and documents it in the proposal. This round merges main into the branch and resolves the one conflict.

## Changes
- internal/ui: view 1 help groups, width-capped footer, key-consistency and footer-width tests, new goldens.
- docs/proposal.md: the Observability paragraph describes view 1 help and footer.
- internal/ui/testdata/ardcpu-*.golden: regenerated, because main's new goldens carried the old view 1 footer.

## Testing
Ran go test for internal/ui, hoststat, servecmd and snapshot; all pass. The full ./internal/... run timed out here, so it was not completed.

## Conflicts
- docs/proposal.md: both sides edited the single Observability line. I kept the branch's view 1 help and footer text and added main's "ard and job CPU (#768)" passage, including the k8s sentence now naming the ard and job CPU share.

## Open issues
None.
