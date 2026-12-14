---
role: engineer
status: done
attempt: 1
---
Plans a new operator page, docs/site/kubernetes.md, with a nav entry in mkdocs.yml and links from the configuration, operations and command-center pages. Every flag, variable and chart value is to be checked against the serve command, the config code and the chart. Size M, risk low.

## Open issues
- The page describes the chart under deploy/, which is a protected path, so the worker must read it and not edit it.
- docs/proposal.md says roles with a Dockerfile use the agent image until in-cluster builds exist, but the chart and runbook now support role image builds. The worker follows the code and notes this in the PR.
- The role-images runbook is outside the mkdocs docs directory, so the page links it by absolute URL to keep the strict build passing.
