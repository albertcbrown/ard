package jobpre

import (
	"context"
	"encoding/base64"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/executor/workspace"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
	"github.com/albertcbrown/ard/internal/jobpod"
)

type fixture struct {
	base, secret string
	baseSHA      string
	roleSHA      string
	scSHA        string
	root         string
}

func commit(t *testing.T, dir, msg string) string {
	gittest.Run(t, dir, "add", "-A")
	gittest.Run(t, dir, "commit", "-m", msg)
	return strings.TrimSpace(gittest.Run(t, dir, "rev-parse", "HEAD"))
}

func write(t *testing.T, p, s string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), mode); err != nil {
		t.Fatal(err)
	}
}

// newFixture builds file remotes o/r.git and o/side.git and redirects paths.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	f := &fixture{root: root, base: filepath.Join(root, "remote"), secret: filepath.Join(root, "secret")}
	seed := filepath.Join(root, "seed")
	gittest.Run(t, root, "init", "--initial-branch=main", seed)
	write(t, filepath.Join(seed, "a.txt"), "a", 0o644)
	write(t, filepath.Join(seed, "run.sh"), "#!/bin/sh", 0o755)
	write(t, filepath.Join(seed, "scrub.txt"), "x", 0o644)
	write(t, filepath.Join(seed, "roles/eng/prompt.md"), "v1", 0o644)
	if err := os.Symlink("a.txt", filepath.Join(seed, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.txt", filepath.Join(seed, "in.txt")); err != nil {
		t.Fatal(err)
	}
	f.baseSHA = commit(t, seed, "base")
	write(t, filepath.Join(seed, "roles/eng/prompt.md"), "v2", 0o644)
	f.roleSHA = commit(t, seed, "role")
	r := filepath.Join(f.base, "o", "r.git")
	if err := os.MkdirAll(r, 0o755); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, r, "init", "--bare", "--initial-branch=main", ".")
	gittest.Run(t, seed, "push", r, "main")
	gittest.Run(t, r, "config", "uploadpack.allowAnySHA1InWant", "true")

	sc := filepath.Join(root, "sc")
	gittest.Run(t, root, "init", "--initial-branch=main", sc)
	write(t, filepath.Join(sc, "doc.md"), "sidecar", 0o644)
	f.scSHA = commit(t, sc, "sc")
	sr := filepath.Join(f.base, "o", "side.git")
	if err := os.MkdirAll(sr, 0o755); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, sr, "init", "--bare", "--initial-branch=main", ".")
	gittest.Run(t, sc, "push", sr, "main")
	gittest.Run(t, sr, "config", "uploadpack.allowAnySHA1InWant", "true")

	paths = pathSet{
		secretDir: f.secret,
		ctl:       filepath.Join(root, "ctl"),
		work:      filepath.Join(root, "work"),
		job:       filepath.Join(root, "job"),
		bin:       filepath.Join(root, "bin"),
		agentBin:  filepath.Join(root, "bin", "ard"),
		termLog:   filepath.Join(root, "term"),
		role:      filepath.Join(root, "job", "role"),
		sidecar:   filepath.Join(root, "job", "sidecar"),
		history:   filepath.Join(root, "job", "history"),
	}
	for _, d := range []string{paths.ctl, paths.job, paths.bin, f.secret} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { paths = pathSet{}; workspace.ChmodWritable(root) })
	t.Setenv("HOME", root)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "")
	t.Setenv("GIT_CONFIG_GLOBAL", "")
	old := syscall.Umask(0o022)
	t.Cleanup(func() { syscall.Umask(old) })
	return f
}

func (f *fixture) manifest(t *testing.T, mod func(*jobpod.Manifest, *fixture)) {
	t.Helper()
	m := jobpod.Manifest{
		V: 1, Repo: "o/r", BaseSHA: f.baseSHA,
		Role: jobpod.Source{Repo: "o/r", SHA: f.roleSHA, Path: "roles/eng"},
	}
	if mod != nil {
		mod(&m, f)
	}
	b, err := jobpod.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.secret, jobpod.ItemManifest), string(b), 0o440)
	write(t, filepath.Join(f.secret, jobpod.ItemGitAccess), "tok-secret\n", 0o440)
}

func (f *fixture) run(base string) error {
	return Run(context.Background(), &cli.Env{}, cli.JobPreOpts{Deadline: time.Now().Add(time.Minute), GitBase: base})
}

func exitCode(err error) int {
	var ee *cli.ExitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	return 0
}

