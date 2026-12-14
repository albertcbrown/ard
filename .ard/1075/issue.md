---
role: lint
status: done
attempt: 1
---
# lint: findings in nolint:internal/state

Issue #1075, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] nolint: defer tx.Rollback() //nolint:errcheck (internal/state/jobs.go) <!-- ard:fp=lint:nolint:internal/state/jobs.go:defer%20tx.Rollback%28%29%20//nolint:errcheck sev=low -->
- [ ] nolint: defer tx.Rollback() //nolint:errcheck (internal/state/usage.go) <!-- ard:fp=lint:nolint:internal/state/usage.go:defer%20tx.Rollback%28%29%20//nolint:errcheck sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>nolint: defer tx.Rollback() //nolint:errcheck (internal/state/jobs.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/state/jobs.go`
Lines: 177, 396, 490, 591, 675

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
defer tx.Rollback() //nolint:errcheck
```

Files: `internal/state/jobs.go`

</details>

<details><summary>nolint: defer tx.Rollback() //nolint:errcheck (internal/state/usage.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/state/usage.go`
Lines: 83

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
defer tx.Rollback() //nolint:errcheck
```

Files: `internal/state/usage.go`

</details>

