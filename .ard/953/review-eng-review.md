---
role: eng-review
status: done
attempt: 2
verdict: approve
---
The blocker sentence now says ard removes `ard:waiting`, re-plans, and needs a fresh `ard:approved`. That matches labels.md and fixes the previous finding. The rest of the docs change is accurate. Approved.

## Checks
- Lint/mkdocs: not run; the change is docs only. I checked by hand that `labels.md#blocked-by` (heading "Blocked by") and `command-center.md#2-agents` (heading "### 2 Agents") resolve.
- Diff coverage: not applicable.

## Previous findings
- docs/site/getting-started.md (blocker wording in Step 7): resolved
