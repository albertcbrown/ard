---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/local

Issue #916, filed by the `lint` scanner from `75bca37107119069a00627aa920e49a2184f9fc7`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/agentimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/agentimage_test.go:Error%20return%20value%20of%20%60f.l.Cleanup%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/local/agentimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/agentimage_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/configdir_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/configdir_test.go:Error%20return%20value%20of%20%60f.l.Cleanup%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Mkdir' is not checked (internal/executor/local/configdir_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/configdir_test.go:Error%20return%20value%20of%20%60os.Mkdir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/executor/local/configdir_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/configdir_test.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/executor/local/configdir_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/configdir_test.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/executor/local/docker.go) <!-- ard:fp=lint:errcheck:internal/executor/local/docker.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Write' is not checked (internal/executor/local/docker.go) <!-- ard:fp=lint:errcheck:internal/executor/local/docker.go:Error%20return%20value%20of%20%60f.Write%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/executor/local/docker.go) <!-- ard:fp=lint:errcheck:internal/executor/local/docker.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'l.docker' is not checked (internal/executor/local/docker.go) <!-- ard:fp=lint:errcheck:internal/executor/local/docker.go:Error%20return%20value%20of%20%60l.docker%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/hostwarn_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/hostwarn_test.go:Error%20return%20value%20of%20%60f.l.Cleanup%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/executor/local/local.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60f.l.Cleanup%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Chtimes' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60os.Chtimes%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Symlink' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60os.Symlink%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'r.Close' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60r.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'second.Cleanup' is not checked (internal/executor/local/local_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/local_test.go:Error%20return%20value%20of%20%60second.Cleanup%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/executor/local/misc_test.go) <!-- ard:fp=lint:errcheck:internal/executor/local/misc_test.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/agentimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/agentimage_test.go`
Lines: 66, 90, 111, 138, 153
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.l.Cleanup` is not checked
```

Source, line 66 (untrusted):
```text
	defer f.l.Cleanup(context.Background(), h, executor.CleanupOptions{})
```

Files: `internal/executor/local/agentimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/local/agentimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/agentimage_test.go`
Lines: 83, 104, 179
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 83 (untrusted):
```text
	os.WriteFile(filepath.Join(f.roleDir, "Dockerfile"), []byte("FROM scratch\n"), 0o644)
```

Files: `internal/executor/local/agentimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/configdir_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/configdir_test.go`
Lines: 26, 211, 255
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.l.Cleanup` is not checked
```

Source, line 26 (untrusted):
```text
	defer f.l.Cleanup(context.Background(), h, executor.CleanupOptions{})
```

Files: `internal/executor/local/configdir_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Mkdir' is not checked (internal/executor/local/configdir_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/configdir_test.go`
Lines: 135
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Mkdir` is not checked
```

Source, line 135 (untrusted):
```text
			os.Mkdir(filepath.Join(real, ".claude"), 0o700)
```

Files: `internal/executor/local/configdir_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/executor/local/configdir_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/configdir_test.go`
Lines: 131
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 131 (untrusted):
```text
			os.RemoveAll(h.Home)
```

Files: `internal/executor/local/configdir_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/executor/local/configdir_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/configdir_test.go`
Lines: 140
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 140 (untrusted):
```text
			os.Remove(p)
```

Files: `internal/executor/local/configdir_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/executor/local/docker.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/docker.go`
Lines: 133, 156
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 133 (untrusted):
```text
		f.Close()
```

Files: `internal/executor/local/docker.go`

</details>

<details><summary>errcheck: Error return value of 'f.Write' is not checked (internal/executor/local/docker.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/docker.go`
Lines: 132, 155
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Write` is not checked
```

Source, line 132 (untrusted):
```text
		f.Write(out)
```

Files: `internal/executor/local/docker.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/executor/local/docker.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/docker.go`
Lines: 49
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 49 (untrusted):
```text
		fmt.Fprintf(h, "%s\x00%o\x00%d\x00", filepath.ToSlash(rel), st.Mode().Perm(), len(b))
```

Files: `internal/executor/local/docker.go`

</details>

<details><summary>errcheck: Error return value of 'l.docker' is not checked (internal/executor/local/docker.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/docker.go`
Lines: 167
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `l.docker` is not checked
```

Source, line 167 (untrusted):
```text
	l.docker(ctx, "kill", "--signal", sig, h.Container)
```

Files: `internal/executor/local/docker.go`

</details>

<details><summary>errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/hostwarn_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/hostwarn_test.go`
Lines: 144
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.l.Cleanup` is not checked
```

Source, line 144 (untrusted):
```text
	t.Cleanup(func() { f.l.Cleanup(context.Background(), h, executor.CleanupOptions{}) })
```

Files: `internal/executor/local/hostwarn_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/executor/local/local.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local.go`
Lines: 239
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 239 (untrusted):
```text
	defer f.Close()
```

Files: `internal/executor/local/local.go`

</details>

<details><summary>errcheck: Error return value of 'f.l.Cleanup' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 93, 252, 270, 280, 328, 384, 466, 615, 724, 737, 829
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.l.Cleanup` is not checked
```

Source, line 93 (untrusted):
```text
	t.Cleanup(func() { f.l.Cleanup(context.Background(), h, executor.CleanupOptions{}) })
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Chtimes' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 417, 438
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chtimes` is not checked
```

Source, line 417 (untrusted):
```text
	os.Chtimes(h.LogPath, old, old)
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 456, 478
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 456 (untrusted):
```text
	os.MkdirAll(filepath.Join(f.repo, ".git/hooks"), 0o755)
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Symlink' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 479
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Symlink` is not checked
```

Source, line 479 (untrusted):
```text
	os.Symlink(target, filepath.Join(f.repo, ".ard/7/issue.md"))
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 58, 436, 454, 455
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 58 (untrusted):
```text
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("a\n"), 0o644)
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'r.Close' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 144
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `r.Close` is not checked
```

Source, line 144 (untrusted):
```text
	r.Close()
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'second.Cleanup' is not checked (internal/executor/local/local_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/local_test.go`
Lines: 317
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `second.Cleanup` is not checked
```

Source, line 317 (untrusted):
```text
	second.Cleanup(ctx, stale, executor.CleanupOptions{KeepWorktree: true})
```

Files: `internal/executor/local/local_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/executor/local/misc_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/local/misc_test.go`
Lines: 33
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 33 (untrusted):
```text
			defer f.Close()
```

Files: `internal/executor/local/misc_test.go`

</details>

