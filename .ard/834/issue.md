---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/effects

Issue #834, filed by the `lint` scanner from `7b392b3af345ed9f96099406d53bbbd968d5f7da`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/effects/approve_test.go) <!-- ard:fp=lint:errcheck:internal/effects/approve_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/effects/dryrun.go) <!-- ard:fp=lint:errcheck:internal/effects/dryrun.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'd.Close' is not checked (internal/effects/effects_test.go) <!-- ard:fp=lint:errcheck:internal/effects/effects_test.go:Error%20return%20value%20of%20%60d.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/effects/effects_test.go) <!-- ard:fp=lint:errcheck:internal/effects/effects_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.WriteString' is not checked (internal/effects/effects_test.go) <!-- ard:fp=lint:errcheck:internal/effects/effects_test.go:Error%20return%20value%20of%20%60f.WriteString%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/effects/effects_test.go) <!-- ard:fp=lint:errcheck:internal/effects/effects_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/effects/ledger.go) <!-- ard:fp=lint:errcheck:internal/effects/ledger.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/effects/approve_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/approve_test.go`
Lines: 98
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 98 (untrusted):
```text
	defer d.Close()
```

Files: `internal/effects/approve_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/effects/dryrun.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/dryrun.go`
Lines: 274
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 274 (untrusted):
```text
	fmt.Fprintf(h, "%s\x00%s\x00%s", op.Dir, op.Message, strings.Join(paths, "\x00"))
```

Files: `internal/effects/dryrun.go`

</details>

<details><summary>errcheck: Error return value of 'd.Close' is not checked (internal/effects/effects_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/effects_test.go`
Lines: 294, 299, 309, 320, 331, 358, 611
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `d.Close` is not checked
```

Source, line 294 (untrusted):
```text
		d.Close()
```

Files: `internal/effects/effects_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/effects/effects_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/effects_test.go`
Lines: 323
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 323 (untrusted):
```text
		f.Close()
```

Files: `internal/effects/effects_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.WriteString' is not checked (internal/effects/effects_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/effects_test.go`
Lines: 322
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.WriteString` is not checked
```

Source, line 322 (untrusted):
```text
		f.WriteString(`{"ts":"2026-01-01T00:00:00Z","op":"CreateIss`)
```

Files: `internal/effects/effects_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/effects/effects_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/effects_test.go`
Lines: 342, 514
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 342 (untrusted):
```text
		os.WriteFile(p, []byte(good+"\nnot json\n"+good+"\n"), 0o600)
```

Files: `internal/effects/effects_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/effects/ledger.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/effects/ledger.go`
Lines: 63, 68, 137
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 63 (untrusted):
```text
			f.Close()
```

Files: `internal/effects/ledger.go`

</details>

