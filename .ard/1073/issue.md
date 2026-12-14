---
role: lint
status: done
attempt: 1
---
# lint: findings in nolint:internal/merger

Issue #1073, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] nolint: h.tick() //nolint:errcheck // the first tick only records the head (internal/merger/loop_test.go) <!-- ard:fp=lint:nolint:internal/merger/loop_test.go:h.tick%28%29%20//nolint:errcheck%20//%20the%20first%20tick%20only%20records%20the%20head sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>nolint: h.tick() //nolint:errcheck // the first tick only records the head (internal/merger/loop_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/merger/loop_test.go`
Lines: 156

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
h.tick() //nolint:errcheck // the first tick only records the head
```

Files: `internal/merger/loop_test.go`

</details>

