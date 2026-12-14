---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/github/fake

Issue #1005, filed by the `lint` scanner from `2f9711c050a14933a3a044080a008fbf86a12bad`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/github/fake/fake.go) <!-- ard:fp=lint:errcheck:internal/github/fake/fake.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/github/fake/fake.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/fake/fake.go`
Lines: 850, 885
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 850 (untrusted):
```text
		fmt.Fprintf(h, "%d|%s|%d|%t|%v|%s\n", pr.Number, pr.HeadSHA, it.issue.UpdatedAt.UnixNano(), pr.Draft, pr.Labels, pr.Title)
```

Files: `internal/github/fake/fake.go`

</details>

