package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/hoststat"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// Width bands for the header (see docs/proposal.md, "Header").
const (
	hdrFullMeters = 120 // below this, mem shows a percent and disk drops "free"
	hdrSparkMin   = 160 // sparklines only from this width
	hdrArdMin     = 160 // the dim "(ard N%)" after cpu only from this width
	hdrVersionMin = 100 // below this the version is dropped
	hdrTinyMax    = 40  // below this only a red meter survives, as "!disk"
	hdrGreenMin   = 60  // below this green meters are hidden
)

// meter is one header reading in its three widths.
type meter struct {
	level          hoststat.Level
	full, mid, cmp string // text without the marker
	tiny           string // "!disk" form, for a red meter at the narrowest
	spark          string
	ard            string // " (ard 18%)", dim, shown only with the sparklines; "" when unknown
}

func levelStyle(l hoststat.Level) lipgloss.Style {
	switch l {
	case hoststat.LevelOK:
		return greenStyle
	case hoststat.LevelWarn:
		return yellowStyle
	case hoststat.LevelCrit:
		return redStyle
	}
	return dimStyle
}

// marker is "!" for red and "?" for yellow, in every mode; never "~".
func marker(l hoststat.Level) string {
	switch l {
	case hoststat.LevelCrit:
		return "!"
	case hoststat.LevelWarn:
		return "?"
	}
	return ""
}

func fmtFree(b uint64) string {
	g := float64(b) / hoststat.GiB
	switch {
	case g >= 1024:
		return fmt.Sprintf("%.1fT", g/1024)
	case g >= 10:
		return fmt.Sprintf("%.0fG", g)
	}
	return fmt.Sprintf("%.1fG", g)
}

func sparkline(h []float64, n int, ascii bool) string {
	if len(h) == 0 {
		return ""
	}
	if len(h) > n {
		h = h[len(h)-n:]
	}
	set := []rune("▁▂▃▄▅▆▇█")
	if ascii {
		set = []rune("._-=+*#%")
	}
	var b strings.Builder
	for _, v := range h {
		i := int(v / 100 * float64(len(set)))
		b.WriteRune(set[max(0, min(len(set)-1, i))])
	}
	return b.String()
}

// hostMeters builds the three meters; nil when none may be shown.
func hostMeters(m Model) []meter {
	h := m.snap.Host
	if !h.Present || h.Hidden {
		return nil
	}
	unk := func(l hoststat.Level) bool { return l == hoststat.LevelUnknown }
	cpu := meter{level: h.CPULevel, tiny: "cpu", spark: sparkline(h.CPUHist, 10, m.ascii)}
	if unk(h.CPULevel) {
		cpu.full, cpu.mid, cpu.cmp = "cpu -", "cpu -", "c-"
	} else {
		cpu.full = fmt.Sprintf("cpu %.0f%%", h.CPU)
		cpu.mid, cpu.cmp = cpu.full, fmt.Sprintf("c%.0f%%", h.CPU)
	}
	if h.ArdCPUOK {
		cpu.ard = fmt.Sprintf(" (ard %.0f%%)", h.ArdCPU)
	}
	mem := meter{level: h.MemLevel, tiny: "mem", spark: sparkline(h.MemHist, 10, m.ascii)}
	if unk(h.MemLevel) {
		mem.full, mem.mid, mem.cmp = "mem -", "mem -", "m-"
	} else {
		mem.full = fmt.Sprintf("mem %.1f/%.0fG", float64(h.MemUsed)/hoststat.GiB, float64(h.MemTotal)/hoststat.GiB)
		mem.mid, mem.cmp = fmt.Sprintf("mem %.0f%%", h.MemPct), fmt.Sprintf("m%.0f%%", h.MemPct)
	}
	disk := meter{level: h.Disk, tiny: "disk"}
	if v, ok := h.WorstVolume(); ok && !unk(h.Disk) {
		f := fmtFree(v.Free)
		disk.full, disk.mid, disk.cmp = "disk "+f+" free", "disk "+f, "d"+f
	} else {
		disk.full, disk.mid, disk.cmp = "disk -", "disk -", "d-"
	}
	return []meter{cpu, mem, disk}
}

