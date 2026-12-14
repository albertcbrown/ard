---
role: engineer
status: done
attempt: 1
---
Brings the docs landing page and README up to date: the label table gains the waiting and priority labels, both pages link the command center, and the README loop table covers the missing loops without a hard-coded count.

## Changes
- docs/site/index.md: rows for `ard:waiting` and `ard:p0`–`ard:p3` (matching labels.md), a link to the labels reference, and command center links.
- README.md: "six loops" becomes "a set of loops"; added PR watch, Approvals, Digest, Stale and Mirror rows; links to Operations and the command center.
- docs/site/operations.md: the `--loops` name `issues` corrected to `mirror`.

## Testing
Docs only; I did not run `make test` or `mkdocs build`. Checked by hand that the link targets exist and that loop names and intervals match `knownLoops` and `internal/config/defaults.go`.

## Open issues
Audit items checked against the code:
- Confirmed: README "six loops" was stale. serve.go `knownLoops` has 15 names.
- Confirmed: the index label table lacked `ard:waiting` and `ard:p0`–`ard:p3`.
- Corrected: the audit calls the loop "issues", but the code names it `mirror` (`intervals.issues` is deprecated). The README and operations.md use `mirror`.
- The Stale row says "periodic" because I did not verify its cadence.
- Janitor, budget and limits are named only through the link to Operations.
