---
role: lead
status: needs-human
attempt: 1
---
This is a secret-scanner finding of a possible credential in git history, and a person must act on it first: rotate the credential, or record it as a false positive. Neither is something an agent can do. The only repository change that would close it is an edit under .ard/scanners/trufflehog-history/, and agents may not change that directory.

## Routing
None.

## Open issues
- A maintainer should decide whether the value is a real credential. Two of the three history locations are test files (internal/initcmd/initcmd_test.go and internal/labels/labelsync/cmd_test.go), which suggests a test fixture URI, but ard has not verified this.
- If it is real: rotate or revoke it at the provider, then close this issue by hand. Rewriting history is a separate maintainer decision.
- If it is a false positive: add fingerprint trufflehog:6b2d2d207f4f81e2 to the scanner's allow file, or add a path pattern to its exclude-paths file, in a human-reviewed pull request. Agents may not edit .ard/scanners/.
- Open issues 1384, 1385 and 1387 have the same title and may be the same or related findings. Handle them together, and close any duplicates.
- The scanner's own guidance says not to send this issue to agents before the credential is rotated, because triage and worker agents would read the file that holds it.