// renderMeters joins the meters in one form: 0 full, 1 mid, 2 compact,
// 3 compact without green, 4 red tiny. Empty when nothing is left.
func renderMeters(ms []meter, form int, sparks, ard bool) string {
	var parts []string
	for _, mt := range ms {
		if form >= 3 && mt.level != hoststat.LevelWarn && mt.level != hoststat.LevelCrit {
			continue
		}
		if form == 4 && mt.level != hoststat.LevelCrit {
			continue
		}
		txt := mt.full
		switch form {
		case 1:
			txt = mt.mid
		case 2, 3:
			txt = mt.cmp
		case 4:
			txt = mt.tiny
		}
		st := levelStyle(mt.level)
		if form == 0 && ard && mt.ard != "" {
			// The ard note is dim and sits right after the reading; it is cut
			// before any meter is dropped.
			s := st.Render(marker(mt.level)+txt) + dimStyle.Render(mt.ard)
			if sparks && mt.spark != "" {
				s += st.Render(" " + mt.spark)
			}
			parts = append(parts, s)
			continue
		}
		if form == 0 && sparks && mt.spark != "" {
			txt += " " + mt.spark
		}
		parts = append(parts, st.Render(marker(mt.level)+txt))
	}
	sep := "  "
	if form >= 2 {
		sep = " "
	}
	return strings.Join(parts, sep)
}

// meterSegment picks the widest meter form that fits next to a left side of
// width leftW in a w-wide row. It returns an empty string when no form fits.
func meterSegment(ms []meter, leftW, w int) string {
	if len(ms) == 0 {
		return ""
	}
	first := 0
	switch {
	case w < hdrTinyMax:
		first = 4
	case w < hdrGreenMin:
		first = 3
	case w < hdrFullMeters:
		first = 1
	}
	for f := first; f <= 4; f++ {
		for _, ard := range []bool{true, false} {
			if ard && (f != 0 || w < hdrArdMin) {
				continue
			}
			seg := renderMeters(ms, f, f == 0 && w >= hdrSparkMin, ard)
			if seg == "" {
				continue
			}
			if leftW+2+ansi.StringWidth(seg) <= w {
				return seg
			}
		}
	}
	return ""
}

// header1 is row 1 of the shared frame: Ard v0.1.2, repo, [n view], host,
// and the meters at the right. Every row is exactly w wide.
func header1(m Model, w int) string {
	ms := hostMeters(m)
	ver := ""
	if m.version != "" && w >= hdrVersionMin {
		ver = " " + dimStyle.Render("v"+strings.TrimPrefix(Clean(m.version), "v"))
	}
	v := m.view
	if v < 1 || v > 6 {
		v = 3
	}
	tag := fmt.Sprintf("[%d %s]", v, viewNames[v-1])
	host := ""
	if m.snap.Config.HostUntrusted {
		host = "  " + dimStyle.Render("host") // a standing setting, not a task; never blinks
	}
	if m.snap.DockerDown && w >= hdrVersionMin {
		host += "  " + redStyle.Render("docker: unavailable")
	}
	left := func(repoMax int, withTag bool) string {
		l := titleStyle.Render("Ard") + ver + "  " + Trunc(m.Repo, repoMax)
		if withTag {
			l += "  " + tag
		}
		return l + host
	}
	full := left(1<<20, true)
	if seg := meterSegment(ms, ansi.StringWidth(full), w); seg != "" {
		return full + strings.Repeat(" ", w-ansi.StringWidth(full)-ansi.StringWidth(seg)) + seg
	}
	// The repo is cut before a non-green meter is dropped; the view tag goes
	// only when that is not enough. "host" is never dropped while it fits.
	for _, withTag := range []bool{true, false} {
		for f := 3; f <= 4; f++ {
			seg := renderMeters(ms, f, false, false)
			if seg == "" || (f == 3 && w < hdrTinyMax) {
				continue
			}
			room := w - 2 - ansi.StringWidth(seg) - (ansi.StringWidth(left(1<<20, withTag)) - ansi.StringWidth(Clean(m.Repo)))
			if room >= 4 {
				l := left(room, withTag)
				return l + strings.Repeat(" ", w-ansi.StringWidth(l)-ansi.StringWidth(seg)) + seg
			}
		}
	}
	if ansi.StringWidth(full) > w {
		full = left(1<<20, false)
	}
	return padRow(full, w)
}

