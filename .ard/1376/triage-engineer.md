---
role: engineer
status: done
attempt: 1
---
Trims the embedded starter prompts (four reviewers, the worker and the triage engineer) under 200 lines each by removing only text that close-out validation already rejects, and updates the pinned-phrase tests on purpose. Size L, risk low to medium since it only changes prompt text.

## Open issues
- Each removal needs a named close-out check with a clear error; the plan makes the worker keep any passage without one.
- This repository's own prompts under .ard/ are not touched; they change only via the starter drift or ard-init pull request.
- The one-week cost and rejection-rate comparison is a maintainer follow-up.
- Rebase conflicts are likely with the open issues that also edit prompts (1372, 1373, 1374).
