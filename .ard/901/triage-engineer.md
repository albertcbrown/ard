---
role: engineer
status: done
attempt: 1
---
Gives open and closed issues one detail page layout, lists jobs oldest first with attempt and live duration for a running job, selects the running (else newest) job on open, and keeps description line breaks and lists. It flips the job index mapping with the order, adds eight golden cases at two widths, and updates the proposal. Size L, risk medium.

## Open issues
- Many existing detail goldens will change because the jobs table order and columns change.
- Issues #902 and #903 touch the job page and detail keys. This plan avoids the key handler, but a rebase may be needed.
- For a closed issue that has no finished-issue record, totals are computed from the loaded jobs.
