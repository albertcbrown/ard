---
role: lint
status: done
attempt: 1
---
# lint: findings in nolint:internal/effects

Issue #1072, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] nolint: "crypto/sha1" //nolint:gosec // identifier hash, not security (internal/effects/dryrun.go) <!-- ard:fp=lint:nolint:internal/effects/dryrun.go:%22crypto/sha1%22%20//nolint:gosec%20//%20identifier%20hash,%20not%20security sev=low -->
- [ ] nolint: h := sha1.New() //nolint:gosec (internal/effects/dryrun.go) <!-- ard:fp=lint:nolint:internal/effects/dryrun.go:h%20:=%20sha1.New%28%29%20//nolint:gosec sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>nolint: "crypto/sha1" //nolint:gosec // identifier hash, not security (internal/effects/dryrun.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/effects/dryrun.go`
Lines: 5

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
"crypto/sha1" //nolint:gosec // identifier hash, not security
```

Files: `internal/effects/dryrun.go`

</details>

<details><summary>nolint: h := sha1.New() //nolint:gosec (internal/effects/dryrun.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/effects/dryrun.go`
Lines: 273

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
h := sha1.New() //nolint:gosec
```

Files: `internal/effects/dryrun.go`

</details>

