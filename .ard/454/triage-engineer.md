---
role: engineer
status: done
attempt: 1
---
Lets scanner-stage jobs run on the Kubernetes executor: the pod already has the output volume, so the plan adds the host-side output dir, has the post container serve findings.jsonl, copies it back in the controller, and enables the LLM scanner engine under k8s. Size M, risk medium because it touches the pod contract and a protected chart path.

## Open issues
- The admission chart under deploy/charts/ard-serve/ is a protected path; the plan only changes a comment there, since existing rules already allow the output volume. Merge needs human approval.
- The kind end-to-end case needs docker, kind, kubectl and helm, so it only runs with ARD_KIND_E2E=1.
- No architect role exists; a maintainer may want to review the post container change (it now packs findings.jsonl).
