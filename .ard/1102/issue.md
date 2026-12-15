---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1001:internal/closeout

Issue #1102, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/closeout/plan_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/closeout/plan_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/closeout/rolefile.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/closeout/rolefile.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/closeout/plan_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/closeout/plan_test.go`
Lines: 149, 152, 159
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 149 (untrusted):
```text
			if !reflect.DeepEqual(gn, tc.now) && !(len(gn) == 0 && len(tc.now) == 0) {
```

Files: `internal/closeout/plan_test.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/closeout/rolefile.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/closeout/rolefile.go`
Lines: 365, 368, 374, 520, 620
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 365 (untrusted):
```text
	if len(rf.Inputs) > 0 && !(j.Stage == StageTriage && j.Role == "engineer") {
```

Files: `internal/closeout/rolefile.go`

</details>

