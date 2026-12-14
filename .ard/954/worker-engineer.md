---
role: engineer
status: done
attempt: 1
---
Adds eight operator-facing troubleshooting entries (waiting, budget/limit, paused serve, leader lock, browser toast, withheld logs, keyboard config errors, malformed `fetched:`) to the troubleshooting page, each checked against the code.

## Changes
- docs/site/troubleshooting.md: eight new symptom/cause/fix entries with links to labels, command center, operations, keys, security and job pages.

## Testing
Docs only. mkdocs is not installed here, so `mkdocs build --strict` was not run; link targets were checked to exist. Message strings were checked against the sources. `make lint test` was not run since no code changed.

## Open issues
- Audit differences: the lock message is "another ard serve holds the leader lock" with holder details, and dry-run shares the lock. The two log messages appear on different pages (job vs scanner).
- `docs/site/keys.md` documents `ard config keys`, but main still registers it as a stub (#872). The new entries do not mention it; keys.md is left unchanged.
