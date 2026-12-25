package initcmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

// seedDrift puts the starter on main with one stale file (lock records an
// older hash) and one edited file. It returns their paths.
func seedDrift(t *testing.T, h *harness) (stale, edited string) {
	t.Helper()
	files, _ := starter()
	lock := Lock{Version: "v-old", Files: map[string]string{}}
	seed := map[string]string{GitignorePath: config.LocalConfigPath + "\n"}
	for _, f := range files {
		seed[f.Path] = string(f.Data)
		lock.Files[f.Path] = hashOf(f.Data)
		if f.Path == ".ard/config.yaml" || strings.HasSuffix(f.Path, ".md") || strings.Contains(f.Path, "/scan") {
			continue
		}
		switch {
		case stale == "":
			stale = f.Path
		case edited == "":
			edited = f.Path
		}
	}
	lock.Files[stale] = hashOf([]byte("previous starter\n"))
	seed[stale] = "previous starter\n"
	seed[edited] = "hand edited\n"
	text, _ := lock.Marshal()
	seed[LockPath] = string(text)
	h.commitMain(t, seed)
	return stale, edited
}

func (h *harness) upgradeDeps(t *testing.T, dry bool) UpgradeDeps {
	t.Helper()
	u := UpgradeDeps{Root: h.clone, Repo: github.Repo{Owner: "o", Name: "r"}, Reader: h.fake, RemoteURL: "file://" + h.bare, Version: "v-test", Log: quiet}
	if dry {
		h.ledger = filepath.Join(t.TempDir(), "effects.jsonl")
		dr, err := effects.NewDryRun(effects.DryRunOptions{Log: quiet, LedgerPath: h.ledger, Staged: gitx.New("").StagedPaths})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = dr.Close() })
		u.Effects = dr
	} else {
		u.Effects = effects.NewLive(h.fake, gitx.New(""), quiet)
	}
	return u
}

func TestPlanPreview(t *testing.T) {
	h := newHarness(t)
	stale, edited := seedDrift(t, h)
	pv, err := Plan(context.Background(), h.upgradeDeps(t, false))
	if err != nil {
		t.Fatal(err)
	}
	if len(pv.Update) != 1 || pv.Update[0] != stale {
		t.Errorf("Update = %v, want [%s]", pv.Update, stale)
	}
	if len(pv.Left) != 1 || pv.Left[0].Path != edited || !strings.Contains(pv.Left[0].Diff, "hand edited") {
		t.Errorf("Left = %+v, want %s with a diff", pv.Left, edited)
	}
	if pv.Existing != nil {
		t.Errorf("Existing = %+v", pv.Existing)
	}
	if strings.Contains(h.branches(t), "ard-init") || len(h.fake.Writes()) != 0 {
		t.Error("Plan wrote something")
	}
}

func TestProposeOpensPR(t *testing.T) {
	h := newHarness(t)
	stale, edited := seedDrift(t, h)
	pr, pv, err := Propose(context.Background(), h.upgradeDeps(t, false))
	if err != nil {
		t.Fatal(err)
	}
	if pr.Number == 0 || pv.Files() == 0 {
		t.Fatalf("pr %+v preview %+v", pr, pv)
	}
	got, _ := h.fake.GetPR(context.Background(), pr.Number)
	if got.HeadRef != "ard-init" || got.BaseRef != "main" {
		t.Errorf("PR = %+v", got)
	}
	for _, w := range []string{"<details>", "<code>" + edited + "</code>", "hand edited"} {
		if !strings.Contains(got.Body, w) {
			t.Errorf("body lacks %q:\n%s", w, got.Body)
		}
	}
	diff := gittest.Run(t, h.bare, "diff", "--name-only", "main", "ard-init")
	if !strings.Contains(diff, stale) {
		t.Errorf("diff lacks %s:\n%s", stale, diff)
	}
}

func TestProposeNeverOverwritesEdited(t *testing.T) {
	h := newHarness(t)
	_, edited := seedDrift(t, h)
	if _, _, err := Propose(context.Background(), h.upgradeDeps(t, false)); err != nil {
		t.Fatal(err)
	}
	if got := gittest.Run(t, h.bare, "show", "ard-init:"+edited); got != "hand edited\n" {
		t.Errorf("edited file = %q", got)
	}
	if got := gittest.Run(t, h.bare, "diff", "--name-only", "main", "ard-init"); strings.Contains(got, edited) {
		t.Errorf("branch changes the edited file:\n%s", got)
	}
}

func TestProposeExistingBranch(t *testing.T) {
	for _, withPR := range []bool{true, false} {
		h := newHarness(t)
		seedDrift(t, h)
		gittest.Run(t, h.bare, "branch", "ard-init", "main")
		n := 0
		if withPR {
			n = h.fake.SeedPR(github.PullRequest{Title: "init", HeadRef: "ard-init", BaseRef: "main", State: github.StateOpen, URL: "https://example.test/pr/7"})
		}
		tip := strings.TrimSpace(gittest.Run(t, h.bare, "rev-parse", "ard-init"))
		_, pv, err := Propose(context.Background(), h.upgradeDeps(t, false))
		if !errors.Is(err, ErrBranchExists) || pv.Existing == nil {
			t.Fatalf("err = %v, existing = %+v", err, pv.Existing)
		}
		if pv.Existing.PR != n || (withPR && !strings.Contains(pv.Existing.Message, "https://example.test/pr/7")) ||
			(!withPR && !strings.Contains(pv.Existing.Message, "no open PR")) {
			t.Errorf("existing = %+v (withPR %v)", pv.Existing, withPR)
		}
		if got := strings.TrimSpace(gittest.Run(t, h.bare, "rev-parse", "ard-init")); got != tip {
			t.Error("ard-init moved")
		}
		if w := h.fake.Writes(); len(w) != 0 {
			t.Errorf("writes = %v", w)
		}
		if p, err := Plan(context.Background(), h.upgradeDeps(t, false)); err != nil || p.Existing == nil {
			t.Errorf("Plan = %+v, %v", p, err)
		}
	}
}

func TestProposeDryRun(t *testing.T) {
	h := newHarness(t)
	seedDrift(t, h)
	if _, _, err := Propose(context.Background(), h.upgradeDeps(t, true)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h.branches(t), "ard-init") || len(h.fake.Writes()) != 0 {
		t.Error("dry-run changed the remote")
	}
	data := readFile(t, h.ledger)
	for _, w := range []string{"commit", "push", "createpr"} {
		if !strings.Contains(strings.ToLower(data), w) {
			t.Errorf("ledger lacks %q:\n%s", w, data)
		}
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
