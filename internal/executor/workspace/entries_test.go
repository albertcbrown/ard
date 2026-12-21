//go:build unix

package workspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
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

func TestWorkEntries(t *testing.T) {
	newWS := func(t *testing.T) (*Workspace, string) {
		t.Helper()
		root := t.TempDir()
		w, err := New(Options{Root: root, Git: nopGit{}})
		if err != nil {
			t.Fatal(err)
		}
		return w, root
	}
	ctx := context.Background()

	t.Run("missing work dir", func(t *testing.T) {
		w, _ := newWS(t)
		got, err := w.WorkEntries(ctx)
		if err != nil || got != nil {
			t.Fatalf("got %v, %v; want nil, nil", got, err)
		}
	})

	t.Run("lists entries across owners and repos", func(t *testing.T) {
		w, root := newWS(t)
		work := filepath.Join(root, "work")
		mustMkdir(t, filepath.Join(work, "o1", "r1", "a"))
		mustMkdir(t, filepath.Join(work, "o1", "r2", "b"))
		mustMkdir(t, filepath.Join(work, "o2", "r1", "c"))
		mustMkdir(t, filepath.Join(work, "o2", "r2")) // empty repo dir
		if err := os.WriteFile(filepath.Join(work, "o1", "r1", "file"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := w.WorkEntries(ctx)
		if err != nil {
			t.Fatal(err)
		}
		sort.Slice(got, func(i, j int) bool { return got[i].Path < got[j].Path })
		want := []string{
			filepath.Join(work, "o1", "r1", "a"),
			filepath.Join(work, "o1", "r1", "file"),
			filepath.Join(work, "o1", "r2", "b"),
			filepath.Join(work, "o2", "r1", "c"),
		}
		if len(got) != len(want) {
			t.Fatalf("got %d entries %v, want %d", len(got), got, len(want))
		}
		for i, e := range got {
			if e.Path != want[i] || e.Name != filepath.Base(want[i]) || e.ModTime.IsZero() {
				t.Errorf("entry %d = %+v, want path %s", i, e, want[i])
			}
		}
	})

	t.Run("skips non-directories", func(t *testing.T) {
		w, root := newWS(t)
		work := filepath.Join(root, "work")
		mustMkdir(t, filepath.Join(work, "o1", "r1", "a"))
		for _, p := range []string{filepath.Join(work, "stray"), filepath.Join(work, "o1", "stray")} {
			if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		got, err := w.WorkEntries(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Name != "a" {
			t.Fatalf("got %v, want only entry a", got)
		}
	})

	t.Run("work is a file", func(t *testing.T) {
		w, root := newWS(t)
		if err := os.WriteFile(filepath.Join(root, "work"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := w.WorkEntries(ctx)
		if err == nil || errors.Is(err, os.ErrNotExist) || got != nil {
			t.Fatalf("got %v, %v; want a non-ErrNotExist error", got, err)
		}
	})

	t.Run("unreadable repo dir is skipped", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}
		w, root := newWS(t)
		work := filepath.Join(root, "work")
		mustMkdir(t, filepath.Join(work, "o1", "r1", "a"))
		mustMkdir(t, filepath.Join(work, "o1", "r2", "b"))
		bad := filepath.Join(work, "o1", "r1")
		if err := os.Chmod(bad, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(bad, 0o700) })
		got, err := w.WorkEntries(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Name != "b" {
			t.Fatalf("got %v, want only entry b", got)
		}
	})
}
