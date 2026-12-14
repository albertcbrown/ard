---
role: engineer
status: done
attempt: 1
---
Plans eight new entries for the troubleshooting page, each checked against the code or the proposal, with links to the pages that hold the detail. It is docs only: size S, risk low.

## Open issues
- The audit is wrong on two points. The lock message really reads "another ard serve holds the leader lock" with the holder's pid, host and start time, and a dry-run serve holds the same lock. The two log notes belong to different pages: "no redacted copy yet" is on job pages and "withheld: not redacted" is on scanner pages.
- Do not link to `ard config keys` unless the subcommand is on main when the worker starts.
