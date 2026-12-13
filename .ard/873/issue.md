---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/kube

Issue #873, filed by the `lint` scanner from `601a5f30d78f0b69a969f5a5c99cac864119f6c6`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'e.fake.SetPodIP' is not checked (internal/executor/kube/helpers_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/helpers_test.go:Error%20return%20value%20of%20%60e.fake.SetPodIP%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'gz.Close' is not checked (internal/executor/kube/helpers_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/helpers_test.go:Error%20return%20value%20of%20%60gz.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'io.WriteString' is not checked (internal/executor/kube/helpers_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/helpers_test.go:Error%20return%20value%20of%20%60io.WriteString%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'tw.Close' is not checked (internal/executor/kube/helpers_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/helpers_test.go:Error%20return%20value%20of%20%60tw.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.o.Client.DeletePod' is not checked (internal/executor/kube/kube.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube.go:Error%20return%20value%20of%20%60e.o.Client.DeletePod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.o.Tokens.RevokeToken' is not checked (internal/executor/kube/kube.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube.go:Error%20return%20value%20of%20%60e.o.Tokens.RevokeToken%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.o.WS.Discard' is not checked (internal/executor/kube/kube.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube.go:Error%20return%20value%20of%20%60e.o.WS.Discard%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.ex.Cleanup' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.ex.Cleanup%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.CreatePod' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.CreatePod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.DeletePod' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.DeletePod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.Evict' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.Evict%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.Mutate' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.Mutate%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.SetContainer' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.SetContainer%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.SetInitContainer' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.SetInitContainer%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.fake.SetPhase' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60e.fake.SetPhase%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'w.Write' is not checked (internal/executor/kube/kube_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/kube_test.go:Error%20return%20value%20of%20%60w.Write%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/executor/kube/logs.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/logs.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.WriteString' is not checked (internal/executor/kube/logs.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/logs.go:Error%20return%20value%20of%20%60f.WriteString%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/logs.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/logs.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.Close' is not checked (internal/executor/kube/result.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/result.go:Error%20return%20value%20of%20%60f.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'e.fake.SetPodIP' is not checked (internal/executor/kube/helpers_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/helpers_test.go`
Lines: 227
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.SetPodIP` is not checked
```

Source, line 227 (untrusted):
```text
	e.fake.SetPodIP(ns, n, podIP)
```

Files: `internal/executor/kube/helpers_test.go`

</details>

<details><summary>errcheck: Error return value of 'gz.Close' is not checked (internal/executor/kube/helpers_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/helpers_test.go`
Lines: 265
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `gz.Close` is not checked
```

Source, line 265 (untrusted):
```text
	gz.Close()
```

Files: `internal/executor/kube/helpers_test.go`

</details>

<details><summary>errcheck: Error return value of 'io.WriteString' is not checked (internal/executor/kube/helpers_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/helpers_test.go`
Lines: 262
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `io.WriteString` is not checked
```

Source, line 262 (untrusted):
```text
		io.WriteString(tw, data)
```

Files: `internal/executor/kube/helpers_test.go`

</details>

<details><summary>errcheck: Error return value of 'tw.Close' is not checked (internal/executor/kube/helpers_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/helpers_test.go`
Lines: 264
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `tw.Close` is not checked
```

Source, line 264 (untrusted):
```text
	tw.Close()
```

Files: `internal/executor/kube/helpers_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.o.Client.DeletePod' is not checked (internal/executor/kube/kube.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube.go`
Lines: 289
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.o.Client.DeletePod` is not checked
```

Source, line 289 (untrusted):
```text
		e.o.Client.DeletePod(context.WithoutCancel(ctx), e.o.Namespace, pod.Meta.Name, 0)
```

Files: `internal/executor/kube/kube.go`

</details>

<details><summary>errcheck: Error return value of 'e.o.Tokens.RevokeToken' is not checked (internal/executor/kube/kube.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube.go`
Lines: 272
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.o.Tokens.RevokeToken` is not checked
```

Source, line 272 (untrusted):
```text
	revoke := func() { e.o.Tokens.RevokeToken(context.WithoutCancel(ctx), tok.Value) }
```

Files: `internal/executor/kube/kube.go`

</details>

<details><summary>errcheck: Error return value of 'e.o.WS.Discard' is not checked (internal/executor/kube/kube.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube.go`
Lines: 204, 218
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.o.WS.Discard` is not checked
```

Source, line 204 (untrusted):
```text
			e.o.WS.Discard(context.WithoutCancel(ctx), h)
```

Files: `internal/executor/kube/kube.go`

</details>

<details><summary>errcheck: Error return value of 'e.ex.Cleanup' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 499
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.ex.Cleanup` is not checked
```

Source, line 499 (untrusted):
```text
	e.ex.Cleanup(context.Background(), h, executor.CleanupOptions{})
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.CreatePod' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 184
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.CreatePod` is not checked
```

Source, line 184 (untrusted):
```text
				e.fake.CreatePod(context.Background(), ns, pod)
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.DeletePod' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 183, 208
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.DeletePod` is not checked
```

Source, line 183 (untrusted):
```text
				e.fake.DeletePod(context.Background(), ns, pod.Meta.Name, 0)
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.Evict' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 207
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.Evict` is not checked
```

Source, line 207 (untrusted):
```text
		{"evicted", func(e *env, h executor.Handle) { e.fake.Evict(ns, name(h)) }, executor.Gone, executor.EndEvicted, 0},
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.Mutate' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 219
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.Mutate` is not checked
```

Source, line 219 (untrusted):
```text
			e.fake.Mutate(ns, name(h), func(p *api.Pod) { p.Status.Reason = "DeadlineExceeded" })
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.SetContainer' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 217
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.SetContainer` is not checked
```

Source, line 217 (untrusted):
```text
			e.fake.SetContainer(ns, name(h), "agent", api.ContainerState{Running: &api.StateRunning{}})
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.SetInitContainer' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 210, 216
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.SetInitContainer` is not checked
```

Source, line 210 (untrusted):
```text
			e.fake.SetInitContainer(ns, name(h), "pre", api.ContainerState{Waiting: &api.StateWaiting{Reason: "ImagePullBackOff"}})
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.fake.SetPhase' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 218
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.fake.SetPhase` is not checked
```

Source, line 218 (untrusted):
```text
			e.fake.SetPhase(ns, name(h), "Failed")
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'w.Write' is not checked (internal/executor/kube/kube_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/kube_test.go`
Lines: 75, 142, 148, 154, 160, 172, 342
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `w.Write` is not checked
```

Source, line 75 (untrusted):
```text
		w.Write(okResult(t))
```

Files: `internal/executor/kube/kube_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/executor/kube/logs.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/logs.go`
Lines: 25
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 25 (untrusted):
```text
	defer f.Close()
```

Files: `internal/executor/kube/logs.go`

</details>

<details><summary>errcheck: Error return value of 'f.WriteString' is not checked (internal/executor/kube/logs.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/logs.go`
Lines: 44
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.WriteString` is not checked
```

Source, line 44 (untrusted):
```text
				f.WriteString(rest + "\n")
```

Files: `internal/executor/kube/logs.go`

</details>

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/logs.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/logs.go`
Lines: 46
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 46 (untrusted):
```text
			rc.Close()
```

Files: `internal/executor/kube/logs.go`

</details>

<details><summary>errcheck: Error return value of 'f.Close' is not checked (internal/executor/kube/result.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/result.go`
Lines: 74
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.Close` is not checked
```

Source, line 74 (untrusted):
```text
	defer f.Close()
```

Files: `internal/executor/kube/result.go`

</details>

