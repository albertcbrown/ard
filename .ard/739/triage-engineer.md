---
role: engineer
status: done
attempt: 1
---
Plans a filter so the dashboard Issues box lists only open issues with an ard: label, plus cache pass-throughs that drop closed issues, and an idle reason taken from the stage label in place of done. It includes tests, regenerated goldens and the proposal update. Size M, risk low.

## Open issues
- The idle-row reason follows the stage-label proposal; the owner has not yet confirmed it over keeping done.
- The plan adds a neutral `-` mark for idle rows, which the issue did not specify.
