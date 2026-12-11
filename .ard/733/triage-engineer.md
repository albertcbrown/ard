---
role: engineer
status: done
attempt: 1
---
Plans a scanner detail page and run log view reached from the Next tick box, backed by a new `runs.job_id` column, a `Runs` query, a `ui.ScannerSource`, a `.redacted` marker and a controller-written `.tail` file for running logs. Size L, risk medium because of the scanner pipeline change, a schema migration and the owner-approved unredacted local tail.

## Open issues
- The plan follows the owner's later decision (controller-written unredacted `.tail`); it is an exception to the job page's committed-redacted-only rule and `docs/proposal.md` records it. Reviewers should check the tail is never committed or posted and is deleted when the run ends.
- The tail size and interval (about 64 KiB, 2s) are my choices; adjust if wanted.
- Size could approach the worker's block limit with goldens; the tail (steps 4 and 5) can be split out if it does.
