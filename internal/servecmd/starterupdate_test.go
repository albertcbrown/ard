package servecmd

import (
	"bytes"
	"context"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
	"github.com/albertcbrown/ard/internal/roles"
)

type starterEnv struct {
	w    *wiring
	fake *fake.Fake
	bare string
	logs *bytes.Buffer
}

// newStarterEnv wires a starterSource to a file:// remote whose main has one
// hand-edited starter file, and the fake GitHub.
func newStarterEnv(t *testing.T, dry bool) *starterEnv {
	t.Helper()
	bare, clone := gittest.NewRemote(t)
	p := filepath.Join(clone, ".ard/scanners/cve/scan")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\n# hand edited\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, clone, "add", "-A")
	gittest.Run(t, clone, "commit", "-q", "-m", "seed")
	gittest.Run(t, clone, "push", "-q", "origin", "main")

	f := fake.New()
	logs := &bytes.Buffer{}
	log := slog.New(slog.NewTextHandler(logs, nil))
	var fx effects.Effects = effects.NewLive(f, gitx.New(""), log)
	if dry {
		dr, err := effects.NewDryRun(effects.DryRunOptions{Log: log, LedgerPath: filepath.Join(t.TempDir(), "l.jsonl"), Staged: gitx.New("").StagedPaths})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = dr.Close() })
		fx = dr
	}
	w := &wiring{Log: log, Reader: f, Effects: fx, Repo: github.Repo{Owner: "o", Name: "r"}, Root: clone, RemoteURL: "file://" + bare, Version: "v-test", DryRun: dry,
		drift: &driftWatch{log: log, version: "v-test"}}
	w.statusIssue.Store(int64(f.SeedIssue(github.Issue{Title: "status", State: github.StateOpen})))
	return &starterEnv{w: w, fake: f, bare: bare, logs: logs}
}

func (e *starterEnv) observeDrift(t *testing.T) {
	t.Helper()
	e.w.drift.Observe(&config.Resolved{SHA: "a", Repo: driftSnapshot(t), Roles: []config.Role{{Kind: config.KindScanner, Name: "cve"}}})
}

func TestStarterUpdateProposesPR(t *testing.T) {
	e := newStarterEnv(t, false)
	e.observeDrift(t)
	s := &starterSource{w: e.w}
	pv, err := s.StarterPreview(context.Background())
	if err != nil || len(pv.Left) != 1 || pv.Left[0].Path != ".ard/scanners/cve/scan" {
		t.Fatalf("preview %+v %v", pv, err)
	}
	line, err := s.StarterConfirm(context.Background(), nil)
	if err != nil || !strings.Contains(line, "opened PR #") {
		t.Fatalf("line %q err %v", line, err)
	}
	if !strings.Contains(e.logs.String(), "starter.update_proposed") {
		t.Errorf("no event:\n%s", e.logs.String())
	}
	if got := gittest.Run(t, e.bare, "show", "ard-init:.ard/scanners/cve/scan"); !strings.Contains(got, "hand edited") {
		t.Errorf("edited file overwritten: %q", got)
	}
	if v := e.w.drift.View(); v.Proposed == 0 {
		t.Errorf("view = %+v, want Proposed set", v)
	}
	// One status comment per drift set; a second run is refused by the branch.
	cs, _ := e.fake.ListComments(context.Background(), int(e.w.statusIssue.Load()), timeZero)
	if len(cs) != 1 || !strings.Contains(cs[0].Body, "Update proposed in") {
		t.Errorf("comments = %+v\n%s", cs, e.logs.String())
	}
	if line, err := s.StarterConfirm(context.Background(), nil); err != nil || !strings.Contains(line, "ard-init exists") {
		t.Errorf("second run: %q %v", line, err)
	}
	if cs, _ := e.fake.ListComments(context.Background(), int(e.w.statusIssue.Load()), timeZero); len(cs) != 1 {
		t.Errorf("comment repeated: %d", len(cs))
	}
}

