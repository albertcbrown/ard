package reaper

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/executor/workspace"
)

// sweepExec adds a real work directory to fakeExec.
type sweepExec struct {
	*fakeExec
	dir string
	now func() time.Time
}

func (s sweepExec) WorkEntries(context.Context) ([]executor.WorkEntry, error) {
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var out []executor.WorkEntry
	for _, e := range ents {
		st, _ := e.Info()
		out = append(out, executor.WorkEntry{Name: e.Name(), Path: filepath.Join(s.dir, e.Name()), ModTime: st.ModTime()})
	}
	return out, nil
}

func (s sweepExec) RemoveWorkEntry(_ context.Context, e executor.WorkEntry) error {
	return workspace.RemoveAllWritable(e.Path)
}

func TestSweepOrphans(t *testing.T) {
	const orphan = "01M83ZSXRK7C28932RRA96PGNE" // no job row
	type tc struct {
		name   string
		setup  func(h *harness) string // returns the job id whose entries are checked
		dry    bool
		recent bool
		want   bool // entries removed
	}
	ended := func(h *harness, issue int, keepFor time.Duration) string {
		sj, _ := h.startJob(issue)
		if err := h.store.Complete(context.Background(), sj.ID, nil); err != nil {
			h.t.Fatal(err)
		}
		if keepFor > 0 {
			if err := h.store.ExtendKeep(context.Background(), sj.ID, h.clk.t.Add(keepFor)); err != nil {
				h.t.Fatal(err)
			}
		}
		return sj.ID
	}
	tests := []tc{
		{"orphan step home without row", func(*harness) string { return orphan }, false, false, true},
		{"orphan dry-run keeps", func(*harness) string { return orphan }, true, false, false},
		{"orphan newer than grace kept", func(*harness) string { return orphan }, false, true, false},
		{"running job kept", func(h *harness) string { sj, _ := h.startJob(201); return sj.ID }, false, false, false},
		{"ended, not cleaned kept", func(h *harness) string { return ended(h, 202, 0) }, false, false, false},
		{"cleaned and past retention removed", func(h *harness) string {
			id := ended(h, 203, 0)
			if err := h.store.MarkCleaned(context.Background(), id); err != nil {
				h.t.Fatal(err)
			}
			return id
		}, false, false, true},
		{"cleaned but keep_until in the future kept", func(h *harness) string {
			id := ended(h, 204, 72*time.Hour)
			if err := h.store.MarkCleaned(context.Background(), id); err != nil {
				h.t.Fatal(err)
			}
			return id
		}, false, false, false},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			id := c.setup(h)
			h.clk.add(48 * time.Hour)
			work := t.TempDir()
			names := []string{id, id + ".home", id + "t1", id + "f2.home"}
			var paths []string
			for _, n := range names {
				p := filepath.Join(work, n)
				mod := filepath.Join(p, "mod", "pkg")
				if err := os.MkdirAll(mod, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(mod, "f.go"), []byte("x"), 0o444); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(mod, 0o555); err != nil { // read-only module cache
					t.Fatal(err)
				}
				paths = append(paths, p)
			}
			t.Cleanup(func() {
				for _, p := range paths {
					if err := workspace.RemoveAllWritable(p); err != nil {
						t.Errorf("cleanup %s: %v", p, err)
					}
				}
			})
			// Entries that are not job entries are never touched.
			for _, n := range []string{"lanes", "notes.txt", id + "x1"} {
				if err := os.MkdirAll(filepath.Join(work, n), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			old := h.clk.t.Add(-3 * time.Hour)
			if c.recent {
				old = h.clk.t
			}
			ents, _ := os.ReadDir(work)
			for _, e := range ents {
				_ = os.Chtimes(filepath.Join(work, e.Name()), old, old)
			}
			h.r.d.Executor = sweepExec{fakeExec: h.ex, dir: work}
			if c.dry {
				h.r.d.Effects = dryEffects{h.r.d.Effects}
			}
			if errs := h.r.sweepOrphans(context.Background()); len(errs) != 0 {
				t.Fatalf("sweep: %v", errs)
			}
			for _, p := range paths {
				_, err := os.Stat(p)
				if gone := err != nil; gone != c.want {
					t.Errorf("%s removed = %v, want %v", filepath.Base(p), gone, c.want)
				}
			}
			for _, n := range []string{"lanes", "notes.txt", id + "x1"} {
				if _, err := os.Stat(filepath.Join(work, n)); err != nil {
					t.Errorf("%s must stay: %v", n, err)
				}
			}
		})
	}
}

func TestSweepSkipsHeldSlot(t *testing.T) {
	h := newHarness(t)
	sj, _ := h.startJob(210)
	h.own(sj)
	if err := h.store.Complete(context.Background(), sj.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := h.store.MarkCleaned(context.Background(), sj.ID); err != nil {
		t.Fatal(err)
	}
	h.clk.add(48 * time.Hour)
	work := t.TempDir()
	p := filepath.Join(work, sj.ID+".home")
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	old := h.clk.t.Add(-3 * time.Hour)
	_ = os.Chtimes(p, old, old)
	h.r.d.Executor = sweepExec{fakeExec: h.ex, dir: work}
	h.r.sweepOrphans(context.Background())
	if _, err := os.Stat(p); err != nil {
		t.Error("home of a job holding a pool slot was removed")
	}
}
