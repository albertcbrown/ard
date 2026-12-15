---
role: lint
status: done
attempt: 1
---
# lint: findings in nolint:internal/state/scannerdb

Issue #1100, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] nolint: defer tx.Rollback() //nolint:errcheck (internal/state/scannerdb/findings.go) <!-- ard:fp=lint:nolint:internal/state/scannerdb/findings.go:defer%20tx.Rollback%28%29%20//nolint:errcheck sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>nolint: defer tx.Rollback() //nolint:errcheck (internal/state/scannerdb/findings.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/state/scannerdb/findings.go`
Lines: 229

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
defer tx.Rollback() //nolint:errcheck
```

Files: `internal/state/scannerdb/findings.go`

</details>

