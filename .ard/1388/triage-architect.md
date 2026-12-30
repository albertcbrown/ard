---
role: architect
status: done
attempt: 1
---
Makes the operator a service attached to the command center, outside the label stages, pool and job table, with one resumed claude run per turn, a confined host or Docker sandbox, a redacted event feed and its own usage table counted in the daily cap. The section fixes the host layout, config keys, focus key, wake rules and build order, names the affected modules, and says no ADR is needed.

## Open issues
- Size: this is very large for one pull request, and ard opens one per issue. Consider splitting it into four chained issues (dock, feed, agent, starter tree) before the worker starts; otherwise the design has the worker deliver all four together.
- Security: host mode relies on the claude CLI's restricted mode to deny reads of the App private key and gh credentials. The integration tests for that are not part of `make test`, so someone should run them before merge and on each CLI version bump.
- After merge, a maintainer adds `.ard/agents/main/` to this repository and `.ard/agents/` to its protected paths; agents cannot do either.
- Choices to confirm: focus key `:`; a global pause stops automatic wakes but not typed questions; no operator on headless or Kubernetes serve; state lives under the per-repository state directory rather than the path the issue names; no request-file directory until v2.
- The command center key, help and view files overlap with the open #1378, so whichever lands second needs a rebase.
