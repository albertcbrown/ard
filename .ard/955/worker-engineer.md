---
role: engineer
status: done
attempt: 1
---
Adds operator-facing entries to the security page for the host-job warning, `ARD_AGENT_IMAGE`, the local config file, the `network` setting and fetched-input checks, each checked against the code.

## Changes
- docs/site/security.md: extends the Host mode bullet with `ARD_AGENT_IMAGE`; adds four bullets (host-job reach, local config, `network`, fetched inputs) linking to the Configuration and Workers pages.

## Testing
Docs only. Checked claims against internal/executor/local/hostwarn.go, internal/ui/config.go, internal/closeout/fetched.go and the existing docs pages. Did not run mkdocs (not installed); links point at anchors that exist.

## Open issues
- The audit was partly wrong on `network`: it is advisory for agent steps, but Docker enforces no network for a worker's test step and a reviewer's aid.
- The host warning names the private key file path (readable), not a token the agent holds.
- No mkdocs.yml change: no new page.
