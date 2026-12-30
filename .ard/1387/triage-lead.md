---
role: lead
status: needs-human
attempt: 1
---
A history scanner flagged what may be a leaked URI credential in an old issue's plan file. No agent can make the fix, because the fix is to rotate or revoke the credential at the provider. Also, this issue looks like a duplicate of three other open issues for the same file, so I am not routing it.

## Routing
None.

## Open issues
- A maintainer must rotate or revoke the credential at its provider, or decide that the match is a false positive. Agents hold no provider access, and if a triage or worker agent ran here it would read the file that may hold the value.
- This issue looks like a duplicate of #1384, #1385 and #1386, which have the same title and name the same file. Close the extra issues by hand. The scanner stops running at 5 open issues.
- If the match is a false positive, the fingerprint goes in the allow list, or the path goes in the exclude-paths list, under .ard/scanners/trufflehog-history/. That takes a reviewed pull request made by a person, because agents may not change .ard/scanners/.
- Removing the value from git history is a separate decision for a maintainer.
