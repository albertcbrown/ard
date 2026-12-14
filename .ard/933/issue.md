---
role: lint
status: done
attempt: 1
---
# lint: findings in errcheck:internal/github

Issue #933, filed by the `lint` scanner from `821745b4a32ffc0900f90340f5ccbb45708ccf40`.

## Findings

<!-- ard:findings -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/auth.go) <!-- ard:fp=lint:errcheck:internal/github/auth.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/auth_test.go) <!-- ard:fp=lint:errcheck:internal/github/auth_test.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/github/auth_test.go) <!-- ard:fp=lint:errcheck:internal/github/auth_test.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/auth_test.go) <!-- ard:fp=lint:errcheck:internal/github/auth_test.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/connect.go) <!-- ard:fp=lint:errcheck:internal/github/connect.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/github/ghcli.go) <!-- ard:fp=lint:errcheck:internal/github/ghcli.go:Error%20return%20value%20of%20%60fmt.Fprintln%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/graphql.go) <!-- ard:fp=lint:errcheck:internal/github/graphql.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/http_test.go) <!-- ard:fp=lint:errcheck:internal/github/http_test.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'io.WriteString' is not checked (internal/github/http_test.go) <!-- ard:fp=lint:errcheck:internal/github/http_test.go:Error%20return%20value%20of%20%60io.WriteString%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/scoped.go) <!-- ard:fp=lint:errcheck:internal/github/scoped.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/scoped_test.go) <!-- ard:fp=lint:errcheck:internal/github/scoped_test.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/github/scoped_test.go) <!-- ard:fp=lint:errcheck:internal/github/scoped_test.go:Error%20return%20value%20of%20%60fmt.Fprintf%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'io.Copy' is not checked (internal/github/transport.go) <!-- ard:fp=lint:errcheck:internal/github/transport.go:Error%20return%20value%20of%20%60io.Copy%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'req.Body.Close' is not checked (internal/github/transport.go) <!-- ard:fp=lint:errcheck:internal/github/transport.go:Error%20return%20value%20of%20%60req.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/transport.go) <!-- ard:fp=lint:errcheck:internal/github/transport.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/transport_test.go) <!-- ard:fp=lint:errcheck:internal/github/transport_test.go:Error%20return%20value%20of%20%60fmt.Fprint%60%20is%20not%20checked sev=low -->
- [ ] errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/transport_test.go) <!-- ard:fp=lint:errcheck:internal/github/transport_test.go:Error%20return%20value%20of%20%60resp.Body.Close%60%20is%20not%20checked sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/auth.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/auth.go`
Lines: 172
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 172 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/github/auth.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/auth_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/auth_test.go`
Lines: 246
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 246 (untrusted):
```text
		fmt.Fprint(w, `{"id":1}`)
```

Files: `internal/github/auth_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/github/auth_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/auth_test.go`
Lines: 148, 156
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 148 (untrusted):
```text
		fmt.Fprintf(w, `{"token":"inst-token","expires_at":%q}`, time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
```

Files: `internal/github/auth_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/auth_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/auth_test.go`
Lines: 127, 181
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 127 (untrusted):
```text
	resp.Body.Close()
```

Files: `internal/github/auth_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/connect.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/connect.go`
Lines: 81
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 81 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/github/connect.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintln' is not checked (internal/github/ghcli.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/ghcli.go`
Lines: 46
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintln` is not checked
```

Source, line 46 (untrusted):
```text
	fmt.Fprintln(out, "ard: no GitHub credentials set; using the gh token for this session (running: gh auth token --hostname github.com). It is kept in memory only.")
```

Files: `internal/github/ghcli.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/graphql.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/graphql.go`
Lines: 39
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 39 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/github/graphql.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/http_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/http_test.go`
Lines: 132, 136, 180, 184, 355, 358, 629, 633, 845, 849, 871, 878, 882, 919, 923, 947, 951
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 132 (untrusted):
```text
				fmt.Fprint(w, `[{"number":3,"state":"open"}]`)
```

Files: `internal/github/http_test.go`

</details>

<details><summary>errcheck: Error return value of 'io.WriteString' is not checked (internal/github/http_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/http_test.go`
Lines: 72, 522, 656
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `io.WriteString` is not checked
```

Source, line 72 (untrusted):
```text
	return func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code); io.WriteString(w, body) }
```

Files: `internal/github/http_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/scoped.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/scoped.go`
Lines: 106, 139
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 106 (untrusted):
```text
	defer resp.Body.Close()
```

Files: `internal/github/scoped.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/scoped_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/scoped_test.go`
Lines: 63
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 63 (untrusted):
```text
			fmt.Fprint(w, `{"message":"repo not accessible"}`)
```

Files: `internal/github/scoped_test.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprintf' is not checked (internal/github/scoped_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/scoped_test.go`
Lines: 59
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprintf` is not checked
```

Source, line 59 (untrusted):
```text
			fmt.Fprintf(w, `{"token":%q,"expires_at":"2030-01-01T00:00:00Z"}`, scopedSecretValue)
```

Files: `internal/github/scoped_test.go`

</details>

<details><summary>errcheck: Error return value of 'io.Copy' is not checked (internal/github/transport.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/transport.go`
Lines: 150
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `io.Copy` is not checked
```

Source, line 150 (untrusted):
```text
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
```

Files: `internal/github/transport.go`

</details>

<details><summary>errcheck: Error return value of 'req.Body.Close' is not checked (internal/github/transport.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/transport.go`
Lines: 31
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `req.Body.Close` is not checked
```

Source, line 31 (untrusted):
```text
		req.Body.Close()
```

Files: `internal/github/transport.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/transport.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/transport.go`
Lines: 127, 151
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 127 (untrusted):
```text
			resp.Body.Close()
```

Files: `internal/github/transport.go`

</details>

<details><summary>errcheck: Error return value of 'fmt.Fprint' is not checked (internal/github/transport_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/transport_test.go`
Lines: 50, 55
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `fmt.Fprint` is not checked
```

Source, line 50 (untrusted):
```text
		fmt.Fprint(w, `{"message":"m"}`)
```

Files: `internal/github/transport_test.go`

</details>

<details><summary>errcheck: Error return value of 'resp.Body.Close' is not checked (internal/github/transport_test.go)</summary>

Linter: `errcheck`   Rule: `errcheck`
File: `internal/github/transport_test.go`
Lines: 184, 213, 241, 267, 308, 343
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
Error return value of `resp.Body.Close` is not checked
```

Source, line 184 (untrusted):
```text
				defer resp.Body.Close()
```

Files: `internal/github/transport_test.go`

</details>

