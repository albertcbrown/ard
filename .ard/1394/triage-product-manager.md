---
role: product-manager
status: done
attempt: 1
---
Requires a redacted, untrusted-marked event feed written to disk that resumes stored events after a restart, plus the validated `operator.wake` key, with nothing waking an agent. The section lists eleven acceptance criteria, including pane lines only if the dock is already on the default branch, and what is out of scope.

## Open issues
- If the dock pane has not landed when work starts, this slice shows nothing on screen beyond log messages. Whichever of the two slices lands second needs to connect the feed to the pane.
- The no-duplicate, no-gap guarantee applies to stored events only. Mirror changes and log records are lost while serve is down, and withheld records are dropped on purpose.