// padRow cuts a row to w and pads it with spaces to exactly w columns.
func padRow(s string, w int) string {
	s = ansi.Truncate(s, w, "")
	if g := w - ansi.StringWidth(s); g > 0 {
		s += strings.Repeat(" ", g)
	}
	return s
}

// clockText is the snapshot time as HH:MM in the display zone (#749), with
// the zone abbreviation when zone is set.
func clockText(s snapshot.Snapshot, zone bool) string {
	if zone {
		return tz().Clock(s.TakenAt)
	}
	return tz().Short(s.TakenAt)
}

// limitText is "5h n% · 7d n%" from the five_hour and seven_day windows.
func limitText(s snapshot.Snapshot, ascii, h5, d7 bool) string {
	var parts []string
	for _, x := range s.Limits.Windows {
		switch {
		case x.Window == "five_hour" && h5:
			parts = append(parts, fmt.Sprintf("5h %.0f%%", x.Utilization*100))
		case x.Window == "seven_day" && d7:
			parts = append(parts, fmt.Sprintf("7d %.0f%%", x.Utilization*100))
		}
	}
	sep := " · "
	if ascii {
		sep = " - "
	}
	return strings.Join(parts, sep)
}

// header2 is row 2: health word, clock, spend, limits, then right (the
// meters on drill-in pages) at the right edge. Segments drop in this order:
// the "today" label, 7d, 5h, the clock's zone. The health word stays.
func header2(m Model, w int, rights []string, level int) string {
	s := m.snap
	hw := healthWord(s)
	switch hw {
	case "ok":
		hw = greenStyle.Render(hw)
	case "paused":
		hw = yellowStyle.Render(hw)
	default:
		hw = redStyle.Render(hw)
	}
	cap := ""
	if s.Spend.RepoCap > 0 {
		cap = fmt.Sprintf("/$%.2f", s.Spend.RepoCap)
		if s.Spend.RepoCap == float64(int(s.Spend.RepoCap)) {
			cap = fmt.Sprintf("/$%.0f", s.Spend.RepoCap)
		}
	}
	spend := fmt.Sprintf("$%.2f%s", s.Spend.RepoUSD, cap)
	type variant struct {
		label, h5, d7, zone bool
	}
	for _, v := range []variant{{true, true, true, true}, {false, true, true, true}, {false, true, false, true}, {false, false, false, true}, {false, false, false, false}} {
		l := hw + "  " + clockText(s, v.zone) + "  "
		if v.label {
			l += "today "
		}
		l += spend
		if lt := limitText(s, m.ascii, v.h5, v.d7); lt != "" {
			l += "  " + lt
		}
		right := ""
		for _, c := range rights {
			if ansi.StringWidth(l)+2+ansi.StringWidth(c) <= w {
				right = c
				break
			}
		}
		if right != "" || ansi.StringWidth(l)+2 <= w || !v.zone {
			if right != "" {
				pad := strings.Repeat(" ", w-ansi.StringWidth(l)-ansi.StringWidth(right))
				switch level {
				case asOfRed:
					right = redStyle.Render(right)
				case asOfYellow:
					right = yellowStyle.Render(right)
				default:
					right = dimStyle.Render(right)
				}
				l += pad + right
			}
			return padRow(l, w)
		}
	}
	return padRow(hw, w)
}

// drillMeters is the meter segment for the right of a drill-in page's row 2,
// sized to the room left of leftW columns.
func drillMeters(m Model, leftW, w int) string {
	return meterSegment(hostMeters(m), leftW, w)
}

// withMeters puts the host meters at the right of a drill-in page's row 2
// when they fit; the row gets no longer.
func withMeters(m Model, row string, w int) string {
	seg := drillMeters(m, ansi.StringWidth(row), w)
	if seg == "" {
		return row
	}
	return row + strings.Repeat(" ", w-ansi.StringWidth(row)-ansi.StringWidth(seg)) + seg
}
