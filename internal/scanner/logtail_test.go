package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteTail(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "job.log")

	if err := writeTail(log); err != nil {
		t.Fatalf("missing log: %v", err)
	}
	if _, err := os.Stat(log + TailSuffix); err == nil {
		t.Fatal("tail written for a missing log")
	}

	if err := os.WriteFile(log, []byte("a\nb\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTail(log); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log + TailSuffix)
	if string(b) != "a\nb\n" {
		t.Errorf("short log tail = %q", b)
	}
	if st, _ := os.Stat(log + TailSuffix); st.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", st.Mode().Perm())
	}

	// A log over the window keeps only the end, minus the partial first line.
	big := strings.Repeat("x", tailBytes) + "\nlast line\n"
	if err := os.WriteFile(log, []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeTail(log); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(log + TailSuffix)
	if string(b) != "last line\n" {
		t.Errorf("windowed tail = %q", b)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestStartTailStopRemoves(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "job.log")
	if err := os.WriteFile(log, []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stop := startTail(t.Context(), log, 5*time.Millisecond)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if b, err := os.ReadFile(log + TailSuffix); err == nil && string(b) == "one\n" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("tail never appeared")
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	stop() // idempotent
	if _, err := os.Stat(log + TailSuffix); err == nil {
		t.Error("tail left after stop")
	}
}
