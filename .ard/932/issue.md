---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/workspace

Issue #932, filed by the `lint` scanner from `821745b4a32ffc0900f90340f5ccbb45708ccf40`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/executor/workspace/fs.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/fs.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r.Close' is not checked (internal/executor/workspace/populate.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/populate.go:Error%20return%20value%20of%20%60r.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Mkdir' is not checked (internal/executor/workspace/populate_test.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/populate_test.go:Error%20return%20value%20of%20%60os.Mkdir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value is not checked (internal/executor/workspace/prepare.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/executor/workspace/prepare.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/executor/workspace/prepare.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'w.git.WorktreePrune' is not checked (internal/executor/workspace/prepare.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare.go:Error%20return%20value%20of%20%60w.git.WorktreePrune%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/workspace/prepare_test.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/executor/workspace/prepare_test.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare_test.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/workspace/prepare_test.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/prepare_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value is not checked (internal/executor/workspace/remove.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/remove.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/executor/workspace/remove.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/remove.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/workspace/sidecar_test.go) <!-- ard:fp=lint:errcheck:internal/executor/workspace/sidecar_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/executor/workspace/fs.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/fs.go`
Lines: 34, 38
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 34 (untrusted):
```text
			os.Chmod(root, st.Mode().Perm()|0o200)
```

Files: `internal/executor/workspace/fs.go`

</details>

<details><summary>errcheck: Error return value of 'r.Close' is not checked (internal/executor/workspace/populate.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/populate.go`
Lines: 50, 102
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r.Close` is not checked
```

Source, line 50 (untrusted):
```text
		defer r.Close()
```

Files: `internal/executor/workspace/populate.go`

</details>

<details><summary>errcheck: Error return value of 'os.Mkdir' is not checked (internal/executor/workspace/populate_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/populate_test.go`
Lines: 117
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Mkdir` is not checked
```

Source, line 117 (untrusted):
```text
		os.Mkdir(filepath.Join(tree, "d"), 0o755)
```

Files: `internal/executor/workspace/populate_test.go`

</details>

<details><summary>errcheck: Error return value is not checked (internal/executor/workspace/prepare.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare.go`
Lines: 61, 65
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 61 (untrusted):
```text
			RemoveAllWritable(wt)
```

Files: `internal/executor/workspace/prepare.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/executor/workspace/prepare.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare.go`
Lines: 112
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 112 (untrusted):
```text
		f.Close()
```

Files: `internal/executor/workspace/prepare.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/executor/workspace/prepare.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare.go`
Lines: 129
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 129 (untrusted):
```text
			os.Remove(p)
```

Files: `internal/executor/workspace/prepare.go`

</details>

<details><summary>errcheck: Error return value of 'w.git.WorktreePrune' is not checked (internal/executor/workspace/prepare.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare.go`
Lines: 62
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `w.git.WorktreePrune` is not checked
```

Source, line 62 (untrusted):
```text
			w.git.WorktreePrune(context.WithoutCancel(ctx), j.RepoDir)
```

Files: `internal/executor/workspace/prepare.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/workspace/prepare_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare_test.go`
Lines: 72
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 72 (untrusted):
```text
	os.MkdirAll(filepath.Dir(logDir), 0o755)
```

Files: `internal/executor/workspace/prepare_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/executor/workspace/prepare_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare_test.go`
Lines: 27
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 27 (untrusted):
```text
	os.RemoveAll(dir)
```

Files: `internal/executor/workspace/prepare_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/workspace/prepare_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/prepare_test.go`
Lines: 73
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 73 (untrusted):
```text
	os.WriteFile(logDir, []byte("file"), 0o644)
```

Files: `internal/executor/workspace/prepare_test.go`

</details>

<details><summary>errcheck: Error return value is not checked (internal/executor/workspace/remove.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/remove.go`
Lines: 31
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 31 (untrusted):
```text
			RemoveAllWritable(h.Worktree)
```

Files: `internal/executor/workspace/remove.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/executor/workspace/remove.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/remove.go`
Lines: 68
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 68 (untrusted):
```text
		os.Remove(dirs[i]) // fails harmlessly when not empty
```

Files: `internal/executor/workspace/remove.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/workspace/sidecar_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/workspace/sidecar_test.go`
Lines: 38
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 38 (untrusted):
```text
	os.WriteFile(marker, nil, 0o644)
```

Files: `internal/executor/workspace/sidecar_test.go`

</details>

