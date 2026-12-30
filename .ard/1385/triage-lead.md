---
role: lead
status: needs-human
attempt: 1
---
The secret scanner flagged a value in the plan file for issue 222 that looks like a credential in a URI. A person has to rotate or revoke it, or rule it a false positive, before any agent works on it. Another open issue, #1384, has the same title and file, so this may be a duplicate.

## Routing
None.

## Open issues
- Rotate or revoke the credential at its provider first. Removing it from HEAD does not revoke it, because the value stays in git history. Until it is rotated, no triage role or worker should be sent here, since they would read the file that contains it. I did not open that file.
- If the value is not a real secret (a placeholder or example URI, for instance), a maintainer can add the fingerprint to the trufflehog allow list, or the path to its exclude list, in a reviewed PR. Agents may not change files under the scanner directory.
- #1384 has the same title and names the same file. Check whether the two report the same finding. If they do, close one as a duplicate. If they report different values in the same file, deal with both together.
- Once the credential is rotated, removing the line from the plan file for issue 222 is a small change. Re-queue this issue for triage then, and it will go to the engineer.
