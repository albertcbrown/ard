---
role: engineer
status: needs-human
attempt: 1
---
The test-first pipeline is XL: it adds a second worker stage on one branch and one PR, new controller gates, a new plan section, a new starter role and prompt changes, and it updates the proposal and the docs site. That is well past the worker's block limit, so no plan was written. A split into a parent issue and a staged series is proposed below.

## Open issues
- Proposed split, each stage one PR that leaves the build green:
  1. Plan format: a `## Tests` section in the plan, with parsing and validation of the test names (internal/triage), and the proposal's triage plan format. Routing of docs-only and config-only issues straight to the engineer.
  2. Configuration and hand-off: a worker order (recommendation: a `workers.order` key in config, with an optional per-issue `worker:` list from the lead taking precedence), the labels and `:done` hand-off on one branch and one PR, and the label table in the proposal.
  3. Controller gates: the red check after the test-engineer, using `go test -list` and `-run` on the named tests in the credential-free sandbox, with redacted output. The green check and the test-file edit guard after the engineer, compared against the test-engineer's commit. Timeouts and caps for the extra stage. Close-out line `tests: N written, N red → N green`. Table-driven tests on the GitHub fake and a fake executor. This stage is the largest and may need a further split into red and green/guard.
  4. Review routing: test problems go to the test-engineer, code problems to the engineer. It shares files with #1374.
  5. Starter role and prompts: `internal/roles/workers/test-engineer/`, plus the starter lead and engineer triage prompts. It shares files with #1376. Docs site (roles, configuration) updates.
- Stage 3 overlaps the diff guard budget in #1373, so the two plans should agree on the guard files.
- The repository's own `.ard/workers/test-engineer/`, the `.ard/triage/` prompts and `.ard/config.yaml` are human-owned. A maintainer has to adopt the starters through `ard init` or the U key.
- A maintainer should file the parent issue and the stage issues, or confirm the split, before work starts.
