package initcmd

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/configcmd"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/github/fake"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

type harness struct {
	bare, clone string
	fake        *fake.Fake
	opened      bool
	dry         bool
	ledger      string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	bare, clone := gittest.NewRemote(t)
	h := &harness{bare: bare, clone: clone, fake: fake.New()}
	h.commitMain(t, map[string]string{"go.mod": "module example.com/x\n"}) // a Go tree: every starter role is written
	return h
}

func (h *harness) env(dry bool) (*cli.Env, cli.InitOpts, *bytes.Buffer) {
	var out bytes.Buffer
	h.dry = dry
	return &cli.Env{
		Globals: cli.Globals{ConfigPath: filepath.Join(h.clone, ".ard", "config.yaml"), DryRun: dry},
		Log:     quiet, Stdout: &out, Stderr: &bytes.Buffer{},
	}, cli.InitOpts{Version: "v-test"}, &out
}

func (h *harness) open(t *testing.T) func(context.Context, string) (deps, error) {
	return func(context.Context, string) (deps, error) {
		h.opened = true
		d := deps{Repo: github.Repo{Owner: "o", Name: "r"}, Reader: h.fake, RemoteURL: "file://" + h.bare}
		if h.dry {
			h.ledger = filepath.Join(t.TempDir(), "effects.jsonl")
			dr, err := effects.NewDryRun(effects.DryRunOptions{Log: quiet, LedgerPath: h.ledger, Staged: gitx.New("").StagedPaths})
			if err != nil {
				return deps{}, err
			}
			d.Effects, d.Close = dr, dr.Close
		} else {
			d.Effects = effects.NewLive(h.fake, gitx.New(""), quiet)
		}
		return d, nil
	}
}

func (h *harness) run(t *testing.T, dry bool) (string, error) {
	t.Helper()
	e, o, out := h.env(dry)
	err := run(context.Background(), e, o, h.open(t))
	return out.String(), err
}

