---
role: eng-review
status: done
attempt: 1
verdict: approve
---
The new labels.md page matches the code I checked: the label catalogue, the status-word precedence, the default keys, the five-blocker cap, and the nav and cross-links. Approved.

## Checks
- Lint: skipped; the change is docs and `mkdocs.yml` only.
- Diff coverage: skipped; the change adds no code.
- Verified against `internal/labels/labels.go`, `internal/snapshot/issuelist.go` (`issueStatus` order and `closedStatus`), `internal/keymap/keymap.go` (a/t/h/H), `internal/ui` (row marks) and `closeout.MaxBlockedBy = 5`.
- I did not run a mkdocs build and did not verify the approval-timing rule or the Blocked-by controller behaviour line by line.
