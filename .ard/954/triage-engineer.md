---
role: engineer
status: done
attempt: 1
---
Refreshed against main: the plan still holds. It adds eight operator-facing entries to the troubleshooting page, each checked against the code, with links to the pages holding the detail. Size S, risk low.

## Open issues
- The audit is wrong on two points: the lock message reads "another ard serve holds the leader lock" with holder details, and a dry-run serve holds the same lock. The two log notes belong to different pages (job pages and scanner pages).
- `ard config keys` is still a stub on main (tracked in #872) although the keys page documents it. The plan leaves it out of the new entries; the keys page needs a separate fix.