func TestStarterUpdateDryRun(t *testing.T) {
	e := newStarterEnv(t, true)
	e.observeDrift(t)
	s := &starterSource{w: e.w}
	line, err := s.StarterConfirm(context.Background(), nil)
	if err != nil || !strings.Contains(line, "dry-run") {
		t.Fatalf("line %q err %v", line, err)
	}
	if strings.Contains(gittest.Run(t, e.bare, "branch", "--list"), "ard-init") || len(e.fake.Writes()) != 0 {
		t.Error("dry-run wrote to the remote or GitHub")
	}
	if v := e.w.drift.View(); v.Proposed != 0 {
		t.Errorf("dry-run marked a proposal: %+v", v)
	}
}

func TestStarterUpdateExistingBranch(t *testing.T) {
	e := newStarterEnv(t, false)
	gittest.Run(t, e.bare, "branch", "ard-init", "main")
	n := e.fake.SeedPR(github.PullRequest{Title: "i", HeadRef: "ard-init", BaseRef: "main", State: github.StateOpen, URL: "https://example.test/pr/9"})
	line, err := (&starterSource{w: e.w}).StarterConfirm(context.Background(), nil)
	if err != nil || !strings.Contains(line, "https://example.test/pr/9") || n == 0 {
		t.Fatalf("line %q err %v", line, err)
	}
	if len(e.fake.Writes()) != 0 {
		t.Error("wrote to GitHub")
	}
}

func TestDriftProposedClearsWhenDriftClears(t *testing.T) {
	e := newStarterEnv(t, false)
	e.observeDrift(t)
	e.w.drift.markProposed(3)
	if v := e.w.drift.View(); v.Proposed != 3 || v.Drifted == 0 || len(v.Warn) != 1 || v.Warn[0] != "scanners/cve: scan is behind the starter" {
		t.Fatalf("view %+v", v)
	}
	dir := t.TempDir() // a tree equal to the starter
	err := fs.WalkDir(roles.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, _ := roles.FS.ReadFile(p)
		dst := filepath.Join(dir, ".ard", filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if slices.Contains(roles.ExecutableNames, filepath.Base(p)) {
			mode = 0o755
		}
		return os.WriteFile(dst, data, mode)
	})
	if err != nil {
		t.Fatal(err)
	}
	e.w.drift.Observe(&config.Resolved{SHA: "b", Repo: dir})
	if v := e.w.drift.View(); v.Proposed != 0 {
		t.Errorf("proposed not cleared: %+v %+v", v, e.w.drift.Latest().Files)
	}
}

var timeZero time.Time

func TestClaimCommentOncePerSHA(t *testing.T) {
	w := &driftWatch{}
	if w.claimComment() {
		t.Fatal("claimed with no SHA observed")
	}
	w.lastSHA = "a"
	if !w.claimComment() {
		t.Fatal("first claim for a SHA must succeed")
	}
	if w.claimComment() {
		t.Fatal("second claim for the same SHA must fail")
	}
	w.lastSHA = "b"
	if !w.claimComment() {
		t.Fatal("a new drift set may be claimed again")
	}
}

func TestStarterConfirmReplacesToggledFile(t *testing.T) {
	e := newStarterEnv(t, false)
	e.observeDrift(t)
	s := &starterSource{w: e.w}
	path := ".ard/scanners/cve/scan"
	if _, err := s.StarterConfirm(context.Background(), []string{path}); err != nil {
		t.Fatal(err)
	}
	want, _ := roles.FS.ReadFile("scanners/cve/scan")
	if got := gittest.Run(t, e.bare, "show", "ard-init:"+path); got != string(want) {
		t.Errorf("file is not the starter: %q", got)
	}
	if !strings.Contains(e.logs.String(), "replaced=1") {
		t.Errorf("no replaced count:\n%s", e.logs.String())
	}
}
