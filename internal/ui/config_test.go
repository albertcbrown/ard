package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func cfgSnap(host bool) snapshot.Snapshot {
	s := fixed()
	c := snapshot.Config{
		Loaded: true, Repo: "o/r", Version: "0.1.2", Revision: "abc123def456", ConfigPath: "~/work/.ard/config.yaml",
		AuthMode: "auto", AuthInUse: "CLAUDE_CODE_OAUTH_TOKEN",
		PauseFile: "~/.ard/pause/o/r", PauseFilePresent: true,
		MaxPods: 5, MaxPodsConfig: 3, MaxPodsOverride: true,
		Intervals: []snapshot.NamedDuration{{Name: "scanners", D: 4 * time.Hour}, {Name: "triage", D: 15 * time.Minute}, {Name: "workers", D: 5 * time.Minute}},
		Scanners:  []snapshot.ScannerConfig{{Name: "lts", Every: 24 * time.Hour, MaxOpen: 5}, {Name: "arch\x1b[31m", Every: 4 * time.Hour, MaxOpen: 3}},
		Limits:    []snapshot.LimitThreshold{{Name: "stop workers (5h)", Pct: "75%"}, {Name: "stop all (5h)", Pct: "90%"}},
		Stages: []snapshot.StageRoles{
			{Stage: "scanner", Roles: []snapshot.RoleView{{Name: "lts", Agent: "claude", Host: true}}},
			{Stage: "worker", Roles: []snapshot.RoleView{{Name: "engineer", Agent: "claude", Model: "opus", Host: host}}},
		},
	}
	if host {
		c.ExecutorMode, c.HostUntrusted, c.HostFix = snapshot.ModeHost, true, snapshot.HostFix
		c.HostReach = []string{"the GitHub App private key file (ARD_GITHUB_PRIVATE_KEY_FILE)", "~/.config/gh", "~/.ard: controller state and the pause file"}
	} else {
		c.ExecutorMode, c.AgentImage, c.AgentDigest = snapshot.ModeDocker, "ghcr.io/albertcbrown/ard-agent", "sha256:0123456789ab"
	}
	s.Config = c
	return s
}

func TestConfigGoldenFrames(t *testing.T) {
	for _, host := range []bool{true, false} {
		for _, sz := range [][2]int{{80, 24}, {160, 45}} {
			name := "docker"
			if host {
				name = "host"
			}
			m := model(sz[0], sz[1], cfgSnap(host))
			m.cfgScreen = true
			out := Render(m)
			rows := strings.Split(out, "\n")
			if len(rows) != sz[1] {
				t.Fatalf("%s %v: %d rows", name, sz, len(rows))
			}
			for i, r := range rows {
				if w := ansi.StringWidth(r); w != sz[0] {
					t.Fatalf("%s %v row %d width %d", name, sz, i, w)
				}
			}
			goldenFile(t, fmt.Sprintf("config-%s-%dx%d", name, sz[0], sz[1]), out)
		}
	}
}

func TestConfigContent(t *testing.T) {
	m := model(160, 45, cfgSnap(true))
	m.cfgScreen = true
	plain := ansi.Strip(Render(m))
	for _, want := range []string{"WARNING: agent jobs run on this host", "~/.config/gh", "ARD_AGENT_IMAGE", "CLAUDE_CODE_OAUTH_TOKEN", "max_pods 3", "override 5", "present (paused)", "lts 24h00m/5", "engineer claude/opus"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q in:\n%s", want, plain)
		}
	}
	if strings.Contains(Render(m), "\x1b[31m") {
		t.Error("raw escape from a scanner name")
	}
	d := model(160, 45, cfgSnap(false))
	d.cfgScreen = true
	if p := ansi.Strip(Render(d)); strings.Contains(p, "WARNING") || !strings.Contains(p, "sha256:0123456789ab") {
		t.Errorf("docker frame:\n%s", p)
	}
}

func TestConfigNotLoadedAndTooSmall(t *testing.T) {
	m := model(80, 24, fixed())
	m.cfgScreen = true
	if !strings.Contains(ansi.Strip(Render(m)), "config not loaded") {
		t.Error("no not-loaded line")
	}
	m = model(20, 7, fixed())
	m.cfgScreen = true
	if !strings.Contains(Render(m), "terminal too small") {
		t.Error("no too-small line")
	}
}

func TestConfigFrameHasNoSecret(t *testing.T) {
	token := "tok" + strings.Repeat("Zq9", 8)
	t.Setenv("ANTHROPIC_API_KEY", token)
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", token)
	m := model(160, 45, cfgSnap(true))
	m.cfgScreen = true
	out := ansi.Strip(Render(m))
	if strings.Contains(out, token) {
		t.Fatal("token in frame")
	}
	if !strings.Contains(out, "CLAUDE_CODE_OAUTH_TOKEN") {
		t.Fatal("credential name missing")
	}
}

