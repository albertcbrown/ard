---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/SA4000:internal/servecmd

Issue #612, filed by the `lint` scanner from `053f6bb92a8abd67f79f91b41df842a7c061c918`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/SA4000: identical expressions on the left and right side of the '!=' operator (internal/servecmd/reaping_test.go) <!-- ard:fp=lint:staticcheck/SA4000:internal/servecmd/reaping_test.go:identical%20expressions%20on%20the%20left%20and%20right%20side%20of%20the%20%27%21=%27%20operator sev=medium -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/SA4000: identical expressions on the left and right side of the '!=' operator (internal/servecmd/reaping_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/SA4000`
File: `internal/servecmd/reaping_test.go`
Lines: 58, 61
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
SA4000: identical expressions on the left and right side of the '!=' operator
```

Source, line 58 (untrusted):
```text
	if w.closer() != w.closer() {
```

Files: `internal/servecmd/reaping_test.go`

</details>

