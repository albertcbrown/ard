package ui

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/keymap"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// wrapItems lays items out after prefix, wrapping at width; continuation
// lines are indented under the first item.
func wrapItems(prefix string, items []string, width int) []string {
	if len(items) == 0 {
		return []string{prefix + "none"}
	}
	indent := strings.Repeat(" ", ansi.StringWidth(prefix))
	var out []string
	line := prefix
	empty := true
	for _, it := range items {
		it = Trunc(it, max(width-len(indent), 1))
		if !empty && ansi.StringWidth(line)+2+ansi.StringWidth(it) > width {
			out = append(out, line)
			line, empty = indent, true
		}
		if !empty {
			line += "  "
		}
		line += it
		empty = false
	}
	return append(out, line)
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// configRows is the config screen's text, one entry per row, unbordered.
// Everything from the snapshot passes through Clean (Trunc) here.
func configRows(m Model, inner int) []string {
	c := m.snap.Config
	if !c.Loaded {
		return []string{"config not loaded"}
	}
	var r []string
	add := func(rows ...string) { r = append(r, rows...) }
	section := func(name string) { add("", headStyle.Render(name)) }

	rev := ""
	if c.Revision != "" {
		rev = " (" + Clean(c.Revision) + ")"
	}
	ver := "unknown"
	if c.Version != "" {
		ver = "v" + strings.TrimPrefix(Clean(c.Version), "v")
	}
	add(headStyle.Render("Instance"),
		fmt.Sprintf("  repo %s   ard %s%s   dry-run %s", Clean(c.Repo), ver, rev, onOff(c.DryRun)),
		"  config file "+orNone(c.ConfigPath))
	if m.op.on {
		add("  operator  on")
	} else if m.op.off {
		add("  operator  off")
	}

	section("Executor")
	switch c.ExecutorMode {
	case snapshot.ModeDocker:
		img := orNone(c.AgentImage)
		if c.AgentDigest != "" {
			img += " @ " + Clean(c.AgentDigest)
		}
		add("  docker: agent image " + img)
	case snapshot.ModeK8s:
		add("  k8s: jobs run in pods")
	case snapshot.ModeHost:
		if !c.HostUntrusted {
			add("  host: roles without a Dockerfile run as host subprocesses")
		}
	default:
		add("  unknown")
	}
	if c.HostUntrusted {
		add(warnStyle.Render("  WARNING: agent jobs run on this host without a container"),
			"  a host job can reach:")
		for _, x := range c.HostReach {
			add("    - " + Clean(x))
		}
		add("  fix: " + orNone(c.HostFix) + " (ARD_AGENT_IMAGE)")
	}

	for _, r := range c.Skipped {
		add(warnStyle.Render("  WARNING: " + Clean(r.Dir) + " is skipped: its Dockerfile needs an agent image"))
		if r.Kind == "reviewer" {
			add("  pull requests get no review from it")
		}
		add("  fix: set ARD_AGENT_IMAGE and restart ard serve, or remove the role")
	}

	hostRows(m, add, section)

	section("Model credentials")
	inUse := orNone(c.AuthInUse)
	add("  ARD_AGENT_AUTH " + orNone(c.AuthMode) + "   in use " + inUse + "  (names only)")

	section("Pool and pause")
	pods := fmt.Sprintf("  max_pods %d", c.MaxPodsConfig)
	if c.MaxPodsOverride {
		pods += fmt.Sprintf("   override %d (+/-)", c.MaxPods)
	} else if c.MaxPods > 0 && c.MaxPods != c.MaxPodsConfig {
		pods += fmt.Sprintf("   effective %d", c.MaxPods)
	}
	if c.BudgetCapConfig > 0 {
		bud := fmt.Sprintf("  budget_usd_per_day $%.0f", c.BudgetCapConfig)
		if c.BudgetOverride {
			bud += fmt.Sprintf("   override $%.0f (today only)", c.BudgetCap)
		}
		add(bud)
	}
	state := "absent"
	if c.PauseFilePresent {
		state = "present (paused)"
	}
	add(pods, "  pause file "+state+"  "+Clean(c.PauseFile))

	if v := m.snap.Starter; v.Drifted > 0 || v.BinaryOlder || v.Proposed > 0 {
		section("Starter roles")
		for _, l := range starterNotice(m, inner-2) {
			add("  " + l)
		}
	}

	section("Loops and scanners")
	var iv []string
	for _, x := range c.Intervals {
		iv = append(iv, Clean(x.Name)+" "+cfgDur(x.D))
	}
	add(wrapItems("  every ", iv, inner)...)
	var sc []string
	for _, x := range c.Scanners {
		sc = append(sc, fmt.Sprintf("%s %s/%d", Clean(x.Name), cfgDur(x.Every), x.MaxOpen))
	}
	add(wrapItems("  scanners (every/max_open) ", sc, inner)...)

	section("Limits")
	var th []string
	for _, x := range c.Limits {
		th = append(th, Clean(x.Name)+" "+Clean(x.Pct))
	}
	add(wrapItems("  thresholds ", th, inner)...)
	var rd []string
	for _, x := range m.snap.Limits.Windows {
		rd = append(rd, fmt.Sprintf("%s %.0f%% %s", Clean(x.Window), x.Utilization*100, Clean(x.Status)))
	}
	add(wrapItems("  latest ", rd, inner)...)

	section("Roles (agent/model)")
	var host []string
	for _, st := range c.Stages {
		var rs []string
		for _, x := range st.Roles {
			s := Clean(x.Name) + " " + orNone(x.Agent)
			if x.Model != "" {
				s += "/" + Clean(x.Model)
			}
			rs = append(rs, s)
			if x.Host {
				host = append(host, Clean(x.Name))
			}
		}
		add(wrapItems("  "+Clean(st.Stage)+": ", rs, inner)...)
	}
	if len(host) > 0 {
		add(wrapItems("  run on the host (no Dockerfile): ", host, inner)...)
	}
	return r
}

func orNone(s string) string {
	if s = Clean(s); s == "" {
		return "-"
	}
	return s
}

func cfgDur(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	return dur(d)
}

// cfgMaxTop is the largest scroll offset that still fills the window.
func (m Model) cfgMaxTop() int {
	avail := m.height - 2
	text := configRows(m, m.width-4)
	if len(text) <= avail || avail <= 2 {
		return 0
	}
	return len(text) - (avail - 1)
}

// renderConfig is the full-screen, read-only config view, bordered like the
// help screen. Rows beyond the height are cut with a "more" marker.
// configFooter is the config screen's key hint, shown in the bottom border.
func (m Model) configFooter() string {
	hint := ""
	if m.starter != nil && m.snap.Starter.Drifted > 0 && !m.snap.Starter.BinaryOlder {
		hint = "  {starter_update} starter update"
	}
	return m.expandRow(keymap.ScreenConfig, " {move_down}/{move_up} scroll"+hint+"  esc close  {redraw} redraw  ? all keys ")
}

func renderConfig(m Model) []string {
	w, h := m.width, m.height
	title := "╔═ Config · ard serve "
	closeMsg := " esc or c to close ═╗"
	top := title + closeMsg
	if fill := w - ansi.StringWidth(title) - ansi.StringWidth(closeMsg); fill > 0 {
		top = title + strings.Repeat("═", fill) + closeMsg
	}
	inner := w - 4
	text := configRows(m, inner)
	if avail := h - 2; len(text) > avail && avail > 2 {
		// Rows scroll with j/k; the last row says where the window is.
		body := avail - 1
		top := min(m.cfgTop, len(text)-body)
		text = append(append([]string{}, text[top:top+body]...),
			dimStyle.Render(fmt.Sprintf("… rows %d-%d of %d  j/k scroll", top+1, top+body, len(text))))
	}
	rows := []string{top}
	for i := 0; i < h-2; i++ {
		t := ""
		if i < len(text) {
			t = text[i]
		}
		rows = append(rows, "║ "+fit(t, inner)+" ║")
	}
	bottom := "╚" + strings.Repeat("═", max(w-2, 0)) + "╝"
	cf := m.configFooter()
	if m.toast == "" && m.status == "" {
		cf = " " + m.withOpHint(strings.TrimSpace(cf), w-5) + " "
	}
	switch { // results of U and y show here: this screen has no footer row
	case m.toast != "":
		cf = " " + Trunc(Clean(m.toast), max(w-6, 0)) + " "
	case m.status != "":
		cf = " " + Trunc(Clean(m.status), max(w-6, 0)) + " "
	}
	if fill := w - 3 - ansi.StringWidth(cf); fill >= 0 {
		bottom = "╚═" + cf + strings.Repeat("═", fill) + "╝"
	}
	return append(rows, bottom)
}

// hostRows is the config screen's Host section: the volumes ard watches, the
// current CPU and memory readings and the thresholds behind the header colours.
func hostRows(m Model, add func(...string), section func(string)) {
	h := m.snap.Host
	section("Host")
	if h.Hidden {
		add("  meters hidden: executor k8s runs jobs in pods, not on this machine")
		return
	}
	if !h.Present {
		add("  no host sampler running")
		return
	}
	cpu, mem := "-", "-"
	if h.CPULevel != hoststat.LevelUnknown {
		cpu = fmt.Sprintf("%.0f%%", h.CPU)
	}
	if h.MemLevel != hoststat.LevelUnknown {
		mem = fmt.Sprintf("%.1f/%.0f GiB (%.0f%%)", float64(h.MemUsed)/hoststat.GiB, float64(h.MemTotal)/hoststat.GiB, h.MemPct)
	}
	add("  cpu " + cpu + "   mem " + mem)
	add(ardCPURow(m))
	for _, v := range h.Volumes {
		add(fmt.Sprintf("  disk %s: %s free of %s", Trunc(v.Path, 60), fmtFree(v.Free), fmtFree(v.Total)))
	}
	add(fmt.Sprintf("  thresholds  cpu ?%.0f%% !%.0f%%  mem ?%.0f%% !%.0f%%  disk ?<%.0f GiB !<%.0f GiB (under 1 TiB also ?<%.0f%% !<%.0f%% free)",
		hoststat.CPUWarnEnter, hoststat.CPUCritEnter, hoststat.MemWarnEnter, hoststat.MemCritEnter,
		hoststat.DiskWarnGiB, hoststat.DiskCritGiB, hoststat.DiskWarnPct, hoststat.DiskCritPct))
	if runtime.GOOS == "darwin" && m.snap.Config.ExecutorMode == snapshot.ModeDocker {
		add(dimStyle.Render("  Docker Desktop: job memory is inside the Docker VM, not in the mem meter"))
	}
}

// ardCPURow is "  ard cpu 18%   jobs: #12 7%  scan-x -": the controller's
// and each running job's share of the machine's CPU, `-` when unknown.
func ardCPURow(m Model) string {
	h := m.snap.Host
	ard := "-"
	if h.ArdCPUOK {
		ard = fmt.Sprintf("%.0f%%", h.ArdCPU)
	}
	row := "  ard cpu " + ard
	if len(m.snap.Running) == 0 {
		return row + "   jobs: none"
	}
	var jobs []string
	for _, j := range m.snap.Running {
		label := Trunc(Clean(j.Role), 24)
		if j.Issue > 0 {
			label = fmt.Sprintf("#%d", j.Issue)
		}
		c := "-"
		if j.CPUKnown {
			c = fmt.Sprintf("%.0f%%", j.CPU)
		}
		jobs = append(jobs, label+" "+c)
	}
	return row + "   jobs: " + strings.Join(jobs, "  ")
}
