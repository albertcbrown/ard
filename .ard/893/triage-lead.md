---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Makes worker close-out tolerant of slips in the `fetched:` list. It documents the entry format in the built-in worker prompt, has the controller compute or verify sha256 from the landed path, and gives a malformed entry one retry with the parse error before the run fails. The engineer plans the close-out and retry changes, and the engineer worker implements them with tests and the docs update.

## Routing
- triage:engineer: implementation steps for the close-out sha256 compute/verify, the one-shot fix round on a `fetched` parse error, the built-in prompt text, and the test plan (missing, matching and mismatching sha256; retry then failure).
- worker engineer: Go change in the close-out and executor paths, the built-in prompt under internal/roles/workers/engineer/, and the Fetched inputs paragraph in docs/proposal.md.

## Open issues
- The change edits only the built-in prompt under internal/roles/, which is not a protected path. After merge, a maintainer must copy the prompt change by hand into the protected live prompt under .ard/workers/engineer/.
- The automatic retry changes how often a run reaches `ard:executor:failed`. The plan should state how the retry interacts with existing retry and attempt counting so that a run cannot loop.
