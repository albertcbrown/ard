package local

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
)

const ulidA = "01M9S885KB9SKAYCY5J5WRNHQX"

func shCmd(script string) executor.Command {
	return executor.Command{Path: "/bin/sh", Args: []string{"-c", script}}
}

func TestIsJobEntry(t *testing.T) {
	for _, n := range []string{ulidA, ulidA + ".home", ulidA + "t1", ulidA + "f12", ulidA + "t1.home", ulidA + "f12.home", "lanes"} {
		if !isJobEntry(n) {
			t.Errorf("%q should be a job entry", n)
		}
	}
	for _, n := range []string{"", ".ard", "foo", ulidA + "x", ulidA + "t", ulidA + "t1x", ulidA + ".homes", ulidA + "t.home", ulidA + "t1x.home", ulidA + "t1.home.home", ulidA + ".home.home", "lanes2"} {
		if isJobEntry(n) {
			t.Errorf("%q should not be a job entry", n)
		}
	}
}

func TestHostHomeTilde(t *testing.T) {
	f := newFixture(t)
	h, st := f.run(t, f.job(time.Minute), shCmd(`echo "$HOME"; echo ~`))
	if st.State != executor.Exited {
		t.Fatalf("%+v", st)
	}
	lines := strings.Split(strings.TrimSpace(readFile(t, h.StdoutPath)), "\n")
	if len(lines) != 2 || lines[0] != h.Home || lines[1] != h.Home {
		t.Errorf("HOME lines %v, want %s", lines, h.Home)
	}
}

func TestOutsideWriteFailsJob(t *testing.T) {
	f := newFixture(t)
	var buf bytes.Buffer
	f.l.log = slog.New(slog.NewTextHandler(&buf, nil))
	elsewhere := t.TempDir()
	j := f.job(time.Minute)
	h, err := f.l.Prepare(t.Context(), j)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.l.Cleanup(t.Context(), h, executor.CleanupOptions{}) })
	parent := filepath.Dir(h.Worktree)
	pre := filepath.Join(parent, "preexisting")
	mustOK(t, os.Mkdir(pre, 0o755))
	script := `mkdir -p "$(dirname "$PWD")/.ard/7" && touch "$(dirname "$PWD")/.ard/7/plan.md"` +
		` && ln -s ` + elsewhere + ` "$(dirname "$PWD")/link"` +
		` && mkdir "$(dirname "$PWD")/` + ulidA + `" "$(dirname "$PWD")/` + ulidA + `.home" "$(dirname "$PWD")/lanes"`
	// preexisting is created before Start, so Start's snapshot includes it.
	h, err = f.l.Start(t.Context(), h, shCmd(script))
	if err != nil {
		t.Fatal(err)
	}
	st, err := executor.WaitFor(t.Context(), f.l, h, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(parent, ".ard"), filepath.Join(parent, "link")}
	if strings.Join(st.OutsideWrites, ",") != strings.Join(want, ",") {
		t.Fatalf("OutsideWrites %v, want %v", st.OutsideWrites, want)
	}
	for _, p := range want {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("%s not removed", p)
		}
	}
	for _, p := range []string{pre, elsewhere, filepath.Join(parent, ulidA), filepath.Join(parent, ulidA+".home"), filepath.Join(parent, "lanes")} {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("%s should survive: %v", p, err)
		}
	}
	if !strings.Contains(buf.String(), "executor.outside_write") {
		t.Errorf("log %q", buf.String())
	}
}

func TestOutsideWriteCleanJob(t *testing.T) {
	f := newFixture(t)
	_, st := f.run(t, f.job(time.Minute), shCmd("touch ok.txt"))
	if len(st.OutsideWrites) != 0 {
		t.Errorf("OutsideWrites %v", st.OutsideWrites)
	}
}

func TestDockerJobNoSnapshot(t *testing.T) {
	f := newFixture(t)
	h := executor.Handle{Kind: "docker", Worktree: filepath.Join(t.TempDir(), "x")}
	if f.l.snapshotWorkDir(h) != nil || f.l.outsideWrites(h, map[string]struct{}{}) != nil {
		t.Error("docker handle must not be checked")
	}
}

func TestOwnEntryExactForms(t *testing.T) {
	id := "JOB1"
	for _, n := range []string{id, id + ".home", id + "t2", id + "f3"} {
		if !ownEntry(n, id) {
			t.Errorf("%q should be own", n)
		}
	}
	for _, n := range []string{id + "x", id + ".grandchild", "JOB2", ""} {
		if ownEntry(n, id) {
			t.Errorf("%q should not be own", n)
		}
	}
}
