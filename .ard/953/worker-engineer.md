---
role: engineer
status: done
attempt: 1
---
Updates the getting-started page for what `ard init` writes, how the command center opens, and where a filed issue appears and when it waits.

## Changes
- docs/site/getting-started.md: step 2 covers the `.gitignore` line and context docs (written only when missing) and `--dry-run`; step 6 says the command center opens on a terminal and `--ui` forces it; step 7 explains the Intake column and that `ard:waiting` is set after planning.

## Testing
Docs only; mkdocs not installed. Checked relative links and anchors by hand.

## Review findings
- docs/site/getting-started.md:99: fixed: now says that when blockers close ard removes `ard:waiting`, re-plans, and a fresh `ard:approved` is needed.

## Open issues
None.