func TestPre(t *testing.T) {
	tests := []struct {
		name     string
		mod      func(*jobpod.Manifest, *fixture)
		base     string // "" = file remote
		wantExit int
		check    func(t *testing.T, f *fixture)
	}{
		{"scrub dirs", func(m *jobpod.Manifest, f *fixture) {
			m.ScrubDirs = []string{"roles"}
		}, "", 0, func(t *testing.T, f *fixture) {
			if _, err := os.Lstat(filepath.Join(paths.work, "roles")); err == nil {
				t.Error("scrubbed dir present")
			}
		}},
		{"full layout", func(m *jobpod.Manifest, f *fixture) {
			m.Sidecar = &jobpod.Source{Repo: "o/side", SHA: f.scSHA}
			m.Scrub = []string{"scrub.txt"}
			m.Inputs = []executor.File{{Path: "sub/input.txt", Data: []byte("in")}}
		}, "", 0, func(t *testing.T, f *fixture) {
			if st, err := os.Stat(filepath.Join(paths.work, "run.sh")); err != nil || st.Mode().Perm()&0o100 == 0 {
				t.Errorf("exec bit: %v %v", st, err)
			}
			if d, err := os.Readlink(filepath.Join(paths.work, "link")); err != nil || d != "a.txt" {
				t.Errorf("symlink %q %v", d, err)
			}
			if _, err := os.Lstat(filepath.Join(paths.work, ".git")); err == nil {
				t.Error(".git in tree")
			}
			if _, err := os.Stat(filepath.Join(paths.work, "scrub.txt")); err == nil {
				t.Error("scrubbed file present")
			}
			if b, _ := os.ReadFile(filepath.Join(paths.work, "sub/input.txt")); string(b) != "in" {
				t.Errorf("input = %q", b)
			}
			if b, _ := os.ReadFile(filepath.Join(paths.work, "roles/eng/prompt.md")); string(b) != "v1" {
				t.Errorf("tree not at BaseSHA: %q", b)
			}
			if b, _ := os.ReadFile(filepath.Join(paths.role, "prompt.md")); string(b) != "v2" {
				t.Errorf("role not from Role.SHA: %q", b)
			}
			if b, _ := os.ReadFile(filepath.Join(paths.sidecar, "doc.md")); string(b) != "sidecar" {
				t.Errorf("sidecar = %q", b)
			}
			if st, _ := os.Stat(paths.work); st.Mode().Perm()&0o070 != 0o070 || st.Mode()&os.ModeSetgid == 0 {
				t.Errorf("work dir mode %v", st.Mode())
			}
			if st, _ := os.Stat(filepath.Join(paths.work, "a.txt")); st.Mode().Perm()&0o020 == 0 {
				t.Errorf("file not group-writable: %v", st.Mode())
			}
			if st, _ := os.Stat(filepath.Join(paths.role, "prompt.md")); st.Mode().Perm()&0o222 != 0 {
				t.Errorf("role writable: %v", st.Mode())
			}
			if _, err := os.Stat(filepath.Join(paths.job, "home")); err == nil {
				t.Error("pre made a home")
			}
			// The role is staged on the job volume (a rename from ctl would be
			// cross-device in a pod) and the staging dir is removed.
			for _, d := range []string{filepath.Join(paths.job, ".role-x"), filepath.Join(paths.ctl, "role-x")} {
				if _, err := os.Lstat(d); err == nil {
					t.Errorf("role staging dir %s left behind", d)
				}
			}
			if st, err := os.Stat(paths.agentBin); err != nil || st.Mode().Perm() != 0o755 {
				t.Errorf("binary: %v %v", st, err)
			}
		}},
		{"read only tree", func(m *jobpod.Manifest, f *fixture) { m.ReadOnly = true }, "", 0, func(t *testing.T, f *fixture) {
			if st, _ := os.Stat(filepath.Join(paths.work, "a.txt")); st.Mode().Perm()&0o222 != 0 {
				t.Errorf("tree writable: %v", st.Mode())
			}
		}},
		{"history", func(m *jobpod.Manifest, f *fixture) { m.History = true }, "", 0, func(t *testing.T, f *fixture) {
			if _, err := os.Stat(filepath.Join(paths.history, "HEAD")); err != nil {
				t.Error(err)
			}
		}},
		{"missing base sha", func(m *jobpod.Manifest, f *fixture) { m.BaseSHA = strings.Repeat("1", 40) }, "", 3, func(t *testing.T, f *fixture) {
			if b, _ := os.ReadFile(paths.termLog); len(b) == 0 {
				t.Error("no termination message")
			}
		}},
		{"input over symlink", func(m *jobpod.Manifest, f *fixture) {
			m.Inputs = []executor.File{{Path: "in.txt", Data: []byte("x")}}
		}, "", 3, nil},
		{"role repo mismatch", func(m *jobpod.Manifest, f *fixture) { m.Role.Repo = "o/side" }, "", 3, nil},
		{"transient fetch failure", nil, "file:///nonexistent-dir", 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.manifest(t, tt.mod)
			base := tt.base
			if base == "" {
				base = "file://" + f.base
			}
			err := f.run(base)
			if got := exitCode(err); got != tt.wantExit {
				t.Fatalf("exit = %d (%v), want %d", got, err, tt.wantExit)
			}
			if err != nil && strings.Contains(err.Error(), "tok-secret") {
				t.Error("error leaks the token")
			}
			if tt.check != nil {
				tt.check(t, f)
			}
		})
	}
}

