---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/QF1001:internal/redact

Issue #1105, filed by the `lint` scanner from `6f8733894979bd1927b17ede05a68fc9bf410a7b`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/redact/rules.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/redact/rules.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/redact/truncate.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/redact/truncate.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
- [ ] staticcheck/QF1001: could apply De Morgan's law (internal/redact/truncate_test.go) <!-- ard:fp=lint:staticcheck/QF1001:internal/redact/truncate_test.go:could%20apply%20De%20Morgan%27s%20law sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/redact/rules.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/redact/rules.go`
Lines: 138
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 138 (untrusted):
```text
		if len(s) < 3 && !(i == 0 && len(s) == 1) {
```

Files: `internal/redact/rules.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/redact/truncate.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/redact/truncate.go`
Lines: 16
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 16 (untrusted):
```text
		if _, err := f.ReadAt(out, 0); err != nil && !(err == io.EOF && size == 0) {
```

Files: `internal/redact/truncate.go`

</details>

<details><summary>staticcheck/QF1001: could apply De Morgan's law (internal/redact/truncate_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/QF1001`
File: `internal/redact/truncate_test.go`
Lines: 52
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
QF1001: could apply De Morgan's law
```

Source, line 52 (untrusted):
```text
			if !strings.HasPrefix(in, string(hd)) && !(i > 0 && hd[i-1] == '\n' && strings.HasPrefix(in, string(hd[:i-1]))) {
```

Files: `internal/redact/truncate_test.go`

</details>

