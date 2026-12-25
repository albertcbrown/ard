package starterdrift

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

const scanPath = ".ard/scanners/cve/scan"

func commitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	gittest.Run(t, dir, "init", "--initial-branch=main")
	for p, c := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gittest.Run(t, dir, "add", "-A")
	gittest.Run(t, dir, "commit", "-m", "x")
	return dir
}

func scanState(t *testing.T, res Result) State {
	t.Helper()
	for _, f := range res.Files {
		if f.Path == scanPath {
			return f.State
		}
	}
	t.Fatalf("no %s in result", scanPath)
	return ""
}

func TestCheckRef(t *testing.T) {
	ctx := context.Background()
	old := "old scan\n"
	lock := "version: v0.1.1\nfiles:\n  " + scanPath + ": " + HashOf([]byte(old)) + "\n"

	t.Run("with lock", func(t *testing.T) {
		dir := commitRepo(t, map[string]string{scanPath: old, LockPath: lock})
		res, err := CheckRef(ctx, dir, "HEAD", "dev", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := scanState(t, res); got != StateStarterUpdated {
			t.Fatalf("got %s", got)
		}
	})
	t.Run("without lock", func(t *testing.T) {
		dir := commitRepo(t, map[string]string{scanPath: old})
		res, err := CheckRef(ctx, dir, "HEAD", "dev", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := scanState(t, res); got != StateEditedAndStarterChanged {
			t.Fatalf("got %s", got)
		}
	})
	t.Run("malformed lock counts as empty", func(t *testing.T) {
		dir := commitRepo(t, map[string]string{scanPath: old, LockPath: "{{{ not yaml"})
		res, err := CheckRef(ctx, dir, "HEAD", "dev", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := scanState(t, res); got != StateEditedAndStarterChanged {
			t.Fatalf("got %s", got)
		}
	})
	t.Run("missing ref", func(t *testing.T) {
		dir := commitRepo(t, map[string]string{scanPath: old})
		if _, err := CheckRef(ctx, dir, "origin/main", "dev", nil); err == nil {
			t.Fatal("want error for a missing ref")
		}
	})
}

func TestCheckSnapshot(t *testing.T) {
	old := "old scan\n"
	lock := "version: v0.1.1\nfiles:\n  " + scanPath + ": " + HashOf([]byte(old)) + "\n"

	t.Run("with lock", func(t *testing.T) {
		dir := commitRepo(t, map[string]string{scanPath: old, LockPath: lock})
		res := CheckSnapshot(&config.Resolved{Repo: dir}, "dev")
		if got := scanState(t, res); got != StateStarterUpdated {
			t.Fatalf("got %s", got)
		}
	})
	t.Run("without lock", func(t *testing.T) {
		dir := commitRepo(t, map[string]string{scanPath: old})
		res := CheckSnapshot(&config.Resolved{Repo: dir}, "dev")
		if got := scanState(t, res); got != StateEditedAndStarterChanged {
			t.Fatalf("got %s", got)
		}
	})
	t.Run("empty snapshot", func(t *testing.T) {
		_ = CheckSnapshot(&config.Resolved{Repo: t.TempDir()}, "dev")
	})
}
