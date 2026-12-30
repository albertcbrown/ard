---
role: lead
status: done
attempt: 1
next: [triage:product-manager, triage:architect, triage:designer, triage:documentation-planner, triage:engineer]
worker: engineer
---
Some role Dockerfiles, like the security-review starter, build on the agent image. When no agent image is configured, ard should catch this at config load and skip the role, so it no longer fails every pull request when the job runs. The fix spans config validation, the executors, role scheduling, the starter update dialog and `ard init` output, and the docs. So it goes to the full set of triage planners before the engineer implements it.

## Routing
- triage:product-manager: changes user-visible behaviour. A role is now skipped instead of failing, and ard shows warnings. The plan must say whether to also ship a self-contained base image for the security-review starter.
- triage:architect: touches several packages: config check, local and Kubernetes executors, scheduling/skip, starter drift and `ard init`. The architect decides where the "role needs the agent image" detection lives and whether role images built for Kubernetes need the same check.
- triage:designer: new config-check problem text, a `role.skipped` reason, a command-center warning, and new wording in the starter update dialog and `ard init` output.
- triage:documentation-planner: the issue asks for proposal (executors, role Dockerfiles), configuration and troubleshooting doc updates.
- triage:engineer: implementation steps and the acceptance tests (config-check problem, no job claimed, unchanged behaviour when the agent image is set).
- worker engineer: Go code, tests and docs.

## Open issues
- Workers may not edit `.ard/reviewers/`. A worker can fix the starter under `internal/roles/reviewers/security-review/`. Changing this repository's own `.ard/reviewers/security-review` copy, or giving it a `when:` rule in `.ard/config.yaml`, needs a maintainer. Until this lands, a maintainer may want to do one of those to unblock pull requests.
- Possible overlaps:
  - The starter update dialog is also changed by issue #1378, in `internal/servecmd/starterupdate.go` and `internal/ui/starter.go`.
  - The security-review starter Dockerfile is also named by the stdlib CVE plans (issues #1397, #1400, #1401 and #1402).
  - The engineer should consider ordering against these when suggesting dependencies.
- The issue's alternative fix depends on the default agent image (issue #55), which is still open in Phase 3. This issue does not need to wait for it.
