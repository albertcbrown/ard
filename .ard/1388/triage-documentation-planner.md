---
role: documentation-planner
status: done
attempt: 1
---
Lists the docs to change for the operator pane: the command center, keys, configuration, security, operations and troubleshooting pages, smaller edits on three other site pages, the proposal, the layout file and the README. Each pull request documents only what it ships.

## Open issues
- On the host, keeping the operator from reading the private key depends on the claude CLI's restricted mode. The security page should say so, and should be corrected if the integration tests show otherwise.
- Existing repositories do not get `.ard/agents/` in their protected paths automatically, as far as the design states, so the configuration page tells owners to add it by hand.
