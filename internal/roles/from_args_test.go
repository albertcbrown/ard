package roles

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

var (
	fromArgRe = regexp.MustCompile(`(?im)^\s*FROM\s+(?:--\S+\s+)*\$\{?([A-Za-z_][A-Za-z0-9_]*)`)
	argDeclRe = regexp.MustCompile(`(?im)^\s*ARG\s+([A-Za-z_][A-Za-z0-9_]*)`)
	fromLine  = regexp.MustCompile(`(?im)^\s*FROM\s`)
)

// An ARG declared inside a stage is blank in a later FROM, so every variable a
// FROM uses must be declared before the first FROM.
func TestStarterDockerfilesDeclareFromArgsFirst(t *testing.T) {
	err := fs.WalkDir(FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "Dockerfile") {
			return err
		}
		b, rerr := fs.ReadFile(FS, p)
		if rerr != nil {
			return rerr
		}
		src := string(b)
		loc := fromLine.FindStringIndex(src)
		if loc == nil {
			return nil
		}
		declared := map[string]bool{}
		for _, m := range argDeclRe.FindAllStringSubmatch(src[:loc[0]], -1) {
			declared[m[1]] = true
		}
		for _, m := range fromArgRe.FindAllStringSubmatch(src, -1) {
			if !declared[m[1]] {
				t.Errorf("%s: FROM uses %s, which is not declared before the first FROM", p, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
