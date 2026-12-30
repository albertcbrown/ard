---
role: engineer
status: done
attempt: 1
---
Stops mounting the worker's report and logs for reviewers, filters ard's own worker and triage comments out of the reviewer's comments, and passes only the per-finding notes in later rounds. It adds the framing question to the starter prompt and updates the proposal. The plan has nine steps; size L, risk medium because it adds a field to the executor job shared by the local and Kubernetes executors.

## Open issues
- The repository's own `.ard/reviewers/eng-review/prompt.txt` cannot be edited by agents. A maintainer must copy the prompt changes there by hand.
- The two-week before-and-after measurement cannot be done in this PR and should be tracked separately.
- The plan keeps the triage role files under `.ard/N/` visible to the reviewer, since the proposal names only the worker report and logs. A maintainer should say if those should be hidden too.
- Hiding the logs directory needs a new scrub-directory field on the executor job (the existing scrub handles single files only).
