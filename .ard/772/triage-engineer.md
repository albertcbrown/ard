---
role: engineer
status: done
attempt: 1
---
Refreshes the plan against main: adds page-specific help and a matching footer for the Timeline view in the ui package, with a table test against the key handler, regenerated goldens and a docs/proposal.md update. Size M, risk low.

## Open issues
- On view 4 the keys h, H, t, a and o act on the issue selected in the issue list, not the highlighted Timeline item. The plan documents this in the help rows and does not rebind; a maintainer should decide whether to make them follow the highlighted item.
- The Filter and Run groups are empty on this page, so they are left out.
- Other open help issues (773 to 776) edit the same files; land them one after another to avoid conflicts.
