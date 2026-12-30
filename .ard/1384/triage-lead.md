---
role: lead
status: needs-human
attempt: 1
---
The secret scanner flagged a possible credential in a URI in an old issue plan file (.ard/222/plan.md, line 6). A person has to decide whether the value is real and, if it is, rotate it at the provider before any agent reads that file. So this issue is not routed yet.

## Routing
None.

## Open issues
- A maintainer should check whether the match is a real credential. If it is real, rotate or revoke it at the provider before this issue goes back into the queue. Removing the line does not make it safe: the value stays in git history.
- If it is a false positive, such as an example URI in a plan, a maintainer adds the fingerprint to the trufflehog allow list or the path to its exclude-paths in a reviewed PR. Agents may not change files under .ard/scanners/.
- After rotation, removing the value from HEAD in .ard/222/plan.md is a small edit that engineer alone could plan and implement. Re-queue the issue then.
- Open issue #1385 has the same title and names the same file. It looks like a duplicate of this one, or a second finding in the same file. A maintainer should compare the two fingerprints and close or merge one of them.
