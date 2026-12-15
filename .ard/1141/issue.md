---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/S1016:internal/config

Issue #1141, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/S1016: should convert sc (type Sidecar) to sidecarYAML instead of using struct literal (internal/config/render.go) <!-- ard:fp=lint:staticcheck/S1016:internal/config/render.go:should%20convert%20sc%20%28type%20Sidecar%29%20to%20sidecarYAML%20instead%20of%20using%20struct%20literal sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/S1016: should convert sc (type Sidecar) to sidecarYAML instead of using struct literal (internal/config/render.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/S1016`
File: `internal/config/render.go`
Lines: 185
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
S1016: should convert sc (type Sidecar) to sidecarYAML instead of using struct literal
```

Source, line 185 (untrusted):
```text
		out.Sidecars[name] = sidecarYAML{Repo: sc.Repo, Ref: sc.Ref}
```

Files: `internal/config/render.go`

</details>

