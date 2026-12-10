---
role: engineer
status: done
attempt: 1
---
Narrows the generic-assignment bare-identifier skip so short unquoted random keys (digit-laden or many-hump values) are flagged again, while code-like identifiers and the earlier false positives stay unflagged. This is option 1 from the plan.

## Changes
- internal/redact/rules.go: new `codeLike` helper (at most two digits, all trailing; at most four word segments split on `_` and camelCase humps; segments of three or more bytes, except a one-letter leading prefix). `codeRef` now skips a bare identifier under 32 bytes only if it is `codeLike`. Rule and `codeRef` comments state what is and is not skipped.
- internal/redact/scan_test.go: new true positives (unquoted `API_KEY=...`, `token: ...`, random values of 16, 31 and 32 bytes, a letters-only mixed-case value) and new non-findings (short Go identifiers, an interior-digit low-entropy value, a placeholder value).

## Testing
`make lint test` passes. Table cases added as above.

## Open issues
- I did not scan the existing logs under `.ard/*/logs/` for new findings, and I added no real log samples as test cases.
- Lowercase-only bare identifiers with no humps count as code-like, so a random all-lowercase value is only judged by the entropy check.