// commitMain adds files to main and pushes it.
func (h *harness) commitMain(t *testing.T, files map[string]string) {
	t.Helper()
	for rel, data := range files {
		p := filepath.Join(h.clone, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o644)
		if b := filepath.Base(rel); b == "scan" || b == "aid" {
			mode = 0o755
		}
		if err := os.WriteFile(p, []byte(data), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
	}
	gittest.Run(t, h.clone, "add", "-A")
	gittest.Run(t, h.clone, "commit", "-q", "-m", "seed")
	gittest.Run(t, h.clone, "push", "-q", "origin", "main")
}

func (h *harness) branches(t *testing.T) string {
	return strings.TrimSpace(gittest.Run(t, h.bare, "branch", "--list"))
}

func (h *harness) tree(t *testing.T, ref string) []string {
	t.Helper()
	out := strings.Fields(gittest.Run(t, h.bare, "ls-tree", "-r", "--name-only", ref))
	sort.Strings(out)
	return out
}

// snapshot maps every non-.git file of dir to its contents.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			m[rel+"/"] = ""
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		m[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var starterTree = []string{".ard/PRODUCT.md", ".ard/TECH_STACK.md", ".ard/VISION.md", ".ard/agents/main/prompt.txt", ".ard/agents/main/rules.md", ".ard/config.yaml", ".ard/reviewers/eng-review/prompt.txt", ".ard/reviewers/license-review/allowlist.txt", ".ard/reviewers/license-review/prompt.txt", ".ard/reviewers/product-manager-review/prompt.txt", ".ard/reviewers/security-review/Dockerfile", ".ard/reviewers/security-review/aid", ".ard/reviewers/security-review/normalize.jq", ".ard/reviewers/security-review/prompt.txt", ".ard/reviewers/security-review/rules/security.yml", ".ard/scanners/architecture/prompt.txt", ".ard/scanners/cve/Dockerfile", ".ard/scanners/cve/merge.jq", ".ard/scanners/cve/scan", ".ard/scanners/docs/Dockerfile", ".ard/scanners/docs/docscan.go", ".ard/scanners/docs/scan", ".ard/scanners/error-codes/Dockerfile", ".ard/scanners/error-codes/errcodes.jq", ".ard/scanners/error-codes/scan", ".ard/scanners/lint/Dockerfile", ".ard/scanners/lint/normalize.jq", ".ard/scanners/lint/scan", ".ard/scanners/lts/Dockerfile", ".ard/scanners/lts/cargo.jq", ".ard/scanners/lts/cargodeps.jq", ".ard/scanners/lts/composer-packagist.jq", ".ard/scanners/lts/composer.jq", ".ard/scanners/lts/eol.jq", ".ard/scanners/lts/gemlock.jq", ".ard/scanners/lts/gomod.jq", ".ard/scanners/lts/gradle.jq", ".ard/scanners/lts/gradlescript.jq", ".ard/scanners/lts/maven.jq", ".ard/scanners/lts/mavenlatest.jq", ".ard/scanners/lts/npm.jq", ".ard/scanners/lts/npmlock.jq", ".ard/scanners/lts/nuget.jq", ".ard/scanners/lts/nugetlatest.jq", ".ard/scanners/lts/outdated.jq", ".ard/scanners/lts/products.json", ".ard/scanners/lts/pylock.jq", ".ard/scanners/lts/pymanifest.jq", ".ard/scanners/lts/pypi.jq", ".ard/scanners/lts/refs.jq", ".ard/scanners/lts/rubygems.jq", ".ard/scanners/lts/scan", ".ard/scanners/missing-tests/Dockerfile", ".ard/scanners/missing-tests/missingtests.go", ".ard/scanners/missing-tests/scan", ".ard/scanners/trufflehog-history/Dockerfile", ".ard/scanners/trufflehog-history/exclude-paths", ".ard/scanners/trufflehog-history/findings.jq", ".ard/scanners/trufflehog-history/history", ".ard/scanners/trufflehog-history/scan", ".ard/scanners/trufflehog/Dockerfile", ".ard/scanners/trufflehog/exclude-paths", ".ard/scanners/trufflehog/findings.jq", ".ard/scanners/trufflehog/scan", ".ard/triage/architect/prompt.txt", ".ard/triage/designer/prompt.txt", ".ard/triage/documentation-planner/prompt.txt", ".ard/triage/engineer/prompt.txt", ".ard/triage/lead/prompt.txt", ".ard/triage/product-manager/prompt.txt", ".ard/workers/engineer/prompt.txt"}

func TestInitOpensPR(t *testing.T) {
	t.Setenv("ARD_AGENT_IMAGE", "")
	h := newHarness(t)
	before := snapshot(t, h.clone)
	out, err := h.run(t, false)
	if err != nil {
		t.Fatal(err)
	}
	wantTree := append(slices.Clone(starterTree), LockPath, GitignorePath, "go.mod")
	slices.Sort(wantTree)
	if got := h.tree(t, "ard-init"); !reflect.DeepEqual(got, wantTree) {
		t.Errorf("ard-init tree = %v, want %v", got, wantTree)
	}
	if got := strings.TrimSpace(gittest.Run(t, h.bare, "ls-tree", "-r", "ard-init", "--", ".ard/scanners/cve/scan")); !strings.HasPrefix(got, "100755 ") {
		t.Errorf("scan = %q, want mode 100755", got)
	}
	if got := strings.TrimSpace(gittest.Run(t, h.bare, "ls-tree", "-r", "ard-init", "--", ".ard/scanners/docs/scan")); !strings.HasPrefix(got, "100755 ") {
		t.Errorf("docs scan = %q, want mode 100755", got)
	}
	if got := strings.TrimSpace(gittest.Run(t, h.bare, "ls-tree", "-r", "ard-init", "--", ".ard/scanners/lint/scan")); !strings.HasPrefix(got, "100755 ") {
		t.Errorf("lint scan = %q, want mode 100755", got)
	}
	if !reflect.DeepEqual(snapshot(t, h.clone), before) {
		t.Error("the working tree changed")
	}
	if n := strings.TrimSpace(gittest.Run(t, h.bare, "rev-list", "--count", "main")); n != "2" {
		t.Errorf("main has %s commits, want 2", n)
	}

	t.Setenv("ARD_AGENT_IMAGE", "sha256:"+strings.Repeat("0", 64))
	// Done when: ard config check passes on the proposed branch.
	gittest.Run(t, h.clone, "fetch", "-q", "origin", "+refs/heads/ard-init:refs/ard/upstream/ard-init")
	ce := &cli.Env{Globals: cli.Globals{ConfigPath: filepath.Join(h.clone, ".ard", "config.yaml")}, Log: quiet, Stdout: io.Discard, Stderr: &bytes.Buffer{}}
	if err := configcmd.Check(context.Background(), ce, cli.ConfigCheckOpts{Ref: "refs/ard/upstream/ard-init"}); err != nil {
		t.Fatalf("config check on ard-init: %v", err)
	}
	cres, err := loadStarter(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cres.Intake != (config.Intake{Mode: config.IntakeLabel}) {
		t.Errorf("intake = %+v", cres.Intake)
	}
	cve, _ := cres.Role(config.KindScanner, "cve")
	if cve.Every != 6*time.Hour || cve.MaxOpen != 10 || cve.GroupSize != 1 || !cve.Autoclose {
		t.Errorf("cve = %+v", cve)
	}
	docs, _ := cres.Role(config.KindScanner, "docs")
	if docs.Every != 72*time.Hour || docs.MaxOpen != 3 || docs.GroupSize != 10 || !docs.Autoclose {
		t.Errorf("docs = %+v", docs)
	}
	lint, ok := cres.Role(config.KindScanner, "lint")
	if !ok || lint.Every != 24*time.Hour || lint.MaxOpen != 20 || lint.GroupSize != 20 || !lint.Autoclose {
		t.Errorf("lint = %+v", lint)
	}

	prs, err := h.fake.ListPRs(context.Background(), github.ListPRsOpts{})
	if err != nil || len(prs) != 1 {
		t.Fatalf("prs = %v, %v", prs, err)
	}
	pr := prs[0]
	if pr.HeadRef != "ard-init" || pr.BaseRef != "main" || pr.Draft {
		t.Errorf("pr = %+v", pr)
	}
	for _, s := range []string{".ard/agents/` to `merge.protected_paths", "bot-commits.yml", "ARD_BOT_LOGIN", "Squash and merge", ".ard/scanners/cve/scan", ".ard/scanners/error-codes/Dockerfile", ".ard/scanners/error-codes/errcodes.jq", ".ard/scanners/error-codes/scan", ".ard/scanners/trufflehog/scan", "delete `.ard/scanners/trufflehog/`", "delete `.ard/scanners/architecture/`", ".ard/triage/lead/prompt.txt", ".ard/triage/engineer/prompt.txt", ".ard/workers/engineer/prompt.txt", ".ard/reviewers/eng-review/prompt.txt", ".ard/reviewers/security-review/prompt.txt", ".ard/reviewers/product-manager-review/prompt.txt"} {
		if !strings.Contains(pr.Body, s) {
			t.Errorf("PR body lacks %q:\n%s", s, pr.Body)
		}
	}
	if strings.Contains(pr.Body, "@") || strings.Contains(strings.ToLower(pr.Body), "closes") {
		t.Errorf("PR body has a mention or closing keyword:\n%s", pr.Body)
	}
	if have, err := h.fake.ListLabels(context.Background()); err != nil || len(have) != 0 {
		t.Errorf("init must not sync labels: %v, %v", have, err)
	}
	if !strings.Contains(pr.Body, "The lint scanner fails until you commit `.ard/scanners/lint/baseline`") {
		t.Errorf("PR body lacks the lint baseline bullet:\n%s", pr.Body)
	}
	for _, s := range []string{"## Needs an agent image", "- `reviewers/security-review`"} {
		if !strings.Contains(pr.Body, s) {
			t.Errorf("PR body lacks %q", s)
		}
	}
	if !strings.Contains(out, "note: reviewers/security-review needs ARD_AGENT_IMAGE; ard serve skips it until that is set\n") {
		t.Errorf("stdout lacks the agent image note:\n%s", out)
	}
	for _, s := range []string{"add  .ard/scanners/cve/scan (0755)", "add  .ard/config.yaml", "opened PR #"} {
		if !strings.Contains(out, s) {
			t.Errorf("stdout lacks %q:\n%s", s, out)
		}
	}
}

// loadStarter loads the starter tree laid over base (nil = an empty repo).
func loadStarter(t *testing.T, base fs.FS) (*config.Resolved, error) {
	t.Helper()
	files, err := starter()
	if err != nil {
		t.Fatal(err)
	}
	if base == nil {
		base = fstest.MapFS{}
	}
	m, err := overlay(base, files)
	if err != nil {
		t.Fatal(err)
	}
	res, err := config.LoadFS(m, "/repo")
	return res, err
}

func TestInitDryRun(t *testing.T) {
	h := newHarness(t)
	out, err := h.run(t, true)
	if err != nil {
		t.Fatal(err)
	}
	if b := h.branches(t); strings.Contains(b, "ard-init") {
		t.Errorf("dry-run pushed a branch: %s", b)
	}
	if w := h.fake.Writes(); len(w) != 0 {
		t.Errorf("dry-run made %d GitHub writes: %v", len(w), w)
	}
	for _, s := range []string{"would add .ard/config.yaml", "dry-run: would open a PR from ard-init"} {
		if !strings.Contains(out, s) {
			t.Errorf("stdout lacks %q:\n%s", s, out)
		}
	}
	b, err := os.ReadFile(h.ledger)
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{`"op":"Commit"`, `"op":"Push"`, `"op":"CreatePR"`} {
		if strings.Count(string(b), op) != 1 {
			t.Errorf("ledger should have one %s:\n%s", op, b)
		}
	}
}

func TestInitRefusesWhenBranchExists(t *testing.T) {
	for _, withPR := range []bool{true, false} {
		name := "no PR"
		if withPR {
			name = "open PR"
		}
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			gittest.Run(t, h.bare, "branch", "ard-init", "main")
			var prNum int
			if withPR {
				prNum = h.fake.SeedPR(github.PullRequest{Title: "init", HeadRef: "ard-init", BaseRef: "main", State: github.StateOpen})
			}
			tipBefore := strings.TrimSpace(gittest.Run(t, h.bare, "rev-parse", "ard-init"))
			_, err := h.run(t, false)
			if err == nil || !strings.Contains(err.Error(), "already exists") {
				t.Fatalf("err = %v, want 'already exists'", err)
			}
			if got := strings.Contains(err.Error(), "open PR #"); got != withPR {
				t.Errorf("err = %v, names a PR = %v, want %v", err, got, withPR)
			}
			if withPR && !strings.Contains(err.Error(), "#"+strconv.Itoa(prNum)) {
				t.Errorf("err = %v, want PR #%d", err, prNum)
			}
			if got := strings.TrimSpace(gittest.Run(t, h.bare, "rev-parse", "ard-init")); got != tipBefore {
				t.Error("ard-init moved")
			}
			if w := h.fake.Writes(); len(w) != 0 {
				t.Errorf("writes = %v, want none (no label sync, no PR)", w)
			}
		})
	}
}

func TestInitNothingToPropose(t *testing.T) {
	h := newHarness(t)
	files, err := starter()
	if err != nil {
		t.Fatal(err)
	}
	seed := map[string]string{}
	for _, f := range files {
		seed[f.Path] = string(f.Data)
	}
	pl, err := plan(fstest.MapFS{}, files, Lock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range pl.Ops {
		pl.Ops[i].Act = actUnchanged
	}
	full, err := withLock(Lock{}, pl.Ops, "v-test").Marshal()
	if err != nil {
		t.Fatal(err)
	}
	seed[LockPath] = string(full)
	seed[GitignorePath] = config.LocalConfigPath + "\n"
	h.commitMain(t, seed)
	out, err := h.run(t, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "nothing to propose: main already has the starter files") {
		t.Errorf("stdout:\n%s", out)
	}
	if strings.Contains(h.branches(t), "ard-init") {
		t.Error("branch created")
	}
	if prs, _ := h.fake.ListPRs(context.Background(), github.ListPRsOpts{State: github.StateAll}); len(prs) != 0 {
		t.Errorf("prs = %v", prs)
	}
	if have, _ := h.fake.ListLabels(context.Background()); len(have) != 0 {
		t.Error("init must not sync labels")
	}
}

func TestInitInvalidResultWritesNothing(t *testing.T) {
	h := newHarness(t)
	h.commitMain(t, map[string]string{".ard/triage/foo/.gitkeep": ""})
	_, err := h.run(t, false)
	if err == nil || !strings.Contains(err.Error(), "invalid") || !strings.Contains(err.Error(), "foo") {
		t.Fatalf("err = %v, want an invalid-configuration error naming foo", err)
	}
	if strings.Contains(h.branches(t), "ard-init") || len(h.fake.Writes()) != 0 {
		t.Errorf("something was pushed or synced: %s %v", h.branches(t), h.fake.Writes())
	}
}

func TestInitMissingPieces(t *testing.T) {
	ctx := context.Background()
	t.Run("open fails", func(t *testing.T) {
		h := newHarness(t)
		e, o, _ := h.env(false)
		before := snapshot(t, h.clone)
		err := run(ctx, e, o, func(context.Context, string) (deps, error) { return deps{}, errors.New("ard init: no credentials") })
		if err == nil || !strings.Contains(err.Error(), "no credentials") {
			t.Fatalf("err = %v", err)
		}
		if !reflect.DeepEqual(snapshot(t, h.clone), before) || strings.Contains(h.branches(t), "ard-init") {
			t.Error("something was written")
		}
		if refs := gittest.Run(t, h.clone, "for-each-ref", "refs/ard/"); refs != "" {
			t.Errorf("fetched before failing: %s", refs)
		}
	})
	t.Run("no repo and no origin", func(t *testing.T) {
		_, clone := gittest.NewRemote(t)
		gittest.Run(t, clone, "remote", "remove", "origin")
		if _, err := resolveRepo(ctx, "", clone); err == nil || !strings.Contains(err.Error(), "--repo owner/repo is required") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("origin token is not echoed", func(t *testing.T) {
		_, clone := gittest.NewRemote(t)
		gittest.Run(t, clone, "remote", "set-url", "origin", (&url.URL{Scheme: "https", User: url.UserPassword("x", "secret"), Host: "gitlab.com", Path: "/a/b.git"}).String())
		if _, err := resolveRepo(ctx, "", clone); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("origin fallback and flag", func(t *testing.T) {
		_, clone := gittest.NewRemote(t)
		gittest.Run(t, clone, "remote", "set-url", "origin", "https://github.com/acme/widgets.git")
		if got, err := resolveRepo(ctx, "", clone); err != nil || got != (github.Repo{Owner: "acme", Name: "widgets"}) {
			t.Errorf("got %v, %v", got, err)
		}
		if got, err := resolveRepo(ctx, "o/r", clone); err != nil || got != (github.Repo{Owner: "o", Name: "r"}) {
			t.Errorf("got %v, %v", got, err)
		}
	})
	t.Run("no .git at root", func(t *testing.T) {
		dir := t.TempDir()
		e := &cli.Env{Globals: cli.Globals{ConfigPath: filepath.Join(dir, ".ard", "config.yaml")}, Log: quiet, Stdout: io.Discard, Stderr: io.Discard}
		called := false
		err := run(ctx, e, cli.InitOpts{}, func(context.Context, string) (deps, error) { called = true; return deps{}, nil })
		if err == nil || !strings.Contains(err.Error(), "not the root of a git repository") || called {
			t.Errorf("err = %v, open called = %v", err, called)
		}
	})
	t.Run("no main branch", func(t *testing.T) {
		h := newHarness(t)
		gittest.Run(t, h.bare, "branch", "-m", "main", "trunk")
		gittest.Run(t, h.bare, "symbolic-ref", "HEAD", "refs/heads/trunk")
		_, err := h.run(t, false)
		if err == nil || !strings.Contains(err.Error(), "has no main branch") {
			t.Errorf("err = %v", err)
		}
		if len(h.fake.Writes()) != 0 {
			t.Error("wrote to GitHub")
		}
	})
}

func TestInitCreatePRFailsAfterPush(t *testing.T) {
	h := newHarness(t)
	h.fake.FailNext("CreatePR", errors.New("boom"))
	_, err := h.run(t, false)
	if err == nil || !strings.Contains(err.Error(), "pushed but opening the PR failed") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(h.branches(t), "ard-init") {
		t.Error("branch should have been pushed")
	}
}

func TestInitPRPermissionFailureStopsBeforePush(t *testing.T) {
	h := newHarness(t)
	h.fake.FailNext("ListLabels", errors.New("denied"))
	_, err := h.run(t, false)
	if err == nil {
		t.Fatal("want an error")
	}
	if strings.Contains(h.branches(t), "ard-init") {
		t.Error("pushed after a permission failure")
	}
}

func TestDefaultProtectedPaths(t *testing.T) {
	res, err := loadStarter(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ProtectedPaths) != 22 || res.ProtectedPaths[0] != ".github/" || res.ProtectedPaths[2] != ".ard/ard-init.lock" || res.ProtectedPaths[8] != ".ard/PRODUCT.md" || res.ProtectedPaths[10] != ".ard/TECH_STACK.md" || res.ProtectedPaths[17] != ".mcp.json" || res.ProtectedPaths[21] != "**/.golangci.json" {
		t.Errorf("ProtectedPaths = %v", res.ProtectedPaths)
	}
	yes := []string{".github/workflows/ci.yml", ".ard/config.yaml", ".ard/triage/x/prompt.txt", "CODEOWNERS", "docs/CODEOWNERS",
		".github/CODEOWNERS", "CLAUDE.md", "pkg/CLAUDE.md", "AGENTS.md", "a/b/AGENTS.md", ".claude/settings.json", ".mcp.json", ".golangci.yml", "sub/.golangci.toml",
		".ard/PRODUCT.md", ".ard/VISION.md", ".ard/TECH_STACK.md", ".ard/ard-init.lock"}
	no := []string{".ard/NOTES.md", "docs/PRODUCT.md", ".ard/12/issue.md", "main.go", "docs/CODEOWNERS.md", "pkg/.mcp.json"}
	for _, p := range yes {
		if !res.Protected(p) {
			t.Errorf("Protected(%q) = false, want true", p)
		}
	}
	for _, p := range no {
		if res.Protected(p) {
			t.Errorf("Protected(%q) = true, want false", p)
		}
	}
}

func TestInitContextFiles(t *testing.T) {
	has := func(tree []string, p string) bool { return slices.Contains(tree, p) }
	// all present with different content: none proposed, none overwritten
	h := newHarness(t)
	h.commitMain(t, map[string]string{".ard/PRODUCT.md": "mine\n", ".ard/VISION.md": "mine\n", ".ard/TECH_STACK.md": "mine\n"})
	if _, err := h.run(t, false); err != nil {
		t.Fatal(err)
	}
	for _, p := range ContextPaths() {
		if !has(h.tree(t, "main"), p) {
			t.Fatalf("%s missing on main", p)
		}
	}
	if got := gittest.Run(t, h.bare, "diff", "--name-only", "main", "ard-init"); strings.Contains(got, "PRODUCT.md") || strings.Contains(got, "VISION.md") || strings.Contains(got, "TECH_STACK.md") {
		t.Errorf("ard-init changes context files:\n%s", got)
	}
	if got := gittest.Run(t, h.bare, "show", "ard-init:.ard/PRODUCT.md"); got != "mine\n" {
		t.Errorf("PRODUCT.md = %q", got)
	}

	// one present, two absent: only the two are proposed
	h = newHarness(t)
	h.commitMain(t, map[string]string{".ard/VISION.md": "mine\n"})
	if _, err := h.run(t, false); err != nil {
		t.Fatal(err)
	}
	if got := gittest.Run(t, h.bare, "diff", "--name-only", "main", "ard-init"); strings.Contains(got, "VISION.md") || !strings.Contains(got, ".ard/PRODUCT.md") || !strings.Contains(got, ".ard/TECH_STACK.md") {
		t.Errorf("diff:\n%s", got)
	}
}

func TestInitBodyProtectedPathsHint(t *testing.T) {
	res, err := loadStarter(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	body := initBody(Result{}, Prepared{}, res, github.AuthApp)
	if !strings.Contains(body, "merge.protected_paths") || !strings.Contains(body, "`.ard/TECH_STACK.md`") {
		t.Errorf("body lacks the protected_paths instruction:\n%s", body)
	}
}

func TestInitLockEndToEnd(t *testing.T) {
	h := newHarness(t)
	if _, err := h.run(t, false); err != nil {
		t.Fatal(err)
	}
	lockText := gittest.Run(t, h.bare, "show", "ard-init:"+LockPath)
	lock, warns := ParseLock([]byte(lockText))
	files, _ := starter()
	if len(warns) != 0 || lock.Version != "v-test" || len(lock.Files) != len(files) {
		t.Fatalf("lock: version %q, %d entries (want %d), warns %v", lock.Version, len(lock.Files), len(files), warns)
	}

	// Rerun against a main that has the merged tree: nothing to propose.
	seed := map[string]string{LockPath: lockText, GitignorePath: config.LocalConfigPath + "\n"}
	for _, f := range files {
		seed[f.Path] = string(f.Data)
	}
	seed[".ard/config.yaml"] = gittest.Run(t, h.bare, "show", "ard-init:.ard/config.yaml") // as rendered for this tree
	h2 := newHarness(t)
	h2.commitMain(t, seed)
	if out, err := h2.run(t, false); err != nil || !strings.Contains(out, "nothing to propose") {
		t.Fatalf("rerun: %q %v", out, err)
	}

	// An edited file stays untouched and its diff is printed; a dropped lock
	// entry is listed; an untouched stale file is updated and re-locked.
	var edited, stale string
	for _, f := range files {
		if f.Path == ".ard/config.yaml" || slices.Contains(ContextPaths(), f.Path) || f.Path == ".ard/scanners/cve/scan" {
			continue
		}
		switch {
		case edited == "":
			edited = f.Path
		case stale == "":
			stale = f.Path
		}
	}
	old := lock
	old.Files = map[string]string{}
	for k, v := range lock.Files {
		old.Files[k] = v
	}
	old.Files[".ard/triage/gone/prompt.txt"] = hashOf([]byte("g"))
	old.Files[stale] = hashOf([]byte("previous starter\n"))
	oldText, _ := old.Marshal()
	seed[LockPath] = string(oldText)
	seed[edited] = "hand edited\n"
	seed[stale] = "previous starter\n"
	h3 := newHarness(t)
	h3.commitMain(t, seed)
	out, err := h3.run(t, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"update  " + stale, "edited " + edited + ": left alone", "+hand", ".ard/triage/gone/prompt.txt: no longer in the starter"} {
		if !strings.Contains(out, w) && !strings.Contains(out, strings.Replace(w, "+hand", "-hand", 1)) {
			t.Errorf("stdout lacks %q:\n%s", w, out)
		}
	}
	if got := gittest.Run(t, h3.bare, "show", "ard-init:"+edited); got != "hand edited\n" {
		t.Errorf("edited file changed: %q", got)
	}
	if got := gittest.Run(t, h3.bare, "diff", "--name-only", "main", "ard-init"); !strings.Contains(got, stale) || strings.Contains(got, edited) || strings.Contains(got, "gone") {
		t.Errorf("diff:\n%s", got)
	}
	nl, _ := ParseLock([]byte(gittest.Run(t, h3.bare, "show", "ard-init:"+LockPath)))
	if nl.Files[stale] != hashOf(starterData(t, stale)) || nl.Files[".ard/triage/gone/prompt.txt"] == "" {
		t.Errorf("new lock: %v", nl.Files)
	}
}

func starterData(t *testing.T, p string) []byte {
	t.Helper()
	files, _ := starter()
	for _, f := range files {
		if f.Path == p {
			return f.Data
		}
	}
	t.Fatalf("no starter file %s", p)
	return nil
}

func TestInitBodyAuthKinds(t *testing.T) {
	res, err := loadStarter(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	app := initBody(Result{}, Prepared{}, res, github.AuthApp)
	tok := initBody(Result{}, Prepared{}, res, github.AuthToken)
	for name, body := range map[string]string{"app": app, "token": tok} {
		for _, want := range []string{"## Follow-up ard does not do", "ard never writes `.github/`", "bot-commits.yml", "ARD_BOT_LOGIN"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s body lacks %q", name, want)
			}
		}
	}
	if !strings.Contains(app, "App has no permission") || !strings.Contains(app, "<slug>[bot]") {
		t.Errorf("app body:\n%s", app)
	}
	if strings.Contains(tok, "no permission") || strings.Contains(tok, "<slug>[bot]") || !strings.Contains(tok, "token's user") {
		t.Errorf("token body:\n%s", tok)
	}
}

func TestResolveAuth(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	secret := "tok-" + strings.Repeat("x", 12)
	found := func(string) (string, error) { return "/bin/gh", nil }
	missing := func(string) (string, error) { return "", errors.New("not found") }
	ghOK := func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) > 1 && args[1] == "token" {
			return []byte(secret + "\n"), nil
		}
		return nil, nil
	}
	ghOut := func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("not logged in") }
	tests := []struct {
		name     string
		env      map[string]string
		look     func(string) (string, error)
		run      github.RunFunc
		wantKind github.AuthKind
		wantErr  error
		anyErr   bool
	}{
		{name: "app", env: map[string]string{"ARD_GITHUB_APP_ID": "1", "ARD_GITHUB_INSTALLATION_ID": "2", "ARD_GITHUB_PRIVATE_KEY": pemKey}, look: missing, wantKind: github.AuthApp},
		{name: "env token", env: map[string]string{"ARD_GITHUB_TOKEN": secret}, look: found, wantKind: github.AuthToken},
		{name: "gh fallback", look: found, run: ghOK, wantKind: github.AuthToken},
		{name: "no gh", look: missing, wantErr: github.ErrNoGh},
		{name: "gh not logged in", look: found, run: ghOut, wantErr: github.ErrGhNotLoggedIn},
		{name: "both", env: map[string]string{"ARD_GITHUB_TOKEN": secret, "ARD_GITHUB_APP_ID": "1"}, look: found, anyErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"ARD_GITHUB_APP_ID", "ARD_GITHUB_INSTALLATION_ID", "ARD_GITHUB_PRIVATE_KEY", "ARD_GITHUB_PRIVATE_KEY_FILE", "ARD_GITHUB_TOKEN"} {
				t.Setenv(k, tt.env[k])
			}
			oldLook, oldRun := lookPath, runGh
			t.Cleanup(func() { lookPath, runGh = oldLook, oldRun })
			ghCalled := false
			lookPath = tt.look
			runGh = func(ctx context.Context, n string, a ...string) ([]byte, error) {
				ghCalled = true
				return tt.run(ctx, n, a...)
			}
			e := &cli.Env{Stderr: io.Discard}
			auth, err := resolveAuth(context.Background(), e)
			if tt.wantErr != nil || tt.anyErr {
				if err == nil || (tt.wantErr != nil && !errors.Is(err, tt.wantErr)) {
					t.Fatalf("err = %v", err)
				}
				if strings.Contains(err.Error(), secret) {
					t.Errorf("error contains token: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if auth.Kind() != tt.wantKind {
				t.Errorf("kind = %v", auth.Kind())
			}
			if ghCalled != (tt.name == "gh fallback") {
				t.Errorf("gh called = %v", ghCalled)
			}
		})
	}
}

func TestInitLockUnchangedNoLock(t *testing.T) {
	files, _ := starter()
	k := firstNonContext(files)
	seed := map[string]string{}
	for _, f := range files {
		seed[f.Path] = string(f.Data)
	}
	h := newHarness(t)
	h.commitMain(t, seed)
	out, err := h.run(t, false)
	if err != nil || strings.Contains(out, "nothing to propose") {
		t.Fatalf("run: %q %v", out, err)
	}
	lock, warns := ParseLock([]byte(gittest.Run(t, h.bare, "show", "ard-init:"+LockPath)))
	if len(warns) != 0 || len(lock.Files) != len(files)-len(ContextPaths()) {
		t.Fatalf("lock has %d entries (want %d), warns %v", len(lock.Files), len(files)-len(ContextPaths()), warns)
	}
	for p := range lock.Files {
		if slices.Contains(ContextPaths(), p) {
			t.Errorf("context doc %s locked", p)
		}
	}

	// A later starter change is an update, not an edit.
	changedFiles := append([]committer.InitFile(nil), files...)
	changedFiles[k].Data = append(append([]byte(nil), files[k].Data...), "# new\n"...)
	existing := fstest.MapFS{}
	for _, f := range files {
		existing[f.Path] = &fstest.MapFile{Data: f.Data, Mode: 0o644}
	}
	pl, err := plan(existing, changedFiles, lock, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range pl.Ops {
		if o.File.Path == changedFiles[k].Path && o.Act != actUpdate {
			t.Errorf("act = %v, want update", o.Act)
		}
	}
}

func TestInitLockUnchangedSkipsEdited(t *testing.T) {
	files, _ := starter()
	k := firstNonContext(files)
	seed := map[string]string{}
	for _, f := range files {
		seed[f.Path] = string(f.Data)
	}
	seed[files[k].Path] += "# local edit\n"
	h := newHarness(t)
	h.commitMain(t, seed)
	if _, err := h.run(t, false); err != nil {
		t.Fatal(err)
	}
	lock, _ := ParseLock([]byte(gittest.Run(t, h.bare, "show", "ard-init:"+LockPath)))
	if _, ok := lock.Files[files[k].Path]; ok || len(lock.Files) != len(files)-len(ContextPaths())-1 {
		t.Errorf("edited file locked or wrong count: %d entries", len(lock.Files))
	}
}

// firstNonContext is the index of the first starter file that is not a
// create-if-absent context doc.
func firstNonContext(files []committer.InitFile) int {
	for i, f := range files {
		if !slices.Contains(ContextPaths(), f.Path) {
			return i
		}
	}
	return 0
}

func TestInitPRNonGoTree(t *testing.T) {
	for _, tc := range []struct {
		name, marker, tests string
		undetected          bool
	}{
		{"python", "pytest.ini", "python -m pytest", false},
		{"none", "README.md", "make test", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bare, clone := gittest.NewRemote(t)
			h := &harness{bare: bare, clone: clone, fake: fake.New()}
			h.commitMain(t, map[string]string{tc.marker: "x\n"})
			out, err := h.run(t, false)
			if err != nil {
				t.Fatal(err)
			}
			tree := strings.Join(h.tree(t, "ard-init"), "\n")
			if strings.Contains(tree, ".ard/scanners/lint/") || strings.Contains(tree, ".ard/scanners/docs/") || strings.Contains(tree, ".ard/scanners/missing-tests/") {
				t.Errorf("Go-only roles written:\n%s", tree)
			}
			cfg := gittest.Run(t, bare, "show", "ard-init:.ard/config.yaml")
			if !strings.Contains(cfg, "tests: "+tc.tests+",") && !strings.Contains(cfg, `tests: "`+tc.tests+`"`) {
				t.Errorf("config lacks tests %q", tc.tests)
			}
			if got := strings.Contains(cfg, "could not detect a test command; set one"); got != tc.undetected {
				t.Errorf("undetected comment = %v", got)
			}
			if got := strings.Contains(out, "warning: could not detect"); got != tc.undetected {
				t.Errorf("warning = %v:\n%s", got, out)
			}
			if !strings.Contains(out, "skipped scanners/lint") {
				t.Errorf("stdout lacks skipped line:\n%s", out)
			}
			var body string
			for _, w := range h.fake.Writes() {
				body += fmt.Sprint(w.Args...)
			}
			if !strings.Contains(body, "Skipped") || !strings.Contains(body, tc.tests) {
				t.Errorf("PR body lacks Detected/Skipped: %s", body)
			}
		})
	}
}

// seedEdited returns a harness whose main holds the full starter tree and
// lock, with the two named files hand edited (the lock still has the starter
// hash, so they count as edited only when the lock hash differs: use an old hash).
func seedEdited(t *testing.T, edited ...string) *harness {
	t.Helper()
	files, _ := starter()
	lock := Lock{Version: "old", Files: map[string]string{}}
	seed := map[string]string{GitignorePath: config.LocalConfigPath + "\n"}
	for _, f := range files {
		seed[f.Path] = string(f.Data)
		lock.Files[f.Path] = hashOf(f.Data)
	}
	h0 := newHarness(t)
	if _, err := h0.run(t, false); err != nil {
		t.Fatal(err)
	}
	seed[".ard/config.yaml"] = gittest.Run(t, h0.bare, "show", "ard-init:.ard/config.yaml")
	lock.Files[".ard/config.yaml"] = hashOf([]byte(seed[".ard/config.yaml"]))
	for _, p := range edited {
		seed[p] = "hand edited " + p + "\n"
		lock.Files[p] = hashOf([]byte("some older starter\n"))
	}
	text, _ := lock.Marshal()
	seed[LockPath] = string(text)
	h := newHarness(t)
	h.commitMain(t, seed)
	return h
}

func TestInitReplaceEdited(t *testing.T) {
	a, b := ".ard/scanners/cve/scan", ""
	all, _ := starter()
	for _, f := range all {
		if f.Path != a && ReplaceAllowed(f.Path) {
			b = f.Path
			break
		}
	}
	h := seedEdited(t, a, b)
	e, o, out := h.env(false)
	o.Replace = []string{a, a} // the same path twice
	if err := run(context.Background(), e, o, h.open(t)); err != nil {
		t.Fatal(err)
	}
	if got := gittest.Run(t, h.bare, "show", "ard-init:"+a); got != string(starterData(t, a)) {
		t.Errorf("%s not the starter: %q", a, got)
	}
	if got := gittest.Run(t, h.bare, "show", "ard-init:"+b); got != "hand edited "+b+"\n" {
		t.Errorf("untoggled file changed: %q", got)
	}
	nl, _ := ParseLock([]byte(gittest.Run(t, h.bare, "show", "ard-init:"+LockPath)))
	if nl.Files[a] != hashOf(starterData(t, a)) {
		t.Errorf("lock hash for %s = %q", a, nl.Files[a])
	}
	if !strings.Contains(out.String(), "replace") {
		t.Errorf("stdout:\n%s", out.String())
	}
	if pr, _ := h.fake.ListPRs(context.Background(), github.ListPRsOpts{State: github.StateOpen}); len(pr) != 1 || !strings.Contains(pr[0].Body, "Replaced edited files") {
		t.Errorf("PR body lacks the replaced section: %+v", pr)
	}
}

func TestInitReplaceOnlyFileIsProposed(t *testing.T) {
	a := ".ard/scanners/cve/scan"
	h := seedEdited(t, a)
	e, o, out := h.env(false)
	o.Replace = []string{a}
	if err := run(context.Background(), e, o, h.open(t)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "nothing to propose") {
		t.Errorf("stdout:\n%s", out.String())
	}
}

func TestInitReplaceRefusesYours(t *testing.T) {
	for _, p := range append([]string{".ard/config.yaml", ".ard/not-a-starter-file"}, ContextPaths()...) {
		h := seedEdited(t, ".ard/scanners/cve/scan")
		e, o, _ := h.env(false)
		o.Replace = []string{p}
		err := run(context.Background(), e, o, h.open(t))
		if err == nil || !strings.Contains(err.Error(), p) {
			t.Errorf("%s: err %v", p, err)
		}
		if strings.Contains(h.branches(t), "ard-init") {
			t.Errorf("%s: pushed a branch", p)
		}
	}
}

func TestInitReplaceDryRun(t *testing.T) {
	a := ".ard/scanners/cve/scan"
	h := seedEdited(t, a)
	e, o, _ := h.env(true)
	o.Replace = []string{a}
	if err := run(context.Background(), e, o, h.open(t)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(h.ledger)
	if err != nil || !strings.Contains(string(data), "ard-init") {
		t.Errorf("ledger %q %v", data, err)
	}
	if strings.Contains(h.branches(t), "ard-init") {
		t.Error("dry-run pushed")
	}
}

func TestInitReplaceNotEditedIsIgnored(t *testing.T) {
	h := seedEdited(t)
	e, o, out := h.env(false)
	o.Replace = []string{".ard/scanners/cve/scan"}
	if err := run(context.Background(), e, o, h.open(t)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "--replace ignored") {
		t.Errorf("stdout:\n%s", out.String())
	}
}
