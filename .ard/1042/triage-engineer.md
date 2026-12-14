---
role: engineer
status: done
attempt: 1
---
Plans close-out to commit a redacted, capped `.jsonl` and a `.log` rendered only from those clean bytes and scanned again, with both files withheld if either is flagged. It also covers the path checks, the viewer's fallback for old logs, the doc updates and tests. Size L, risk medium to high because it is the committed-log secret-scan path.

## Open issues
- The renderer in `internal/agent/transcript` has no file header (issue, stage/role, agent, model, job ID, start time), so the plan adds one in close-out. A maintainer may prefer it in the renderer.
- Close-out needs the display zone; the plan passes it in as a new option, so the wiring site needs checking.
- No "stream-json carries no time" note was found in `docs/proposal.md`, so that doc item may already be done.
- #1044 and #1049 touch some of the same files, so expect merge conflicts.
