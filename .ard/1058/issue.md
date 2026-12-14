---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/scanner

Issue #1058, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/scanner/engine_agent.go) <!-- ard:fp=lint:errcheck:internal/scanner/engine_agent.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/scanner/engine_agent.go) <!-- ard:fp=lint:errcheck:internal/scanner/engine_agent.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/scanner/engine_agent.go) <!-- ard:fp=lint:errcheck:internal/scanner/engine_agent.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/scanner/engine_exec.go) <!-- ard:fp=lint:errcheck:internal/scanner/engine_exec.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'db.Close' is not checked (internal/scanner/harness_test.go) <!-- ard:fp=lint:errcheck:internal/scanner/harness_test.go:Error%20return%20value%20of%20%60db.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/scanner/logredact.go) <!-- ard:fp=lint:errcheck:internal/scanner/logredact.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.reg.Close' is not checked (internal/scanner/loop_test.go) <!-- ard:fp=lint:errcheck:internal/scanner/loop_test.go:Error%20return%20value%20of%20%60f.reg.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'dry.Close' is not checked (internal/scanner/pipeline_test.go) <!-- ard:fp=lint:errcheck:internal/scanner/pipeline_test.go:Error%20return%20value%20of%20%60dry.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/scanner/engine_agent.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/engine_agent.go`
Lines: 264
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 264 (untrusted):
```text
	defer f.Close()
```

Files: `internal/scanner/engine_agent.go`

</details>

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/scanner/engine_agent.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/engine_agent.go`
Lines: 167
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 167 (untrusted):
```text
	defer rc.Close()
```

Files: `internal/scanner/engine_agent.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/scanner/engine_agent.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/engine_agent.go`
Lines: 250, 295
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 250 (untrusted):
```text
	defer root.Close()
```

Files: `internal/scanner/engine_agent.go`

</details>

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/scanner/engine_exec.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/engine_exec.go`
Lines: 135
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 135 (untrusted):
```text
			defer rc.Close()
```

Files: `internal/scanner/engine_exec.go`

</details>

<details><summary>errcheck: Error return value of 'db.Close' is not checked (internal/scanner/harness_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/harness_test.go`
Lines: 147
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `db.Close` is not checked
```

Source, line 147 (untrusted):
```text
	t.Cleanup(func() { db.Close() })
```

Files: `internal/scanner/harness_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/scanner/logredact.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/logredact.go`
Lines: 78
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 78 (untrusted):
```text
			os.Remove(tmp)
```

Files: `internal/scanner/logredact.go`

</details>

<details><summary>errcheck: Error return value of 'f.reg.Close' is not checked (internal/scanner/loop_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/loop_test.go`
Lines: 68
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.reg.Close` is not checked
```

Source, line 68 (untrusted):
```text
	t.Cleanup(func() { f.reg.Close() })
```

Files: `internal/scanner/loop_test.go`

</details>

<details><summary>errcheck: Error return value of 'dry.Close' is not checked (internal/scanner/pipeline_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/scanner/pipeline_test.go`
Lines: 644, 738
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `dry.Close` is not checked
```

Source, line 644 (untrusted):
```text
	defer dry.Close()
```

Files: `internal/scanner/pipeline_test.go`

</details>

