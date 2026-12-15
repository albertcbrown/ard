---
role: lint
status: done
attempt: 1
---
# lint: findings in staticcheck/ST1018:internal/closeout

Issue #1145, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] staticcheck/ST1018: string literal contains the Unicode format character U+200B, consider using the '\u200b' escape sequence instead (internal/closeout/comment_test.go) <!-- ard:fp=lint:staticcheck/ST1018:internal/closeout/comment_test.go:string%20literal%20contains%20the%20Unicode%20format%20character%20U+200B,%20consider%20using%20the%20%27%5Cu200b%27%20escape%20sequence%20instead sev=low -->
- [ ] staticcheck/ST1018: string literal contains the Unicode format character U+200B, consider using the '\u200b' escape sequence instead (internal/closeout/review_test.go) <!-- ard:fp=lint:staticcheck/ST1018:internal/closeout/review_test.go:string%20literal%20contains%20the%20Unicode%20format%20character%20U+200B,%20consider%20using%20the%20%27%5Cu200b%27%20escape%20sequence%20instead sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>staticcheck/ST1018: string literal contains the Unicode format character U+200B, consider using the '\u200b' escape sequence instead (internal/closeout/comment_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/ST1018`
File: `internal/closeout/comment_test.go`
Lines: 155
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ST1018: string literal contains the Unicode format character U+200B, consider using the '\u200b' escape sequence instead
```

Source, line 155 (untrusted):
```text
		{"mention", "hi @user", "hi @​user"},
```

Files: `internal/closeout/comment_test.go`

</details>

<details><summary>staticcheck/ST1018: string literal contains the Unicode format character U+200B, consider using the '\u200b' escape sequence instead (internal/closeout/review_test.go)</summary>

Linter: `staticcheck`   Rule: `staticcheck/ST1018`
File: `internal/closeout/review_test.go`
Lines: 471
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
ST1018: string literal contains the Unicode format character U+200B, consider using the '\u200b' escape sequence instead
```

Source, line 471 (untrusted):
```text
		"- **info · blocking** `a.go` Whole file @​bob\n\n" +
```

Files: `internal/closeout/review_test.go`

</details>

