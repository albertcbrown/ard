---
role: engineer
status: done
attempt: 1
---
Adds offline tests in internal/servecmd that call the RebuildState and Serve handlers by name and run buildReader, with no production code changes. The plan has five steps. Size S, risk low.

## Open issues
- The offline Serve test (step 5) is optional. The worker should drop it if it would reach the network.
- `serveLoops` also checks the git version before it reaches credentials, so step 5 may be unreliable on some hosts.
