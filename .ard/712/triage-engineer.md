---
role: engineer
status: done
attempt: 1
---
Adds a confirmed `h` key (`H` in the pipeline view) to the command center that toggles the needs-human label, using an injected function in servecmd that goes through the effect layer. Release clears the issue and its open ard PR; hold adds to the issue only. The plan has seven steps with UI, servecmd, golden and docs tests. Size M to L, risk low to medium.

## Open issues
- The pipeline-by-stage view's `h`/`l` movement is not in the code yet. The plan handles only `H` there if that work has not landed.
- The PR is found by listing open PRs and matching the worker branch name to the issue number; no stored issue-to-PR link was found.
