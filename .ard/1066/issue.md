---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/tarball

Issue #1066, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/tarball/pack.go) <!-- ard:fp=lint:errcheck:internal/tarball/pack.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value is not checked (internal/tarball/pack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/pack_test.go:Error%20return%20value%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/tarball/pack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/pack_test.go:Error%20return%20value%20of%20%60filepath.WalkDir%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Chmod' is not checked (internal/tarball/pack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/pack_test.go:Error%20return%20value%20of%20%60os.Chmod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/tarball/pack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/pack_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.Symlink' is not checked (internal/tarball/pack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/pack_test.go:Error%20return%20value%20of%20%60os.Symlink%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/tarball/unpack.go) <!-- ard:fp=lint:errcheck:internal/tarball/unpack.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'gz.Close' is not checked (internal/tarball/unpack.go) <!-- ard:fp=lint:errcheck:internal/tarball/unpack.go:Error%20return%20value%20of%20%60gz.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'root.Close' is not checked (internal/tarball/unpack.go) <!-- ard:fp=lint:errcheck:internal/tarball/unpack.go:Error%20return%20value%20of%20%60root.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'gz.Close' is not checked (internal/tarball/unpack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/unpack_test.go:Error%20return%20value%20of%20%60gz.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'gz.Write' is not checked (internal/tarball/unpack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/unpack_test.go:Error%20return%20value%20of%20%60gz.Write%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/tarball/unpack_test.go) <!-- ard:fp=lint:errcheck:internal/tarball/unpack_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/tarball/pack.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/pack.go`
Lines: 169
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 169 (untrusted):
```text
	defer f.Close()
```

Files: `internal/tarball/pack.go`

</details>

<details><summary>errcheck: Error return value is not checked (internal/tarball/pack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/pack_test.go`
Lines: 88
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value is not checked
```

Source, line 88 (untrusted):
```text
	Pack(&again, []Root{{Name: "work", Dir: src}})
```

Files: `internal/tarball/pack_test.go`

</details>

<details><summary>errcheck: Error return value of 'filepath.WalkDir' is not checked (internal/tarball/pack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/pack_test.go`
Lines: 51
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `filepath.WalkDir` is not checked
```

Source, line 51 (untrusted):
```text
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
```

Files: `internal/tarball/pack_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Chmod' is not checked (internal/tarball/pack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/pack_test.go`
Lines: 25
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Chmod` is not checked
```

Source, line 25 (untrusted):
```text
	os.Chmod(p, mode)
```

Files: `internal/tarball/pack_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/tarball/pack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/pack_test.go`
Lines: 75
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 75 (untrusted):
```text
	os.MkdirAll(filepath.Join(src, "empty"), 0o755)
```

Files: `internal/tarball/pack_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.Symlink' is not checked (internal/tarball/pack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/pack_test.go`
Lines: 76, 77, 152
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Symlink` is not checked
```

Source, line 76 (untrusted):
```text
	os.Symlink("a/b/file", filepath.Join(src, "rel"))
```

Files: `internal/tarball/pack_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/tarball/unpack.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/unpack.go`
Lines: 246, 250
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 246 (untrusted):
```text
		f.Close()
```

Files: `internal/tarball/unpack.go`

</details>

<details><summary>errcheck: Error return value of 'gz.Close' is not checked (internal/tarball/unpack.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/unpack.go`
Lines: 111
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `gz.Close` is not checked
```

Source, line 111 (untrusted):
```text
	defer gz.Close()
```

Files: `internal/tarball/unpack.go`

</details>

<details><summary>errcheck: Error return value of 'root.Close' is not checked (internal/tarball/unpack.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/unpack.go`
Lines: 104
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `root.Close` is not checked
```

Source, line 104 (untrusted):
```text
	defer root.Close()
```

Files: `internal/tarball/unpack.go`

</details>

<details><summary>errcheck: Error return value of 'gz.Close' is not checked (internal/tarball/unpack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/unpack_test.go`
Lines: 266
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `gz.Close` is not checked
```

Source, line 266 (untrusted):
```text
		gz.Close()
```

Files: `internal/tarball/unpack_test.go`

</details>

<details><summary>errcheck: Error return value of 'gz.Write' is not checked (internal/tarball/unpack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/unpack_test.go`
Lines: 265
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `gz.Write` is not checked
```

Source, line 265 (untrusted):
```text
		gz.Write(data)
```

Files: `internal/tarball/unpack_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/tarball/unpack_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/tarball/unpack_test.go`
Lines: 198, 207
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 198 (untrusted):
```text
	os.WriteFile(filepath.Join(dest, "old"), nil, 0o644)
```

Files: `internal/tarball/unpack_test.go`

</details>

