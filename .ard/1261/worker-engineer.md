---
role: engineer
status: done
attempt: 1
---
Corrects factual errors on seven user docs pages so they match the code. Prose only, no behaviour change.

## Changes
- configuration.md: loop-interval minimum now excepts `intervals.mirror` (5s); protected-path starter list matches `internal/roles/config.yaml`; `network` default is `true`, enforced for the worker test step under Docker.
- getting-started.md: `ard setup` rows now include `workflow` and `ARD_BOT_LOGIN`, labels are created only when all policy checks are green; triage interval is 1 minute.
- index.md: example label is `ard:triage:lead:running`; notes the lead's request is `ard:pending` with no state suffix.
- labels.md: a custom `intake.label` is also created by `ard labels sync` and `ard setup`.
- command-center.md: `v` cycles transcript, parsed and raw; dashboard `]`/`[` spend cap bullet added.
- troubleshooting.md: Timeline view (4); old git is refused at startup with the "too old" message.
- kubernetes.md: removed the reference to the closed tracking issue; limits kept.

## Testing
`go test ./internal/docscheck/...` passes. `make docs-check` could not run fully here because `mkdocs` is not installed, so the strict site build was not run. Grep confirms no stale text remains. The new link targets in configuration.md exist.

## Open issues
- The mkdocs strict build is unverified locally; CI should run it.
- Open issues 1236, 1251, 1254 and 1256 touch some of the same pages, so a rebase may be needed.
