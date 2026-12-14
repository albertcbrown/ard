---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Close-out will commit two files per job: the redacted, capped raw stream as `.jsonl`, and a readable `.log` rendered from it, which is secret-scanned a second time. The committed-path checks and the viewer also need to accept the new `.jsonl`. Part 1's renderer has already landed in `internal/agent/transcript` (merged as #1047), so nothing blocks this, and the engineer is the only triage role this repository has.

## Routing
- triage:engineer: lay out the steps for close-out in `internal/closeout`, path acceptance in `internal/redact` and `internal/servecmd/jobinfo.go`, the viewer's fallback to the `.jsonl` sibling for old logs, a check of the kube executor's path, the doc updates and the tests. These steps cross several packages and touch the committed-log security path (redact, scan, cap, render, scan again, failing closed).
- worker engineer: code, tests and docs changes, run with `make lint test`.

## Open issues
- This change touches the committed-log secret-scan path, which the quality bar in PRODUCT.md (Goals) depends on. Reviewers should confirm that the `.log` is rendered only from the cleaned `.jsonl` bytes and that one flagged file withholds both.
- Open issue #1044 (lint fixes in `internal/redact`) and open issue #1049 (`docs/proposal.md`, `internal/servecmd`) edit some of the same files. Expect merge conflicts, but neither one blocks this issue.