func TestPreBadSecrets(t *testing.T) {
	f := newFixture(t)
	f.manifest(t, nil)
	if err := os.Remove(filepath.Join(f.secret, jobpod.ItemManifest)); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.secret, jobpod.ItemManifest), "{", 0o440)
	if got := exitCode(f.run("file://" + f.base)); got != 3 {
		t.Errorf("bad manifest exit = %d", got)
	}
	if err := os.Remove(filepath.Join(f.secret, jobpod.ItemManifest)); err != nil {
		t.Fatal(err)
	}
	if got := exitCode(f.run("file://" + f.base)); got != 3 {
		t.Errorf("unreadable manifest exit = %d", got)
	}
	big := make([]byte, jobpod.MaxManifestBytes+1)
	write(t, filepath.Join(f.secret, jobpod.ItemManifest), string(big), 0o440)
	if got := exitCode(f.run("file://" + f.base)); got != 3 {
		t.Errorf("oversize manifest exit = %d", got)
	}
}

// TestPreTokenNotInArgv puts a fake git first on PATH. It records argv and
// env separately, then runs the real git.
func TestPreTokenNotInArgv(t *testing.T) {
	f := newFixture(t)
	f.manifest(t, nil)
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip(err)
	}
	bin := t.TempDir()
	argvLog, envLog := filepath.Join(bin, "argv"), filepath.Join(bin, "env")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + argvLog + "\nenv >> " + envLog + "\nexec " + real + " \"$@\"\n"
	write(t, filepath.Join(bin, "git"), script, 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	if err := f.run("file://" + f.base); err != nil {
		t.Fatal(err)
	}
	argv, _ := os.ReadFile(argvLog)
	env, _ := os.ReadFile(envLog)
	cred := base64.StdEncoding.EncodeToString([]byte("x-access-token:tok-secret"))
	if len(argv) == 0 {
		t.Fatal("fake git was not used")
	}
	for _, form := range []string{"tok-secret", cred} {
		if strings.Contains(string(argv), form) {
			t.Errorf("token form %q in argv", form)
		}
	}
	if !strings.Contains(string(env), cred) {
		t.Error("token not passed through the environment")
	}
}

// TestChmodAdd: a mode that already has the bits is left alone (the pod's
// root-owned emptyDir mount points), otherwise the bits are added.
func TestChmodAdd(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode, bits fs.FileMode
		want       fs.FileMode
	}{
		{"dir gains g+rwxs", 0o755, 0o070 | fs.ModeSetgid, 0o775 | fs.ModeSetgid},
		{"dir already g+rwxs", 0o777 | fs.ModeSetgid, 0o070 | fs.ModeSetgid, 0o777 | fs.ModeSetgid},
		{"file gains g+rw", 0o644, 0o060, 0o664},
		{"file already g+rw", 0o664, 0o060, 0o664},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "x")
			if err := os.Mkdir(p, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(p, tc.mode); err != nil {
				t.Fatal(err)
			}
			st, _ := os.Stat(p)
			if err := chmodAdd(p, st.Mode(), tc.bits); err != nil {
				t.Fatal(err)
			}
			st, _ = os.Stat(p)
			if got := st.Mode().Perm() | st.Mode()&fs.ModeSetgid; got != tc.want {
				t.Errorf("mode = %v, want %v", got, tc.want)
			}
		})
	}
	// Already satisfied: no chmod at all, so a path that cannot be changed is fine.
	if err := chmodAdd("/nonexistent/x", 0o777|fs.ModeSetgid, 0o070|fs.ModeSetgid); err != nil {
		t.Errorf("chmodAdd with the bits present called chmod: %v", err)
	}
}

