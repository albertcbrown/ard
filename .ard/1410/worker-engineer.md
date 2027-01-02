---
role: engineer
status: needs-human
attempt: 1
---
The default branch already holds this change: commit 7b2fbcb (#1410) added `Report`, `ParseReport` and the promoted decision line in `internal/closeout/comment.go`, the four headings in all 11 starter prompts, the prompt test, and the docs. I made no edits.

## Open issues
- A maintainer should confirm whether the issue can be closed as done, or say what is still missing. The earlier commit's notes say the blocked and needs-network prompt examples were not added, and the prompt length ceilings were raised by 20.
- I did not finish a test run here: `go test ./internal/closeout ./internal/roles` timed out after 2 minutes.
