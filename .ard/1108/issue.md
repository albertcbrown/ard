---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1001:internal/ui

Issue #1108, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/ui/dashboard_jobs.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/ui/dashboard_jobs.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/ui/detail_layout_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/ui/detail_layout_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/ui/header.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/ui/header.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/ui/logmarks_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/ui/logmarks_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/ui/masterdetail.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/ui/masterdetail.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/ui/stages_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/ui/stages_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/ui/dashboard_jobs.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/ui/dashboard_jobs.go`
Lines: 58
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 58 (untrusted):
```text
		if !(ps[0].Any || ps[1].Any || ps[2].Any || ps[3].Any) {
```

Files: `internal/ui/dashboard_jobs.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/ui/detail_layout_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/ui/detail_layout_test.go`
Lines: 114
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 114 (untrusted):
```text
	if !(i1 > 0 && i1 < i2 && i2 < i3) {
```

Files: `internal/ui/detail_layout_test.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/ui/header.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/ui/header.go`
Lines: 180
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 180 (untrusted):
```text
			if ard && !(f == 0 && w >= hdrArdMin) {
```

Files: `internal/ui/header.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/ui/logmarks_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/ui/logmarks_test.go`
Lines: 64
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 64 (untrusted):
```text
	if !(i < j && j < k) {
```

Files: `internal/ui/logmarks_test.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/ui/masterdetail.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/ui/masterdetail.go`
Lines: 75
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 75 (untrusted):
```text
			return !(strings.Contains(v, "UTF-8") || strings.Contains(v, "UTF8"))
```

Files: `internal/ui/masterdetail.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/ui/stages_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/ui/stages_test.go`
Lines: 635
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 635 (untrusted):
```text
		if y < 0 || s < 0 || tr < 0 || !(y < s && s < tr) {
```

Files: `internal/ui/stages_test.go`

</details>

