//go:build unix

package workspace

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestRemoveJobEntries(t *testing.T) {
	root := t.TempDir()
	w, err := New(Options{Root: root, Git: nopGit{}})
	if err != nil {
		t.Fatal(err)
	}
	const id = "01M83ZSXRK7C28932RRA96PGNE"
	const other = id + "X" // longer id sharing the prefix: not a step suffix
	dir := filepath.Join(root, "work", "o", "r")
	own := []string{id, id + ".home", id + "t1", id + "f2", id + "t1.home", id + "f2.home"}
	keep := []string{other, other + ".home", "01M83ZSXRK7C28932RRA96PGNF", "01M83ZSXRK7C28932RRA96PGNF.home", "lanes", id + "x1"}
	for _, n := range append(append([]string{}, own...), keep...) {
		p := filepath.Join(dir, n)
		mustMkdir(t, p)
		roTree(t, p) // read-only module cache
		t.Cleanup(func() { _ = RemoveAllWritable(p) })
	}
	// A symlink inside a home is not followed.
	target := t.TempDir()
	if err := os.WriteFile(filepath.Join(target, "precious"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, id+".home", "link")); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveJobEntries(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	for _, n := range own {
		if _, err := os.Lstat(filepath.Join(dir, n)); err == nil {
			t.Errorf("%s not removed", n)
		}
	}
	for _, n := range keep {
		if _, err := os.Lstat(filepath.Join(dir, n)); err != nil {
			t.Errorf("%s removed: %v", n, err)
		}
	}
	if _, err := os.Stat(filepath.Join(target, "precious")); err != nil {
		t.Errorf("symlink target touched: %v", err)
	}
}

func TestEntryJobID(t *testing.T) {
	const id = "01M83ZSXRK7C28932RRA96PGNE"
	for _, n := range []string{id, id + ".home", id + "t1", id + "f12.home"} {
		if got, ok := EntryJobID(n); !ok || got != id {
			t.Errorf("EntryJobID(%q) = %q, %v", n, got, ok)
		}
	}
	for _, n := range []string{"lanes", "", id + "x", id + "t", id + ".homes", "short"} {
		if _, ok := EntryJobID(n); ok {
			t.Errorf("EntryJobID(%q) should fail", n)
		}
	}
}

func TestIsULID(t *testing.T) {
	const id = "01M83ZSXRK7C28932RRA96PGNE"
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"upper", id, true},
		{"lower", strings.ToLower(id), true},
		{"empty", "", false},
		{"25 chars", id[:25], false},
		{"27 chars", id + "0", false},
		{"contains U", id[:25] + "U", false},
		{"contains dash", id[:25] + "-", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsULID(tt.in); got != tt.want {
				t.Errorf("IsULID(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestJobSuffix(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{".home", true}, {"t1", true}, {"f12", true}, {"t1.home", true}, {"f2.home", true},
		{"", false}, {"t", false}, {"t.home", false}, {"x1", false}, {"t1x", false},
		{"1", false}, {".homex", false}, {"t1.home.home", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := JobSuffix(tt.in); got != tt.want {
				t.Errorf("JobSuffix(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestOwnEntry(t *testing.T) {
	const id = "01M83ZSXRK7C28932RRA96PGNE"
	tests := []struct {
		name, entry, id string
		want            bool
	}{
		{"same", id, id, true},
		{"home", id + ".home", id, true},
		{"test step", id + "t1", id, true},
		{"fix step home", id + "f2.home", id, true},
		{"bad suffix letter", id + "X", id, false},
		{"bad suffix", id + "x1", id, false},
		{"other prefix", "other", id, false},
		{"shorter than id", id[:5], id, false},
		{"empty id", id, "", false},
		{"short id", "abc", "abc", true},
		{"short id step", "abct3", "abc", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OwnEntry(tt.entry, tt.id); got != tt.want {
				t.Errorf("OwnEntry(%q, %q) = %v, want %v", tt.entry, tt.id, got, tt.want)
			}
		})
	}
}

func TestRemoveWorkEntryRejectsOutside(t *testing.T) {
	root := t.TempDir()
	w, _ := New(Options{Root: root, Git: nopGit{}})
	victim := t.TempDir()
	err := w.RemoveWorkEntry(context.Background(), executorEntry(filepath.Base(victim), victim))
	if err == nil {
		t.Fatal("removed a path outside the work directory")
	}
	if _, err := os.Stat(victim); err != nil {
		t.Fatal(err)
	}
}

func executorEntry(name, path string) executor.WorkEntry {
	return executor.WorkEntry{Name: name, Path: path}
}
