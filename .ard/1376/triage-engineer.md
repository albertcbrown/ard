---
role: engineer
status: done
attempt: 1
size: L
risk: low
---
Refreshed against main: trims the embedded starter prompts (four reviewers, the worker and the triage engineer) under 200 lines each, removing only text that close-out validation already rejects with a clear error. It updates the pinned-phrase tests on purpose. Size L, risk low, since only prompt text changes.

## Open issues
- Each removal needs a named close-out check with a clear error; the worker keeps any passage without one.
- This repository's own prompts under .ard/ are not touched; they change only through the starter drift or ard-init pull request.
- The one-week cost and rejection-rate comparison is a maintainer follow-up.
- Issues 1373 and 1374 have landed, so the prompt line counts changed (the triage engineer prompt is now 224 lines). Issue 1372 is still open and may conflict.
