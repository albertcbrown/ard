---
role: engineer
status: done
attempt: 1
---
Adds a per-issue diff budget (S 200, M 800, L the role cap, overridable with a `size_budget` key) computed by the controller after the existing diff guard, with an optional `files:` list in the triage role file. Over budget adds a PR note and a reviewer input; over twice the budget holds with the `over_plan_budget` reason. The plan has nine steps with table tests. Size L, risk medium because it touches the worker guard path for every PR and the role-file parser.

## Open issues
- The embedded engineer prompt template can be updated by the worker, but a maintainer must sync `.ard/triage/engineer/prompt.txt` by hand after merge.
- Where reviewer inputs are staged, and whether the snapshot already has per-PR changed lines, were not confirmed in the code; the worker must locate both and reuse existing data rather than add API calls.
- UI changes need regenerated golden files.
