---
role: engineer
status: needs-human
attempt: 1
---
No plan was written: the request is size XL (over the 3,000-line limit for the engineer worker, counting about 15 golden frames), so it should be split before a worker starts. Risk of the whole change is medium, because it touches internal/ui key handling, the snapshot and servecmd data plumbing, and log display (invariant 7).

## Open issues
- Proposed split, each part sized M to L:
  1. Focus model and navigation (internal/ui only). Add a focused-box field to Model (internal/ui/model.go), a reading-order list of the boxes the current layout draws (renderDashboard in internal/ui/dashboard.go, which already branches on dashStackWidth and dashWideWidth), left/right with wrap, and heavy border on the focused box (dashBox already takes a heavy flag). Per-box selection with j/k, an `enter` target per box, a navigation stack so `esc` restores focus and selection, and removal of the `expand` field and its enter handling in internal/ui/keys.go. Golden frames for each box focused at 120x40 and 80x24, key tests, help and footer text, and the docs/proposal.md key description (the "Command center, view 1" bullet).
  2. Issue detail page. It builds on openDetail and renderDetail in internal/ui/detail.go. Snapshot needs the issue body, which snapshot.OpenIssue lacks today (it has Number, Title, Labels), so add a Body field filled from the open-issues cache in internal/servecmd/snapshot.go (cachingReader), keeping internal/ui free of internal/github (TestNoGitHubImport). Shows the URL, labels with `ard:` first, a scrollable wrapped body through Clean, and the newest-first job list with `enter` to open a job. Untrusted-text tests and goldens.
  3. Job detail page and file view. Job rows and files come through a new interface in internal/servecmd, backed by the state DB (state.Job, JobUsage) and the job's files under .ard/<n>/ (close-out, logs/, costs/). Log display must read the committed redacted copy only, and show "no redacted copy yet" when none exists, rather than running the redactor in the UI. The alternative, running internal/redact (Redactor.Log or Text) before display, needs a human decision. Redaction test with a planted token, untrusted-text tests, goldens, `esc` back to the issue page with the job selected.
- Decision needed on the log source above (committed redacted copy versus running the redactor).
- Parts 1 to 3 touch no protected paths, and no network inputs are needed.
