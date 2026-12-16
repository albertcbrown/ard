package local

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestLogsTailLines(t *testing.T) {
	l, err := New(Options{Root: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "log")
	if err := os.WriteFile(p, []byte("1\n2\n3\n4\n5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func(n int) string {
		t.Helper()
		r, err := l.Logs(context.Background(), executor.Handle{LogPath: p}, executor.LogsOptions{TailLines: n})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		b, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := read(2); got != "4\n5\n" {
		t.Fatalf("tail 2: %q", got)
	}
	if got := read(50); got != "1\n2\n3\n4\n5\n" {
		t.Fatalf("tail 50: %q", got)
	}
	_, err = l.Logs(context.Background(), executor.Handle{LogPath: p + ".missing"}, executor.LogsOptions{TailLines: 2})
	if err == nil {
		t.Fatal("missing log must error")
	}
}
