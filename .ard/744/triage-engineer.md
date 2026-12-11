---
role: engineer
status: done
attempt: 1
---
Plans f/F filters (ard, workable, open, all) and a live / search for the stage view, with a shared label helper, a new snapshot field for require_approval, header display, tests, goldens and a proposal update. Size M to L, risk low to medium.

## Open issues
- The shared ard-label helper from #739 is not on main, so the plan adds one in internal/labels; whichever of #739 and this lands second should switch to it.
- open and all have no extra data until #745 lands; the plan labels them as covering open issues ard has seen, and no closed issues appear under all yet.
- The header, help and footer text overlap with #740 and #743, so a rebase is likely.
