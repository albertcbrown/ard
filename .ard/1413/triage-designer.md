---
role: designer
status: blocked
attempt: 1
---
No UX section was written: this screen displays four stored report parts in a shared order, and neither is on the default branch yet. It waits on #1411 (storing the parts, which itself waits on #1410) and on #1412 (the shared ordering package), after which the design can be written against the real fields and order.

## Open issues
- The triage lead finished this stage as done and noted it should not start until #1411 and #1412 land. A maintainer should link those dependencies and rerun design once they merge.
- The command center already has six views, and "Waiting on you" is already the name of a column in the Agents view and of a digest section. The design will need to settle the new view number and key, and how the screen relates to those existing places.
