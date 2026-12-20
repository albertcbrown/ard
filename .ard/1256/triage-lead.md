---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Lets the Kubernetes executor run roles from the shared roles repository. Today the config loader rejects that combination, and the job Pod's pre step refuses roles from any repository other than the job's own. This is a clear change in line with the Phase 3 goals in VISION.md. The only triage role in this repository is the engineer, who will plan it, and the engineer worker will implement it.

## Routing
- triage:engineer: implementation steps across internal/config, the job manifest contract, per-job token minting and internal/jobpre, plus the unit tests and the doc updates to docs/proposal.md and docs/site/kubernetes.md.
- worker engineer: Go code change with unit tests and docs.

## Open issues
- The change touches several packages, the job manifest contract (a public interface between the controller and the Pod) and token scoping. No architect or product-manager triage role exists here, so the engineer's plan should settle the manifest field shape and the scope of the minted token.
- Token scoping is security-sensitive: the read token gains a second repository when a job needs it. Reviewers should check that the scope stays read-only and that jobpre refuses any roles repository except the configured one.
- Out of scope: role images built from shared-role Dockerfiles and the kimi adapter on Kubernetes. If role images do not just work, they need a follow-up issue.
