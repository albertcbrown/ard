---
role: architect
status: done
attempt: 1
---
The design detects the agent image requirement when config is loaded: `ard config check` reports it, and `ard serve` leaves the role out instead of failing jobs. It also moves a misplaced build argument in the security-review starter, which otherwise fails to build even when the agent image is set. No self-contained base image and no ADR are needed.

## Open issues
- Skipping `security-review` means the merger can merge a PR with no security review, as long as the other requested reviews pass. This is in tension with the fail-closed principle in `.ard/VISION.md` (Principles). The design follows the requested skip; a maintainer should confirm it.
- This repository's own `.ard/reviewers/security-review/Dockerfile` has the same build argument problem, and workers may not edit it. A maintainer needs to update it, for example through the starter update after this lands. Setting `ARD_AGENT_IMAGE` alone is not expected to fix it.
- If every reviewer is skipped, worker PRs stay drafts.
- PRs that already carry `ard:executor:failed` are not cleared by this change and need a manual retry.
- The `when:` rule suggested as a fix in the issue does not stop the failure on matching PRs, so the design leaves it out of the problem text.
- Cluster role image builds default to the `latest` tag of the agent image. Whether that image is published depends on #55 and was not checked here.
