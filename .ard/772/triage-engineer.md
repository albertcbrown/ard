---
role: engineer
status: done
attempt: 1
---
Adds page-specific help and a matching footer for the Timeline view (view 4) in the ui package, with a table test that checks the help against the key handler, regenerated goldens and a docs/proposal.md update. Size M, risk low.

## Open issues
- On view 4 the keys h, H, t, a and o act on the issue selected in the issue list, not the highlighted Timeline item, because they use the shared selection. The plan documents this in the help rows and does not rebind; a maintainer should decide whether to make them follow the highlighted item.
- The Filter and Run groups are empty on this page, since no such keys work here, so they are left out.
- The sibling help issues edit the same files; land them one after another to avoid conflicts.
