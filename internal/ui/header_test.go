package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/snapshot"
)

const gib = 1 << 30

func hostSnap(cpu, mem, disk hoststat.Level) snapshot.Snapshot {
	s := fixed()
	s.Config.HostUntrusted = true
	s.Limits.Windows = []snapshot.WindowView{{Window: "five_hour", Utilization: 0.92}, {Window: "seven_day", Utilization: 0.11}}
	hist := []float64{5, 20, 40, 60, 80, 95}
	s.Host = hoststat.HostView{Present: true, CPU: 93, CPULevel: cpu, MemUsed: 27*gib + gib/5, MemTotal: 32 * gib, MemPct: 85, MemLevel: mem,
		Volumes: []hoststat.Volume{{Path: "/h", Free: 120 * gib, Total: 1000 * gib, Level: disk}}, Disk: disk,
		CPUHist: hist, MemHist: hist}
	return s
}

func longRepo(m Model) Model {
	m.Repo = "albertcbrown/ard"
	return m
}

func headerRows(m Model, w int) []string {
	return strings.Split(ansi.Strip(strings.Join(frameTop(m, w), "\n")), "\n")
}

func TestHeaderWidthsExact(t *testing.T) {
	for _, s := range []snapshot.Snapshot{hostSnap(hoststat.LevelCrit, hoststat.LevelWarn, hoststat.LevelWarn), hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK), fixed()} {
		for _, w := range []int{200, 160, 159, 120, 119, 100, 99, 80, 79, 60, 40, 20} {
			m := model(w, 30, s)
			for i, r := range frameTop(m, w) {
				if got := ansi.StringWidth(r); got != w {
					t.Errorf("w=%d row %d width %d: %q", w, i+1, got, ansi.Strip(r))
				}
			}
		}
	}
}

func TestHeaderDropSteps(t *testing.T) {
	s := hostSnap(hoststat.LevelCrit, hoststat.LevelWarn, hoststat.LevelWarn)
	cases := []struct {
		w    int
		want []string
		not  []string
	}{
		{200, []string{"Ard v0.1.2", "!cpu 93%", "?mem 27.2/32G", "?disk 120G free"}, nil},
		{120, []string{"!cpu 93%", "?mem 27.2/32G", "?disk 120G free"}, nil},
		{119, []string{"!cpu 93%", "?mem 85%", "?disk 120G"}, []string{"free", "/32G"}},
		{100, []string{"Ard v0.1.2", "?mem 85%"}, nil},
		{99, []string{"Ard  ", "host"}, []string{"v0.1.2"}},
		{70, []string{"!c93%", "?m85%", "?d120G", "host"}, []string{"cpu 93"}},
		{40, []string{"!cpu", "host"}, []string{"?m85%"}},
	}
	for _, c := range cases {
		row := headerRows(longRepo(model(c.w, 30, s)), c.w)[0]
		for _, w := range c.want {
			if !strings.Contains(row, w) {
				t.Errorf("w=%d missing %q in %q", c.w, w, row)
			}
		}
		for _, n := range c.not {
			if strings.Contains(row, n) {
				t.Errorf("w=%d has %q in %q", c.w, n, row)
			}
		}
	}
}

func TestHeaderMarkersAndNoTilde(t *testing.T) {
	for _, ascii := range []bool{false, true} {
		s := hostSnap(hoststat.LevelCrit, hoststat.LevelWarn, hoststat.LevelOK)
		m := model(160, 30, s)
		m.ascii = ascii
		out := strings.Join(headerRows(m, 160), "\n")
		if !strings.Contains(out, "!cpu") || !strings.Contains(out, "?mem") || strings.Contains(out, "!disk") || strings.Contains(out, "?disk") {
			t.Errorf("ascii=%v markers: %q", ascii, out)
		}
		if strings.Contains(out, "~") {
			t.Errorf("ascii=%v: tilde in header", ascii)
		}
	}
	// green has no marker
	row := headerRows(model(160, 30, hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)), 160)[0]
	if strings.ContainsAny(row, "!?~") {
		t.Errorf("green row has a marker: %q", row)
	}
}

func TestHeaderGreenHiddenNarrowRedSurvives(t *testing.T) {
	green := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	if row := headerRows(model(50, 30, green), 50)[0]; strings.Contains(row, "cpu") || strings.Contains(row, "c93") {
		t.Errorf("green meters shown at 50: %q", row)
	}
	red := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelCrit)
	for _, w := range []int{60, 50, 40} {
		_ = w
		if row := headerRows(longRepo(model(w, 30, red)), w)[0]; !strings.Contains(row, "!d120G") && !strings.Contains(row, "!disk") {
			t.Errorf("red disk lost at %d: %q", w, row)
		}
		if row := headerRows(longRepo(model(w, 30, red)), w)[0]; !strings.Contains(row, "host") {
			t.Errorf("host dropped at %d: %q", w, row)
		}
	}
}

func TestHeaderSparklinesOnlyWide(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	if row := headerRows(model(160, 30, s), 160)[0]; !strings.ContainsAny(row, "▁▂▃▄▅▆▇█") {
		t.Errorf("no sparkline at 160: %q", row)
	}
	if row := headerRows(model(159, 30, s), 159)[0]; strings.ContainsAny(row, "▁▂▃▄▅▆▇█") {
		t.Errorf("sparkline at 159: %q", row)
	}
	m := model(160, 30, s)
	m.ascii = true
	if row := headerRows(m, 160)[0]; strings.ContainsAny(row, "▁▂▃▄▅▆▇█") {
		t.Errorf("unicode sparkline in ascii: %q", row)
	}
}

