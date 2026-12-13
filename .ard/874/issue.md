---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/kube

Issue #874, filed by the `lint` scanner from `601a5f30d78f0b69a969f5a5c99cac864119f6c6`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'os.Remove' is not checked (internal/executor/kube/result.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/result.go:Error%20return%20value%20of%20%60os.Remove%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.o.Client.DeletePod' is not checked (internal/executor/kube/roleimage.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage.go:Error%20return%20value%20of%20%60e.o.Client.DeletePod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.o.Client.DeleteSecret' is not checked (internal/executor/kube/roleimage.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage.go:Error%20return%20value%20of%20%60e.o.Client.DeleteSecret%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/executor/kube/roleimage.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/roleimage.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/executor/kube/roleimage.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.SetContainer' is not checked (internal/executor/kube/roleimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage_test.go:Error%20return%20value%20of%20%60e.fake.SetContainer%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.SetPhase' is not checked (internal/executor/kube/roleimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage_test.go:Error%20return%20value%20of%20%60e.fake.SetPhase%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/kube/roleimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage_test.go:Error%20return%20value%20of%20%60os.MkdirAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/kube/roleimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'w.Write' is not checked (internal/executor/kube/roleimage_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/roleimage_test.go:Error%20return%20value%20of%20%60w.Write%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.revoke' is not checked (internal/executor/kube/watch.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/watch.go:Error%20return%20value%20of%20%60e.revoke%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'in.Close' is not checked (internal/executor/kube/watch.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/watch.go:Error%20return%20value%20of%20%60in.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'io.Copy' is not checked (internal/executor/kube/watch.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/watch.go:Error%20return%20value%20of%20%60io.Copy%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.RemoveAll' is not checked (internal/executor/kube/watch.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/watch.go:Error%20return%20value%20of%20%60os.RemoveAll%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/executor/kube/watch.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/watch.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'os.Remove' is not checked (internal/executor/kube/result.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/result.go`
Lines: 52, 59, 62
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.Remove` is not checked
```

Source, line 52 (untrusted):
```text
	os.Remove(tmp)
```

Files: `internal/executor/kube/result.go`

</details>

<details><summary>errcheck: Error return value of 'e.o.Client.DeletePod' is not checked (internal/executor/kube/roleimage.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage.go`
Lines: 354
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.o.Client.DeletePod` is not checked
```

Source, line 354 (untrusted):
```text
		e.o.Client.DeletePod(cctx, ri.Namespace, name, 0)
```

Files: `internal/executor/kube/roleimage.go`

</details>

<details><summary>errcheck: Error return value of 'e.o.Client.DeleteSecret' is not checked (internal/executor/kube/roleimage.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage.go`
Lines: 355
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.o.Client.DeleteSecret` is not checked
```

Source, line 355 (untrusted):
```text
		e.o.Client.DeleteSecret(cctx, ri.Namespace, name)
```

Files: `internal/executor/kube/roleimage.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/executor/kube/roleimage.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage.go`
Lines: 145
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 145 (untrusted):
```text
	fmt.Fprintf(h, "base %s\n", base)
```

Files: `internal/executor/kube/roleimage.go`

</details>

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/roleimage.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage.go`
Lines: 442
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 442 (untrusted):
```text
	defer rc.Close()
```

Files: `internal/executor/kube/roleimage.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/executor/kube/roleimage.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage.go`
Lines: 262, 268, 271, 280
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 262 (untrusted):
```text
		resp.Body.Close()
```

Files: `internal/executor/kube/roleimage.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.SetContainer' is not checked (internal/executor/kube/roleimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage_test.go`
Lines: 139
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.SetContainer` is not checked
```

Source, line 139 (untrusted):
```text
	e.fake.SetContainer(bns, name, "buildkit", api.ContainerState{Terminated: &api.StateTerminated{ExitCode: code, Message: msg}})
```

Files: `internal/executor/kube/roleimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.SetPhase' is not checked (internal/executor/kube/roleimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage_test.go`
Lines: 141
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.SetPhase` is not checked
```

Source, line 141 (untrusted):
```text
	e.fake.SetPhase(bns, name, phase)
```

Files: `internal/executor/kube/roleimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.MkdirAll' is not checked (internal/executor/kube/roleimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage_test.go`
Lines: 444
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.MkdirAll` is not checked
```

Source, line 444 (untrusted):
```text
	os.MkdirAll(role, 0o755)
```

Files: `internal/executor/kube/roleimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/kube/roleimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage_test.go`
Lines: 445, 449
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 445 (untrusted):
```text
	os.WriteFile(filepath.Join(role, "Dockerfile"), []byte("FROM scratch\n"), 0o644)
```

Files: `internal/executor/kube/roleimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'w.Write' is not checked (internal/executor/kube/roleimage_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/roleimage_test.go`
Lines: 81
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `w.Write` is not checked
```

Source, line 81 (untrusted):
```text
		w.Write([]byte(`{"token":"anon"}`))
```

Files: `internal/executor/kube/roleimage_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.revoke' is not checked (internal/executor/kube/watch.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/watch.go`
Lines: 102, 110, 115, 136, 142, 149
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.revoke` is not checked
```

Source, line 102 (untrusted):
```text
		e.revoke(ctx, lj)
```

Files: `internal/executor/kube/watch.go`

</details>

<details><summary>errcheck: Error return value of 'in.Close' is not checked (internal/executor/kube/watch.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/watch.go`
Lines: 256
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `in.Close` is not checked
```

Source, line 256 (untrusted):
```text
	defer in.Close()
```

Files: `internal/executor/kube/watch.go`

</details>

<details><summary>errcheck: Error return value of 'io.Copy' is not checked (internal/executor/kube/watch.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/watch.go`
Lines: 197
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `io.Copy` is not checked
```

Source, line 197 (untrusted):
```text
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
```

Files: `internal/executor/kube/watch.go`

</details>

<details><summary>errcheck: Error return value of 'os.RemoveAll' is not checked (internal/executor/kube/watch.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/watch.go`
Lines: 181, 203, 209
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.RemoveAll` is not checked
```

Source, line 181 (untrusted):
```text
	os.RemoveAll(res)
```

Files: `internal/executor/kube/watch.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/executor/kube/watch.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/watch.go`
Lines: 195
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 195 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/executor/kube/watch.go`

</details>

