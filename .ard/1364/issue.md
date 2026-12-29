---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/deps

Issue #1364, filed by the `lint` scanner from `f441349293f128b9272bab1f54a9d3947269e7ce`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'e.f.AddLabels' is not checked (internal/deps/deps_test.go) <!-- ard:fp=lint:errcheck:internal/deps/deps_test.go:Error%20return%20value%20of%20%60e.f.AddLabels%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'e.f.AddLabels' is not checked (internal/deps/deps_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/deps/deps_test.go`
Lines: 525
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.f.AddLabels` is not checked
```

Source, line 525 (untrusted):
```text
	e.f.AddLabels(ctx, 1, "ard:hold")
```

Files: `internal/deps/deps_test.go`

</details>

