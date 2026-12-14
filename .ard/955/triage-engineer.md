---
role: engineer
status: done
attempt: 1
---
Refreshed against main: the existing plan still holds. It adds five short entries to the operator security page (local config file, the network setting, fetched-input records with the checksum check, the agent image variable, and the host-job warning), each tied to code citations. Size S, risk low.

## Open issues
- One audit claim is partly wrong: the network setting is advisory for agent steps, but Docker does enforce no network for a worker's test step when network is false, and for a reviewer's aid step. The PR should say so.
- The host-job warning names the GitHub App private key file path, not its contents; the page should say so precisely.
