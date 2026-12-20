---
role: engineer
status: done
attempt: 1
---
Adds an optional exclude list to scanner roles in the configuration, with validation, passes it to executable scanners through an environment variable, and makes the cve scan script and merge.jq use it in place of their built-in lists. Size L, risk medium because a wrong exclusion would hide vulnerabilities and the scanner contract changes.

## Open issues
- The variable is named SCAN_EXCLUDE rather than the example name in the issue, because the executor environment policy refuses every name starting with ARD_.
- An LLM scanner with exclude set is a config error, since the LLM engine cannot apply it. A maintainer should confirm.
- Only the cve scanner is wired; lts, lint, missing-tests and trufflehog do not read the variable.
- Issue 1234 also edits the cve scan script, its test file and docs/proposal.md, so the two changes may conflict.
- A maintainer must set exclude on scanners/cve and copy the updated script into .ard/scanners/cve after merge; agents may not.