func TestHeaderUnknownAndHidden(t *testing.T) {
	s := hostSnap(hoststat.LevelUnknown, hoststat.LevelUnknown, hoststat.LevelUnknown)
	if row := headerRows(model(160, 30, s), 160)[0]; !strings.Contains(row, "cpu -") || !strings.Contains(row, "disk -") {
		t.Errorf("unknown not dim dash: %q", row)
	}
	s.Host.Hidden = true
	if row := headerRows(model(160, 30, s), 160)[0]; strings.Contains(row, "cpu") {
		t.Errorf("k8s shows meters: %q", row)
	}
}

func TestHeaderRow2(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	row := headerRows(model(120, 30, s), 120)[1]
	if !strings.Contains(row, "paused  04:00 PST  today $3.50/$20  5h 92% · 7d 11%") {
		t.Errorf("row 2: %q", row)
	}
	row = headerRows(model(30, 30, s), 30)[1]
	if !strings.HasPrefix(row, "paused") {
		t.Errorf("health word dropped: %q", row)
	}
}

func TestDrillInMeters(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	m := model(120, 30, s)
	row := withMeters(m, "open · not blocked", 120)
	if ansi.StringWidth(row) != 120 || !strings.HasSuffix(ansi.Strip(row), "disk 120G free") {
		t.Errorf("drill-in row: %q", ansi.Strip(row))
	}
}

func TestHeaderGoldens(t *testing.T) {
	alerts := hostSnap(hoststat.LevelCrit, hoststat.LevelWarn, hoststat.LevelWarn)
	goldenFile(t, "header-alerts-80x24", Render(longRepo(model(80, 24, alerts))))
	goldenFile(t, "header-alerts-160x45", Render(longRepo(model(160, 45, alerts))))
	m := longRepo(model(80, 24, alerts))
	m.ascii = true
	goldenFile(t, "header-ascii-80x24", Render(m))
	k := alerts
	k.Host.Hidden = true
	goldenFile(t, "header-k8s-120x40", Render(longRepo(model(120, 40, k))))
}

func TestArdCPUGoldens(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	s.Host.ArdCPU, s.Host.ArdCPUOK = 18, true
	if len(s.Running) > 0 {
		s.Running[0].CPU, s.Running[0].CPUKnown = 12.4, true
		// A second job whose first reading is not in yet shows `-`.
		j := s.Running[0]
		j.JobID, j.Issue, j.Stage, j.Role, j.CPU, j.CPUKnown = j.JobID+"-2", j.Issue+1, "review", "eng-review", 0, false
		s.Running = append(s.Running, j)
	}
	// View 1 shows the Running box with its CPU column.
	for _, sz := range [][2]int{{80, 24}, {160, 45}, {200, 60}} {
		m := longRepo(dashModel(sz[0], sz[1], s))
		checkFrame(t, Render(m), sz[0], sz[1])
		goldenFile(t, fmt.Sprintf("ardcpu-%dx%d", sz[0], sz[1]), Render(m))
	}
}

func TestHeaderArdCPU(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelOK)
	s.Host.ArdCPU, s.Host.ArdCPUOK = 18, true
	for _, w := range []int{160, 200} {
		if row := headerRows(model(w, 30, s), w)[0]; !strings.Contains(row, "cpu 93% (ard 18%)") {
			t.Errorf("w=%d no ard cpu: %q", w, row)
		}
	}
	if row := headerRows(model(159, 30, s), 159)[0]; strings.Contains(row, "ard 18") {
		t.Errorf("ard cpu at 159: %q", row)
	}
	m := model(160, 30, s)
	m.ascii = true
	if row := headerRows(m, 160)[0]; !strings.Contains(row, "(ard 18%)") {
		t.Errorf("ascii: %q", row)
	}
	s.Host.ArdCPUOK = false
	if row := headerRows(model(200, 30, s), 200)[0]; strings.Contains(row, "ard 18") {
		t.Errorf("unknown shown: %q", row)
	}
	s.Host.ArdCPUOK, s.Host.Hidden = true, true
	if row := headerRows(model(200, 30, s), 200)[0]; strings.Contains(row, "ard 18") {
		t.Errorf("hidden shown: %q", row)
	}
	// Rows keep their width at every size with the note on.
	s.Host.Hidden = false
	for w := 100; w <= 200; w += 7 {
		for _, r := range headerRows(model(w, 30, s), w) {
			if got := ansi.StringWidth(r); got != w {
				t.Errorf("w=%d row width %d", w, got)
			}
		}
	}
}

func TestHeaderDockerUnavailable(t *testing.T) {
	s := hostSnap(hoststat.LevelOK, hoststat.LevelOK, hoststat.LevelCrit)
	for _, w := range []int{200, 120, 100} {
		if row := headerRows(model(w, 30, s), w)[0]; strings.Contains(row, "docker: unavailable") {
			t.Errorf("shown when docker is up at %d: %q", w, row)
		}
		s.DockerDown = true
		if row := headerRows(model(w, 30, s), w)[0]; !strings.Contains(row, "docker: unavailable") {
			t.Errorf("missing at %d: %q", w, row)
		}
		s.DockerDown = false
	}
	s.DockerDown = true
	for _, w := range []int{80, 60, 40} {
		row := headerRows(longRepo(model(w, 30, s)), w)[0]
		if strings.Contains(row, "docker: unavailable") {
			t.Errorf("shown at narrow %d: %q", w, row)
		}
		if !strings.Contains(row, "!d120G") && !strings.Contains(row, "!disk") {
			t.Errorf("red disk lost at %d: %q", w, row)
		}
	}
}
