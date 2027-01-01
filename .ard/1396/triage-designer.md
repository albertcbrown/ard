---
role: designer
status: done
attempt: 1
---
Specifies how sending, replies, wake diagnoses, cost and budget pauses appear in the existing operator pane and header, with exact wording for pause, failure and unavailable states and for the help and config screens. It narrows the parent operator design to this slice and adds no design files or command line flags.

## Open issues
- Replies need to be split into lines before cleaning, or the status reply and draft blocks collapse into one line.
- The pane history starts empty after a restart even though the operator session resumes. Reloading the saved transcript into the pane would be a separate addition.
