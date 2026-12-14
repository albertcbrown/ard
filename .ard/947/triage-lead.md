---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a new operator-facing site page on running ard with the Kubernetes executor, plus its mkdocs.yml nav entry and links from related pages. The change is docs only and every claim has to be checked against the serve command, the config code and the Helm chart, so the engineer plans it and the engineer worker writes it.

## Routing
- triage:engineer: list the code sources to check (executor config, the k8s serve flags and environment variables, chart values, the role-images runbook, the in-progress work tracked in #54) and the pages to link from.
- worker engineer: write docs/site/kubernetes.md, add the nav entry and cross-links. No code changes.

## Open issues
- The page describes deploy/charts/ard-serve but must not edit it. deploy/ is under merge.protected_paths, so a stray edit there would hold the PR for a human approval.
- The issue lists topics from an audit that nobody checked against the code. Where the code disagrees, the worker should follow the code and say so in the PR.
