---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: adds a scanner-page help list (Move, Look, Other) and a shorter footer ending in `? all keys`, with a table test that checks the help list against the key handler both ways, regenerated goldens and a proposal update. Size M, risk low.

## Open issues
- The proposal says `n` runs the scanner from the scanner page, but `scannerKey` does nothing on `n`. The plan documents the real keys and does not rebind; a maintainer should decide whether `n` should work there.
- The Change the issue, Filter and Run groups are left out because no key does anything in them on this page.
- Sibling help issues (#773, #774, #775) still edit `help.go`, `view.go`, `help_test.go` and `docs/proposal.md`; expect merge conflicts. #774 may add its own `helpLinesFor`; the plan says how to merge with it.
