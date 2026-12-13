---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/executor/kube/api

Issue #875, filed by the `lint` scanner from `601a5f30d78f0b69a969f5a5c99cac864119f6c6`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/executor/kube/api/rest.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of '(*encoding/json.Decoder).Decode' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60%28%2Aencoding/json.Decoder%29.Decode%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of '(*encoding/json.Encoder).Encode' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60%28%2Aencoding/json.Encoder%29.Encode%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.c.CreateSecret' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60e.c.CreateSecret%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'e.c.GetPod' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60e.c.GetPod%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'io.WriteString' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60io.WriteString%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'json.Unmarshal' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60json.Unmarshal%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60os.WriteFile%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60rc.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'w.Write' is not checked (internal/executor/kube/api/rest_test.go) <!-- ard:fp=lint:errcheck:internal/executor/kube/api/rest_test.go:Error%20return%20value%20of%20%60w.Write%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/executor/kube/api/rest.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest.go`
Lines: 150, 179
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 150 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/executor/kube/api/rest.go`

</details>

<details><summary>errcheck: Error return value of '(*encoding/json.Decoder).Decode' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 178, 221
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `(*encoding/json.Decoder).Decode` is not checked
```

Source, line 178 (untrusted):
```text
		json.NewDecoder(r.Body).Decode(&body)
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of '(*encoding/json.Encoder).Encode' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 135
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `(*encoding/json.Encoder).Encode` is not checked
```

Source, line 135 (untrusted):
```text
		json.NewEncoder(w).Encode(p)
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.c.CreateSecret' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 180
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.c.CreateSecret` is not checked
```

Source, line 180 (untrusted):
```text
	e.c.CreateSecret(ctx, "ns", &Secret{Meta: ObjectMeta{Name: "s"}, Data: map[string][]byte{"k": []byte("hi")}})
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'e.c.GetPod' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 61, 63
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `e.c.GetPod` is not checked
```

Source, line 61 (untrusted):
```text
	e.c.GetPod(ctx, "ns", "p")
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'io.WriteString' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 113, 193, 223, 260
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `io.WriteString` is not checked
```

Source, line 113 (untrusted):
```text
				io.WriteString(w, tc.body)
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'json.Unmarshal' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 130, 132
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `json.Unmarshal` is not checked
```

Source, line 130 (untrusted):
```text
		json.Unmarshal(b, &got)
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'os.WriteFile' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 62, 281
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `os.WriteFile` is not checked
```

Source, line 62 (untrusted):
```text
	os.WriteFile(e.token, []byte("b"), 0o600)
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'rc.Close' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 201, 207
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `rc.Close` is not checked
```

Source, line 201 (untrusted):
```text
	rc.Close()
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

<details><summary>errcheck: Error return value of 'w.Write' is not checked (internal/executor/kube/api/rest_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/executor/kube/api/rest_test.go`
Lines: 59
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `w.Write` is not checked
```

Source, line 59 (untrusted):
```text
		w.Write([]byte(`{}`))
```

Files: `internal/executor/kube/api/rest_test.go`

</details>

