---
role: engineer
status: done
attempt: 1
---
Adds a scanner-page help list (Move, Look, Other) and a shorter footer ending in `? all keys`, with a table test that checks the list against the key handler both ways. Size M, risk low.

## Open issues
- The proposal says `n` runs the scanner from the scanner page, but the page's key handler does nothing on `n`. The plan documents the real keys and does not rebind; a maintainer should decide whether `n` should work there.
- Several sibling help issues edit `help.go`, `view.go`, `help_test.go` and `docs/proposal.md`, so expect merge conflicts; #774 plans a similar helper to dispatch help by page.
- The Change the issue, Filter and Run groups are left out because no key does anything in them on this page.