func TestConfigKeyOpensAndClosesEverywhere(t *testing.T) {
	setups := map[string]func(Model) Model{}
	for v := 1; v <= 5; v++ {
		v := v
		setups[fmt.Sprintf("view%d", v)] = func(m Model) Model { m.view = v; return m }
	}
	setups["detail"] = func(m Model) Model { m.detail, m.detailIssue = true, 414; return m }
	for name, setup := range setups {
		for _, closer := range []string{"c", "esc"} {
			m := setup(model(80, 24, cfgSnap(true)))
			m, _ = press(m, "c")
			if !m.cfgScreen {
				t.Fatalf("%s: c did not open", name)
			}
			if p := ansi.Strip(Render(m)); !strings.Contains(p, "Config · ard serve") {
				t.Fatalf("%s: no config frame", name)
			}
			m, _ = press(m, "x") // inert
			if !m.cfgScreen || m.help {
				t.Fatalf("%s: other keys must be inert", name)
			}
			m, _ = press(m, "?")
			if !m.cfgScreen || !m.help {
				t.Fatalf("%s: ? must open the config help", name)
			}
			m, _ = press(m, "esc")
			if !m.cfgScreen || m.help {
				t.Fatalf("%s: esc must return to the config screen", name)
			}
			m, _ = press(m, closer)
			if m.cfgScreen {
				t.Fatalf("%s: %s did not close", name, closer)
			}
		}
	}
}

func TestHostBadgeOnlyInHostMode(t *testing.T) {
	for _, host := range []bool{true, false} {
		m := model(120, 30, cfgSnap(host))
		first := strings.Split(ansi.Strip(Render(m)), "\n")[0]
		if got := strings.Contains(first, " host"); got != host {
			t.Errorf("host=%v: header %q", host, first)
		}
	}
}

func TestConfigScrolls(t *testing.T) {
	m := model(80, 24, cfgSnap(true))
	m.cfgScreen = true
	first := ansi.Strip(Render(m))
	for i := 0; i < 30; i++ {
		m, _ = press(m, "j")
	}
	last := ansi.Strip(Render(m))
	if first == last || !strings.Contains(last, "Roles") {
		t.Fatalf("no scroll:\n%s", last)
	}
	for i := 0; i < 40; i++ {
		m, _ = press(m, "k")
	}
	if ansi.Strip(Render(m)) != first {
		t.Fatal("did not scroll back")
	}
}

func TestConfigScrollClamped(t *testing.T) {
	m := model(80, 24, cfgSnap(true))
	m.cfgScreen = true
	first := ansi.Strip(Render(m))
	for i := 0; i < 200; i++ {
		m, _ = press(m, "j")
	}
	if m.cfgTop != m.cfgMaxTop() {
		t.Fatalf("cfgTop %d, want clamp %d", m.cfgTop, m.cfgMaxTop())
	}
	end := ansi.Strip(Render(m))
	m, _ = press(m, "k")
	if ansi.Strip(Render(m)) == end {
		t.Fatal("one k did not move the view")
	}
	if first == end {
		t.Fatal("never scrolled")
	}
}

// cfgEffect is the state a key can change on the config screen.
func cfgEffect(m Model) string {
	return fmt.Sprint(m.cfgScreen, m.cfgTop, m.help, m.view, m.stage, m.card, m.confirmQuit,
		m.confirmApprove != nil, m.confirmHold != nil, m.detail, m.toast, m.status)
}

func TestConfigHelpMatchesHandler(t *testing.T) {
	lines := helpLines(viewConfig)
	base := func() Model {
		m := model(80, 12, cfgSnap(true)) // short: the page scrolls
		m.cfgScreen, m.cfgTop = true, 1
		return m
	}
	// Handled keys: each changes state or returns a command, and is listed.
	handled := []string{"c", "esc", "j", "down", "k", "up", "?", "r", "ctrl+l", "ctrl+c"}
	for _, k := range handled {
		m := base()
		n, cmd := press(m, k)
		if cfgEffect(n) == cfgEffect(m) && cmd == nil {
			t.Errorf("key %q does nothing on the config screen", k)
		}
		if !helpListsKey(lines, k) {
			t.Errorf("handled key %q is not in the config help", k)
		}
	}
	inert := []string{"q", "o", "a", "h", "H", "t", "n", "p", "+", "-", "R", "w", "enter", "1", "2", "3", "4", "5", "6", "tab", "left", "right"}
	for _, k := range inert {
		m := base()
		n, cmd := press(m, k)
		if cfgEffect(n) != cfgEffect(m) || cmd != nil {
			t.Errorf("key %q must be inert on the config screen", k)
		}
		if helpListsKey(lines, k) {
			t.Errorf("inert key %q is listed in the config help", k)
		}
	}
}

