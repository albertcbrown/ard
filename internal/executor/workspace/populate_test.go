package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/albertcbrown/ard/internal/executor"
)

func TestScrubDirs(t *testing.T) {
	t.Run("removes a tree, missing is fine", func(t *testing.T) {
		tree := t.TempDir()
		if err := os.MkdirAll(filepath.Join(tree, ".ard/7/logs/sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tree, ".ard/7/logs/sub/x.log"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tree, ".ard/7/plan.md"), []byte("p"), 0o644); err != nil {
			t.Fatal(err)
		}
		spec := PopulateSpec{Tree: tree, ScrubDirs: []string{".ard/7/logs", ".ard/8/logs"}}
		if _, err := Populate(spec); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(filepath.Join(tree, ".ard/7/logs")); err == nil {
			t.Error("logs still present")
		}
		if _, err := os.Lstat(filepath.Join(tree, ".ard/7/plan.md")); err != nil {
			t.Errorf("sibling removed: %v", err)
		}
	})
	t.Run("symlink removed as a link", func(t *testing.T) {
		tree := t.TempDir()
		target := filepath.Join(tree, "elsewhere")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "keep"), []byte("k"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(tree, ".ard/7"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../../elsewhere", filepath.Join(tree, ".ard/7/logs")); err != nil {
			t.Fatal(err)
		}
		if err := scrubDirs(tree, []string{".ard/7/logs"}); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(filepath.Join(tree, ".ard/7/logs")); err == nil {
			t.Error("link still present")
		}
		if _, err := os.Stat(filepath.Join(target, "keep")); err != nil {
			t.Errorf("target touched: %v", err)
		}
	})
	t.Run("symlinked parent fails", func(t *testing.T) {
		tree := t.TempDir()
		if err := os.MkdirAll(filepath.Join(tree, "real/logs"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(tree, ".ard"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("../real", filepath.Join(tree, ".ard/7")); err != nil {
			t.Fatal(err)
		}
		if err := scrubDirs(tree, []string{".ard/7/logs"}); err == nil {
			t.Error("want error")
		}
		if _, err := os.Stat(filepath.Join(tree, "real/logs")); err != nil {
			t.Errorf("target removed: %v", err)
		}
	})
}

func TestScrubGuards(t *testing.T) {
	const rel = ".ard/7/worker-dev.md"
	tests := []struct {
		name  string
		setup func(t *testing.T, repo string)
		fail  bool
	}{
		{"parent is a symlink", func(t *testing.T, repo string) {
			if err := os.MkdirAll(filepath.Join(repo, "elsewhere"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, "elsewhere/worker-dev.md"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(repo, ".ard"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("../elsewhere", filepath.Join(repo, ".ard/7")); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"target is a directory", func(t *testing.T, repo string) {
			if err := os.MkdirAll(filepath.Join(repo, rel), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, rel, "keep"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"target is a symlink: link removed", func(t *testing.T, repo string) {
			if err := os.MkdirAll(filepath.Join(repo, ".ard/7"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("../../a.txt", filepath.Join(repo, rel)); err != nil {
				t.Fatal(err)
			}
		}, false},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			wt := t.TempDir()
			c.setup(t, wt)
			err := scrub(wt, []string{rel})
			if (err != nil) != c.fail {
				t.Fatalf("err = %v, want failure %v", err, c.fail)
			}
			if !c.fail {
				if _, err := os.Lstat(filepath.Join(wt, rel)); err == nil {
					t.Error("link still there")
				}
			}
			if c.name == "parent is a symlink" {
				if _, err := os.Stat(filepath.Join(wt, "elsewhere/worker-dev.md")); err != nil {
					t.Error("file behind the symlink was removed")
				}
			}
		})
	}
}

func TestPopulate(t *testing.T) {
	t.Run("inputs and home", func(t *testing.T) {
		for _, mask := range []int{0o077, 0o022} {
			old := syscall.Umask(mask)
			tree, home := t.TempDir(), filepath.Join(t.TempDir(), "h")
			p, err := Populate(PopulateSpec{Tree: tree, Home: home, Scrub: []string{"gone"},
				Inputs: []executor.File{{Path: "a/b/in.txt", Data: []byte("x")}}})
			syscall.Umask(old)
			if err != nil {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(filepath.Join(tree, "a/b/in.txt")); err != nil || string(b) != "x" {
				t.Errorf("input: %q %v", b, err)
			}
			if p.ConfigDir != filepath.Join(home, ConfigDirName) || len(p.Scrubbed) != 1 || p.Scrubbed[0] != "gone" {
				t.Errorf("populated = %+v", p)
			}
			for _, d := range []string{filepath.Join(home, "tmp"), p.ConfigDir} {
				if st, err := os.Stat(d); err != nil || st.Mode().Perm() != 0o700 {
					t.Errorf("%s: %v %v", d, st, err)
				}
			}
		}
	})
	t.Run("no home", func(t *testing.T) {
		p, err := Populate(PopulateSpec{Tree: t.TempDir()})
		if err != nil || p.ConfigDir != "" {
			t.Errorf("%+v %v", p, err)
		}
	})
	t.Run("input over symlink fails", func(t *testing.T) {
		tree := t.TempDir()
		if err := os.Symlink("elsewhere", filepath.Join(tree, "in.txt")); err != nil {
			t.Fatal(err)
		}
		_, err := Populate(PopulateSpec{Tree: tree, Inputs: []executor.File{{Path: "in.txt", Data: []byte("x")}}})
		if err == nil {
			t.Error("want error")
		}
		if _, err := os.Lstat(filepath.Join(tree, "elsewhere")); err == nil {
			t.Error("write followed the symlink")
		}
	})
	t.Run("scrub of a directory fails", func(t *testing.T) {
		tree := t.TempDir()
		if err := os.Mkdir(filepath.Join(tree, "d"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := Populate(PopulateSpec{Tree: tree, Scrub: []string{"d"}}); err == nil {
			t.Error("want error")
		}
	})
}

func TestMakeHome(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		home := t.TempDir()
		cfg, err := MakeHome(home)
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(home, ConfigDirName); cfg != want {
			t.Errorf("config dir = %q, want %q", cfg, want)
		}
		for _, d := range []string{filepath.Join(home, "tmp"), cfg} {
			st, err := os.Stat(d)
			if err != nil || !st.IsDir() {
				t.Fatalf("%s: not a directory (%v)", d, err)
			}
			if st.Mode().Perm() != 0o700 {
				t.Errorf("%s mode = %o, want 700", d, st.Mode().Perm())
			}
		}
	})
	t.Run("config dir exists", func(t *testing.T) {
		home := t.TempDir()
		if err := os.Mkdir(filepath.Join(home, ConfigDirName), 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := MakeHome(home); err == nil || !strings.Contains(err.Error(), "create config dir") {
			t.Errorf("err = %v, want create config dir", err)
		}
	})
	t.Run("home is a file", func(t *testing.T) {
		home := filepath.Join(t.TempDir(), "f")
		if err := os.WriteFile(home, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := MakeHome(home); err == nil || !strings.Contains(err.Error(), "create home") {
			t.Errorf("err = %v, want create home", err)
		}
	})
}
