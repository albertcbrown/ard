---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
When a scanner exits non-zero, the controller log, the command center's scanner page and the status-issue notice will now point to the job log and give the exit code. The log and the command center will also show the job log's last few redacted lines. The change stays inside the scanner pipeline, the command center snapshot and UI, and the matching docs. Engineer is the only triage role in this repository, so the engineer plans it and the engineer worker builds it.

## Routing
- triage:engineer: plan the log fields, the tail rules for redacted and flagged logs, the notice text, the scanner page change and the tests that use a fake scanner script.
- worker engineer: code change in internal/scanner, the snapshot and the UI, plus tests and doc updates.

## Open issues
- The issue lists no checks for the command center part, so the plan should add one.
- The change overlaps with open issues #1251 (Docker daemon detection) and #1226 (scanner page counts). Both plans touch internal/scanner/pipeline.go, the snapshot and the UI scanner page. Merge conflicts are likely, so a maintainer may want to land #1251 first.
- The notice must keep job text off GitHub (fail closed, PRODUCT.md, Goals). Showing the tail only in the controller log and the command center fits that rule.
