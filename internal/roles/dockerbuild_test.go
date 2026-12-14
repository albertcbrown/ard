//go:build dockerbuild

package roles

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var unsafeTag = regexp.MustCompile(`[^a-z0-9_.-]+`)

// TestDockerBuildRoles runs `docker build` on every role directory that has a
// Dockerfile: the built-in roles under internal/roles and this repository's own
// .ard roles. It uses the build cache and leaves the images in place. Run it
// with `make roles-build`; it is not part of `make test`.
func TestDockerBuildRoles(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not found")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skipf("docker not usable: %v", err)
	}
	var dirs []string
	for _, base := range []string{".", filepath.Join("..", "..", ".ard")} {
		for _, kind := range []string{"scanners", "reviewers", "triage", "workers"} {
			m, _ := filepath.Glob(filepath.Join(base, kind, "*", "Dockerfile"))
			for _, f := range m {
				dirs = append(dirs, filepath.Dir(f))
			}
		}
	}
	if len(dirs) == 0 {
		t.Fatal("no role Dockerfiles found")
	}
	for _, dir := range dirs {
		dir := dir
		rel := filepath.ToSlash(filepath.Clean(dir))
		t.Run(rel, func(t *testing.T) {
			df, err := os.ReadFile(filepath.Join(dir, "Dockerfile"))
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(df, []byte("ard-agent:dev")) {
				t.Skip("builds FROM ard-agent:dev; run `make agent-image` first")
			}
			name := unsafeTag.ReplaceAllString(strings.ToLower(strings.ReplaceAll(rel, "/", "-")), "-")
			// A Docker tag cannot start with "." or "-", so trim before prefixing.
			tag := "ard-rolecheck:" + strings.TrimLeft(name, ".-")
			if se, err := buildOut(20*time.Minute, "build", "-q", "-t", tag, dir); err != nil {
				t.Fatalf("docker build %s: %v\n%s", rel, err, tail(se, 4000))
			}
		})
	}
}

func buildOut(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var se bytes.Buffer
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stderr = &se
	err := cmd.Run()
	return se.String(), err
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}
