---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/S1016:internal/config

Issue #1324, filed by the `lint` scanner from `beceda31a89fcdc74bf633dfa6a9559c126e2fe6`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/S1016: should convert nh (type NeedsHuman) to needsHumanYAML instead of using struct literal (internal/config/render.go) <!-- ard:fp=lint:staticcheck/S1016:internal/config/render.go:should%20convert%20nh%20%28type%20NeedsHuman%29%20to%20needsHumanYAML%20instead%20of%20using%20struct%20literal sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/S1016: should convert nh (type NeedsHuman) to needsHumanYAML instead of using struct literal (internal/config/render.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/S1016`
File: `internal/config/render.go`
Lines: 201
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
S1016: should convert nh (type NeedsHuman) to needsHumanYAML instead of using struct literal
```

Source, line 201 (untrusted):
```text
		out.Triage = triageYAML{NeedsHuman: needsHumanYAML{MinSize: nh.MinSize, MinRisk: nh.MinRisk, Areas: nh.Areas}}
```

Files: `internal/config/render.go`

</details>

