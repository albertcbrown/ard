---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
The local executor should notice when the Docker daemon can't be reached and return a typed error. Scanners, the reaper and the command center would then report the outage once as a single cause, instead of each one failing on its own with a bare exit status. The change touches the local executor, the scanner loop, the reaper, the command center header and docs/proposal.md. The engineer is the only triage role this repository has, so it plans the whole change.

## Routing
- triage:engineer: plan the daemon reachability check and its cache, the typed error, how scanners and the reaper handle the skip, the build-output tail in errors, the command center indicator, tests that use a fake docker binary, and the docs/proposal.md update.
- worker engineer: Go code change across the executor, scanner, reaper and UI, plus unit tests and the docs update.

## Open issues
- The change crosses several packages and adds an indicator to the command center that users will see. This repository has no architect, product-manager or designer triage role, so the engineer's plan should cover the error type's API and the header wording.
- It may overlap with other open work. Issue 1236 plans changes to internal/executor/local/docker.go, and issue 1226 plans changes to the command center header and the scanner pipeline. Whichever lands second may need a rebase.
- eng-review has no when: rule in .ard/config.yaml, so it runs on this PR without an explicit request.