func TestConfigHelpOpensAndReturns(t *testing.T) {
	m := model(80, 24, cfgSnap(true))
	m, _ = press(m, "c")
	m.cfgTop = 2
	m, _ = press(m, "?")
	out := ansi.Strip(Render(m))
	if !strings.Contains(out, "Config (c)") || strings.Contains(out, "[ / ]") || strings.Contains(out, "Blocking reasons") {
		t.Fatalf("config help wrong:\n%s", out)
	}
	m, _ = press(m, "x")
	m, _ = press(m, "j") // inert while help is open
	if !m.help || m.cfgTop != 2 {
		t.Fatal("other keys must be inert in help")
	}
	m, _ = press(m, "esc")
	if !m.cfgScreen || m.help || m.cfgTop != 2 {
		t.Fatal("esc must return to the config screen and keep the scroll")
	}
	m, _ = press(m, "c")
	if m.cfgScreen {
		t.Fatal("c must close the config screen")
	}
}

func TestConfigFooterWidthAndHelpGolden(t *testing.T) {
	m := model(80, 24, cfgSnap(true))
	m.cfgScreen = true
	rows := strings.Split(Render(m), "\n")
	last := ansi.Strip(rows[len(rows)-1])
	if !strings.Contains(last, "? all keys") || ansi.StringWidth(last) != 80 {
		t.Fatalf("footer %q (%d cells)", last, ansi.StringWidth(last))
	}
	m.help = true
	out := Render(m)
	for i, r := range strings.Split(out, "\n") {
		if ansi.StringWidth(r) != 80 {
			t.Fatalf("help row %d width %d", i, ansi.StringWidth(r))
		}
	}
	goldenFile(t, "config-help-80x24", out)
}

func TestConfigHostArdCPURow(t *testing.T) {
	s := cfgSnap(false)
	s.Host = hoststat.HostView{Present: true, ArdCPU: 18, ArdCPUOK: true}
	s.Running = []snapshot.RunningJob{
		{JobID: "a", Issue: 7, CPU: 6.4, CPUKnown: true},
		{JobID: "b", Role: "scan\x1b[31mx"},
	}
	m := model(160, 60, s)
	m.cfgScreen = true
	out := Render(m)
	if strings.Contains(out, "\x1b[31m") {
		t.Error("raw escape from a role name")
	}
	if p := ansi.Strip(out); !strings.Contains(p, "ard cpu 18%   jobs: #7 6%") || !strings.Contains(p, " -") {
		t.Errorf("missing row:\n%s", p)
	}
	s.Host.ArdCPUOK = false
	m = model(160, 60, s)
	m.cfgScreen = true
	if p := ansi.Strip(Render(m)); !strings.Contains(p, "ard cpu -") {
		t.Errorf("unknown not dash:\n%s", p)
	}
	s.Host.Hidden = true
	m = model(160, 60, s)
	m.cfgScreen = true
	if p := ansi.Strip(Render(m)); strings.Contains(p, "ard cpu") {
		t.Errorf("k8s shows row:\n%s", p)
	}
}

func TestConfigBudgetRow(t *testing.T) {
	snap := cfgSnap(false)
	snap.Config.BudgetCapConfig, snap.Config.BudgetCap, snap.Config.BudgetOverride = 50, 60, true
	m := model(160, 45, snap)
	m.cfgScreen = true
	if p := ansi.Strip(Render(m)); !strings.Contains(p, "budget_usd_per_day $50") || !strings.Contains(p, "override $60 (today only)") {
		t.Errorf("override row missing:\n%s", p)
	}
	snap.Config.BudgetOverride = false
	m = model(160, 45, snap)
	m.cfgScreen = true
	if p := ansi.Strip(Render(m)); !strings.Contains(p, "budget_usd_per_day $50") || strings.Contains(p, "today only") {
		t.Errorf("plain row wrong:\n%s", p)
	}
}

func TestSkippedRoleWarnings(t *testing.T) {
	s := cfgSnap(false)
	s.Config.Skipped = []snapshot.SkippedRole{
		{Kind: "reviewer", Name: "security-review", Dir: "reviewers/security-review"},
		{Kind: "scanner", Name: "x", Dir: "scanners/x"},
	}
	m := model(160, 60, s)
	m.cfgScreen = true
	p := ansi.Strip(Render(m))
	for _, want := range []string{
		"WARNING: reviewers/security-review is skipped: its Dockerfile needs an agent image",
		"pull requests get no review from it",
		"WARNING: scanners/x is skipped: its Dockerfile needs an agent image",
		"fix: set ARD_AGENT_IMAGE and restart ard serve, or remove the role",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("config screen lacks %q:\n%s", want, p)
		}
	}
	if n := strings.Count(p, "pull requests get no review"); n != 1 {
		t.Errorf("reviewer line %d times, want 1", n)
	}
	d := ansi.Strip(Render(dashModel(120, 40, func() snapshot.Snapshot { x := dashIdle(); x.Config.Skipped = s.Config.Skipped; return x }())))
	if !strings.Contains(d, "! security-review skipped: needs ARD_AGENT_IMAGE") || !strings.Contains(d, "! x skipped: needs ARD_AGENT_IMAGE") {
		t.Errorf("dashboard lacks the skipped lines:\n%s", d)
	}
	none := ansi.Strip(Render(dashModel(120, 40, dashIdle())))
	if strings.Contains(none, "skipped: needs") {
		t.Error("warning shown with nothing skipped")
	}
}
