---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/kube/api/fake

Issue #915, filed by the `lint` scanner from `75bca37107119069a00627aa920e49a2184f9fc7`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'f.CreatePod' is not checked (internal/executor/kube/api/fake/fake_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/fake/fake_test.go:Error%20return%20value%20of%20%60f.CreatePod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.ListPods' is not checked (internal/executor/kube/api/fake/fake_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/fake/fake_test.go:Error%20return%20value%20of%20%60f.ListPods%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'f.SetContainer' is not checked (internal/executor/kube/api/fake/fake_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/fake/fake_test.go:Error%20return%20value%20of%20%60f.SetContainer%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/api/fake/fake_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/fake/fake_test.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'f.CreatePod' is not checked (internal/executor/kube/api/fake/fake_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/fake/fake_test.go`
Lines: 65, 77, 96, 121, 134, 135, 136
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.CreatePod` is not checked
```

Source, line 65 (untrusted):
```text
	f.CreatePod(ctx, "ns", pod("a", nil))
```

Files: `internal/executor/kube/api/fake/fake_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.ListPods' is not checked (internal/executor/kube/api/fake/fake_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/fake/fake_test.go`
Lines: 125
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.ListPods` is not checked
```

Source, line 125 (untrusted):
```text
	f.ListPods(ctx, "ns", "")
```

Files: `internal/executor/kube/api/fake/fake_test.go`

</details>

<details><summary>errcheck: Error return value of 'f.SetContainer' is not checked (internal/executor/kube/api/fake/fake_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/fake/fake_test.go`
Lines: 78, 79
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `f.SetContainer` is not checked
```

Source, line 78 (untrusted):
```text
	f.SetContainer("ns", "a", "agent", api.ContainerState{Running: &api.StateRunning{}})
```

Files: `internal/executor/kube/api/fake/fake_test.go`

</details>

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/api/fake/fake_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/fake/fake_test.go`
Lines: 88
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 88 (untrusted):
```text
	defer rc.Close()
```

Files: `internal/executor/kube/api/fake/fake_test.go`

</details>

