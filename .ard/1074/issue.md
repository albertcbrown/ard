---
role: lint
status: done
attempt: 1
---
# lint: findings in nolint:internal/roles

Issue #1074, filed by the `lint` scanner from `78ad75ec0a8f3a0bf908b8dc7446c163e79759b3`.

## Findings

<!-- ard:findings -->
- [ ] nolint: os.Remove("b") //nolint:errcheck (internal/roles/lint_integration_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_integration_test.go:os.Remove%28%22b%22%29%20//nolint:errcheck sev=low -->
- [ ] nolint: !strings.Contains(lines(1), '"fingerprint":"lint:nolint:b.go:g() //nolint:errcheck"') { (internal/roles/lint_scan_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_scan_test.go:%21strings.Contains%28lines%5B1%5D,%20%60%22fingerprint%22:%22lint:nolint:b.go:g%28%29%20//nolint:errcheck%22%60%29%20%7B sev=low -->
- [ ] nolint: "m.go": "package m\n\nvar _ = f() // nolint:unused\n", (internal/roles/lint_scan_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_scan_test.go:%22m.go%22:%20%22package%20m%5Cn%5Cnvar%20_%20=%20f%28%29%20//%20nolint:unused%5Cn%22, sev=low -->
- [ ] nolint: "node_modules/s.go": "//nolint\n"}}) (internal/roles/lint_scan_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_scan_test.go:%22node_modules/s.go%22:%20%22//nolint%5Cn%22%7D%7D%29 sev=low -->
- [ ] nolint: "testdata/skip.go": "//nolint\n", (internal/roles/lint_scan_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_scan_test.go:%22testdata/skip.go%22:%20%22//nolint%5Cn%22, sev=low -->
- [ ] nolint: "vendor/x/skip.go": "//nolint\n", (internal/roles/lint_scan_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_scan_test.go:%22vendor/x/skip.go%22:%20%22//nolint%5Cn%22, sev=low -->
- [ ] nolint: files: map(string)string{"b.go": "package x\n\nfunc f() {\n\tg() //nolint:errcheck\n}\n"}}) (internal/roles/lint_scan_test.go) <!-- ard:fp=lint:nolint:internal/roles/lint_scan_test.go:files:%20map%5Bstring%5Dstring%7B%22b.go%22:%20%22package%20x%5Cn%5Cnfunc%20f%28%29%20%7B%5Cn%5Ctg%28%29%20//nolint:errcheck%5Cn%7D%5Cn%22%7D%7D%29 sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>nolint: os.Remove("b") //nolint:errcheck (internal/roles/lint_integration_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_integration_test.go`
Lines: 52

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
os.Remove("b") //nolint:errcheck
```

Files: `internal/roles/lint_integration_test.go`

</details>

<details><summary>nolint: !strings.Contains(lines(1), '"fingerprint":"lint:nolint:b.go:g() //nolint:errcheck"') { (internal/roles/lint_scan_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_scan_test.go`
Lines: 177

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
!strings.Contains(lines[1], `"fingerprint":"lint:nolint:b.go:g() //nolint:errcheck"`) {
```

Files: `internal/roles/lint_scan_test.go`

</details>

<details><summary>nolint: "m.go": "package m\n\nvar _ = f() // nolint:unused\n", (internal/roles/lint_scan_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_scan_test.go`
Lines: 297

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
"m.go": "package m\n\nvar _ = f() // nolint:unused\n",
```

Files: `internal/roles/lint_scan_test.go`

</details>

<details><summary>nolint: "node_modules/s.go": "//nolint\n"}}) (internal/roles/lint_scan_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_scan_test.go`
Lines: 300

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
"node_modules/s.go": "//nolint\n"}})
```

Files: `internal/roles/lint_scan_test.go`

</details>

<details><summary>nolint: "testdata/skip.go": "//nolint\n", (internal/roles/lint_scan_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_scan_test.go`
Lines: 298

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
"testdata/skip.go": "//nolint\n",
```

Files: `internal/roles/lint_scan_test.go`

</details>

<details><summary>nolint: "vendor/x/skip.go": "//nolint\n", (internal/roles/lint_scan_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_scan_test.go`
Lines: 299

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
"vendor/x/skip.go": "//nolint\n",
```

Files: `internal/roles/lint_scan_test.go`

</details>

<details><summary>nolint: files: map(string)string{"b.go": "package x\n\nfunc f() {\n\tg() //nolint:errcheck\n}\n"}}) (internal/roles/lint_scan_test.go)</summary>

Linter: `nolint`   Rule: `nolint`
File: `internal/roles/lint_scan_test.go`
Lines: 171

A //nolint directive hides linter findings. Fix the finding and remove the directive, or ask a human to add this fingerprint to the baseline.

Directive line, first occurrence (untrusted text from the linted code):
```text
files: map[string]string{"b.go": "package x\n\nfunc f() {\n\tg() //nolint:errcheck\n}\n"}})
```

Files: `internal/roles/lint_scan_test.go`

</details>