// mountRoots makes dirs look like a pod's emptyDir mount points to pre: mode
// 02777, not owned by this process, and every chmod on them fails with EPERM,
// as it does for pre's non-root uid in a pod. It returns the chmods tried on them.
func mountRoots(t *testing.T, dirs ...string) *[]string {
	t.Helper()
	isRoot := map[string]bool{}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(d, 0o777|fs.ModeSetgid); err != nil {
			t.Fatal(err)
		}
		isRoot[filepath.Clean(d)] = true
	}
	var tried []string
	oldChmod, oldOwned := chmod, owned
	chmod = func(p string, m fs.FileMode) error {
		if isRoot[filepath.Clean(p)] {
			tried = append(tried, p)
			return &fs.PathError{Op: "chmod", Path: p, Err: syscall.EPERM}
		}
		return os.Chmod(p, m)
	}
	owned = func(fi fs.FileInfo) bool {
		for d := range isRoot {
			if st, err := os.Stat(d); err == nil && os.SameFile(st, fi) {
				return false
			}
		}
		return true
	}
	t.Cleanup(func() { chmod, owned = oldChmod, oldOwned })
	return &tried
}

// TestPreOnMountPoints runs pre with /work and /job as mount points it cannot
// chmod, as in a pod, for a writable and a read-only manifest (#556).
func TestPreOnMountPoints(t *testing.T) {
	for _, ro := range []bool{false, true} {
		t.Run(map[bool]string{false: "writable", true: "read only"}[ro], func(t *testing.T) {
			f := newFixture(t)
			tried := mountRoots(t, paths.work, paths.job)
			f.manifest(t, func(m *jobpod.Manifest, f *fixture) { m.ReadOnly = ro })
			if err := f.run("file://" + f.base); err != nil {
				t.Fatalf("pre failed on mount points: %v", err)
			}
			if len(*tried) > 0 {
				t.Errorf("pre tried to chmod the mount points %v", *tried)
			}
			// A chmod that bypasses the hook would succeed here (the test owns the
			// dirs) but fail in a pod: the mount points must keep their mode.
			for _, d := range []string{paths.work, paths.job} {
				if st, _ := os.Stat(d); st.Mode()&(fs.ModePerm|fs.ModeSetgid) != 0o777|fs.ModeSetgid {
					t.Errorf("mount point %s changed to %v", d, st.Mode())
				}
			}
			st, err := os.Stat(filepath.Join(paths.work, "a.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if writable := st.Mode().Perm()&0o222 != 0; writable == ro {
				t.Errorf("a.txt mode %v with read only = %v", st.Mode(), ro)
			}
			if st, _ := os.Stat(filepath.Join(paths.role, "prompt.md")); st.Mode().Perm()&0o222 != 0 {
				t.Errorf("role writable: %v", st.Mode())
			}
		})
	}
}

// TestLockReadOnly: everything under the root loses write permission; the
// root too when this process owns it, and never a chmod that changes nothing.
func TestLockReadOnly(t *testing.T) {
	for _, mount := range []bool{false, true} {
		t.Run(map[bool]string{false: "owned root", true: "mount point root"}[mount], func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "w")
			write(t, filepath.Join(root, "sub", "f.txt"), "x", 0o644)
			write(t, filepath.Join(root, "ro.txt"), "x", 0o444)
			t.Cleanup(func() { workspace.ChmodWritable(root) })
			var tried *[]string
			if mount {
				tried = mountRoots(t, root)
			}
			if err := lockReadOnly(root); err != nil {
				t.Fatalf("lockReadOnly: %v", err)
			}
			for _, p := range []string{"sub", "sub/f.txt", "ro.txt"} {
				if st, _ := os.Stat(filepath.Join(root, p)); st.Mode().Perm()&0o222 != 0 {
					t.Errorf("%s still writable: %v", p, st.Mode())
				}
			}
			st, _ := os.Stat(root)
			if mount {
				if len(*tried) > 0 || st.Mode().Perm() != 0o777 {
					t.Errorf("mount point root chmodded (%v), mode %v", *tried, st.Mode())
				}
			} else if st.Mode().Perm()&0o222 != 0 {
				t.Errorf("owned root still writable: %v", st.Mode())
			}
		})
	}
}

// TestPreChmodsThroughHook keeps every chmod in pre.go behind the chmod
// variable, so TestPreOnMountPoints sees it: a direct os.Chmod or
// workspace.ChmodReadOnly call would chmod a pod's mount point unseen.
func TestPreChmodsThroughHook(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "pre.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok {
				switch name := x.Name + "." + sel.Sel.Name; name {
				case "os.Chmod", "os.Lchmod", "syscall.Chmod", "workspace.ChmodReadOnly":
					t.Errorf("%s: pre calls %s directly; use chmod or lockReadOnly", fset.Position(call.Pos()), name)
				}
			}
		}
		return true
	})
}
