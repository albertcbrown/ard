# Plan for #486

## Implementation

### Steps
1. `internal/executor/envpolicy_test.go`: add `TestIsGitHubEnvName`, table-driven, calling `IsGitHubEnvName(name string) bool` (`envpolicy.go:91`, regex `ghRE` = `(?i)^(GH|GITHUB)_|GITHUB`). Reason: the function is never called by a test. Imports already present (`testing`).
2. `internal/executor/validate_test.go`: add `TestCheckInputPath`, table-driven, calling `CheckInputPath(p string) error` (`validate.go:107`). Reason: no test names it. Add `path/filepath` import only if needed (likely not).
3. No production code changes.

### Network inputs
None.

### Test plan
Command: `go test ./internal/executor/ -run 'TestIsGitHubEnvName|TestCheckInputPath' -v`, then `make lint test`.

`TestIsGitHubEnvName` (file `envpolicy_test.go`), input -> expected:
- `GITHUB_TOKEN` -> true; `GH_TOKEN` -> true; `gh_host` -> true (case-insensitive prefix)
- `MY_GITHUB_PAT` -> true (substring GITHUB)
- `GHOST` -> false (no underscore after GH); `PATH` -> false; `""` -> false

`TestCheckInputPath` (file `validate_test.go`), input -> expected (nil error or error):
- `.ard-input/1/issue.md` -> nil; `a/b.txt` -> nil; `a/./b` -> nil
- `""` -> error ("must be relative"); `/etc/passwd` -> error
- `..` , `../x`, `a/../../x` -> error ("escapes"); `a..b` -> error (the substring `..` check rejects it)
- `.git`, `.git/config`, `./.git/hooks` -> error ("inside .git"); `.github/x` -> nil (not .git)
Edge: assert with `err != nil` vs want; optionally check message substring.

### Risk
Low. Test-only change; no protected paths, public interfaces, migrations, or concurrency touched.

### Size
S. Files: `internal/executor/envpolicy_test.go`, `internal/executor/validate_test.go`.
