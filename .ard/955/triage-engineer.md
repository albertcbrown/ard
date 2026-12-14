---
role: engineer
status: done
attempt: 1
---
Adds five short entries to the operator security page (local config file, the network setting, fetched-input records and the checksum check, the agent image variable, and the host-job warning), each checked against the code with file citations in the plan. Size S, risk low.

## Open issues
- One audit claim is partly wrong: the network setting is advisory for agent steps, but Docker does enforce no network for a worker's test step when network is false, and for a reviewer's aid step. The plan says to document that and to note the correction in the PR.
- The host-job warning names the GitHub App private key file path, not the key's contents; the page should say so precisely.
