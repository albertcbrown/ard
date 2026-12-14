package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// Bands of the Budget & limits box, by inner width.
const (
	limBandS = iota // under 34: compact grid
	limBandM        // 34-47: stacked list
	limBandL        // 48 and up: table
)

func limBand(w int) int {
	switch {
	case w < 34:
		return limBandS
	case w < 48:
		return limBandM
	}
	return limBandL
}

// limOpts says what a level of the box shows. Levels run from the fullest
// to the most compact; the first one whose rows fit the box height is used.
type limOpts struct {
	spacers   bool // blank rows and section headings
	status    bool // the status word (L only)
	note      bool // unpriced / partial-30d note
	modelWins bool // model weekly windows as rows, else `+N windows`
	pausedRow bool // paused detail rows, else a count in the title
	longer    bool // 7d and 30d (S: the 7d/30d row; M: their rows)
}

var limLevels = []limOpts{
	{true, true, true, true, true, true},
	{false, true, true, true, true, true},
	{false, false, false, true, true, true},
	{false, false, false, false, true, true},
	{false, false, false, false, false, true},
	{false, false, false, false, false, false},
}

// lr joins left and right with spaces so the line is exactly w cells wide.
func lr(left, right string, w int) string {
	rw := ansi.StringWidth(right)
	if rw >= w {
		return ansi.Truncate(right, w, "…")
	}
	if lw := ansi.StringWidth(left); lw+rw+1 > w {
		left = ansi.Truncate(left, w-rw-1, "…")
	}
	return left + strings.Repeat(" ", max(w-ansi.StringWidth(left)-rw, 0)) + right
}

func padR(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(w-ansi.StringWidth(s), 0))
}

func padL(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return strings.Repeat(" ", max(w-ansi.StringWidth(s), 0)) + s
}

// limLabel is a window's display label; narrow is the 4-column form.
func limLabel(name string, narrow bool) string {
	long, short := "", ""
	switch name {
	case "five_hour":
		long, short = "5-hour", "5h"
	case "seven_day":
		long, short = "weekly", "wk"
	case "seven_day_opus":
		long, short = "w. opus", "opus"
	case "seven_day_sonnet":
		long, short = "w. sonnet", "son"
	default:
		if narrow {
			return Trunc(name, 3)
		}
		return Trunc(name, 9)
	}
	if narrow {
		return short
	}
	return long
}

func limStatusWord(s string) string {
	switch s {
	case "allowed":
		return "ok"
	case "allowed_warning":
		return "warn"
	case "rejected":
		return "hit"
	}
	return Trunc(s, 5)
}

// limitsMoney is `$1.03`, `$1.03+` when some steps were unpriced, `-` (dim)
// when nothing was recorded.
func limMoney(p snapshot.SpendPeriod) string {
	if !p.Any {
		return dimStyle.Render("-")
	}
	s := fmt.Sprintf("$%.2f", p.USD)
	if p.Unpriced > 0 {
		s += "+"
	}
	return s
}

// limWindows orders the windows: 5-hour, weekly, then the rest as read.
func limWindows(ws []snapshot.WindowView) (main, rest []snapshot.WindowView) {
	for _, name := range []string{"five_hour", "seven_day"} {
		for _, x := range ws {
			if x.Window == name {
				main = append(main, x)
			}
		}
	}
	for _, x := range ws {
		if x.Window != "five_hour" && x.Window != "seven_day" {
			rest = append(rest, x)
		}
	}
	return main, rest
}

// limBlocked reports whether a block covers the window's family.
func limBlocked(s snapshot.LimitsView, window string) bool {
	for _, b := range s.Blocks {
		if b.Family == "" || strings.Contains(window, b.Family) {
			return true
		}
	}
	return false
}

// limitRows draws the Budget & limits box content for an inner width w and
// height h. paused is the count to show in the title when the paused detail
// had to be dropped.
func limitRows(m Model, g dashGlyphs, w, h int) (rows []string, paused int) {
	for i, o := range limLevels {
		rows = limBuild(m, g, w, o)
		if len(rows) <= h || i == len(limLevels)-1 {
			if !o.pausedRow {
				paused = len(m.snap.Paused)
			}
			break
		}
	}
	if len(rows) > h {
		rows = rows[:max(h, 0)]
	}
	return rows, paused
}

func limBuild(m Model, g dashGlyphs, w int, o limOpts) []string {
	band := limBand(w)
	s := m.snap
	now := m.clock()
	narrow := band == limBandS
	labW, cdW := 9, 9
	if narrow {
		labW, cdW = 3, 7
	}
	withStatus := o.status && band == limBandL
	var rows []string
	blank := func() {
		if o.spacers {
			rows = append(rows, "")
		}
	}
	heading := func(l, r string) {
		if o.spacers && !narrow {
			rows = append(rows, dimStyle.Render(lr(l, r, w)))
		}
	}

	// Limits.
	mainW, restW := limWindows(s.Limits.Windows)
	bw := w - labW - 1 - 1 - 4 - 1 - cdW
	if withStatus {
		bw -= 6
	}
	bw = max(bw, 3)
	row := func(x snapshot.WindowView) string {
		stale := !x.ResetsAt.IsZero() && !x.ResetsAt.After(now)
		cd := "-"
		switch {
		case stale:
			cd = "reset"
		case !x.ResetsAt.IsZero():
			cd = remaining(x.ResetsAt.Sub(now))
		}
		body := padR(limLabel(x.Window, narrow), labW+1) + dashBar(x.Utilization, bw, g.bfill, g.bempty) + " " + padL(fmt.Sprintf("%.0f%%", x.Utilization*100), 4)
		if withStatus {
			body += " " + padR(limStatusWord(x.Status), 5)
		}
		st := lipglossNone
		switch {
		case stale:
			st = dimStyle
		case x.Status == "rejected" || limBlocked(s.Limits, x.Window):
			st = redStyle
		case x.Status == "allowed_warning":
			st = yellowStyle
		}
		body = st.Render(body)
		cds := padL(cd, cdW)
		if stale || cd == "-" {
			cds = dimStyle.Render(cds)
		}
		return body + " " + cds
	}
	if len(mainW)+len(restW) == 0 {
		msg := "no reading yet"
		if s.Config.AuthMode == "apikey" || strings.Contains(strings.ToUpper(s.Config.AuthInUse), "API_KEY") {
			msg = "n/a (API key)"
		}
		rows = append(rows, lr("limits", dimStyle.Render(msg), w))
	} else {
		switch band {
		case limBandL:
			heading("LIMIT", "resets in")
		case limBandM:
			heading("LIMITS", "used   resets in")
		}
		for _, x := range mainW {
			rows = append(rows, row(x))
		}
		if o.modelWins {
			for _, x := range restW {
				rows = append(rows, row(x))
			}
		} else if len(restW) > 0 {
			more := fmt.Sprintf("+%d window", len(restW))
			if len(restW) > 1 {
				more += "s"
			}
			rows = append(rows, dimStyle.Render(more))
		}
	}

	// Spend.
	sp := s.Spend
	lab30 := "30d"
	if !sp.Since30d.IsZero() {
		lab30 = "30d*"
	}
	switch band {
	case limBandS:
		half := (w - 2) / 2
		cell := func(l string, p snapshot.SpendPeriod, cw int) string {
			return lr(l, limMoney(p), cw)
		}
		rows = append(rows, cell("sess", sp.Session, half)+"  "+cell("24h", sp.Last24h, w-2-half))
		if o.longer {
			rows = append(rows, cell("7d", sp.Last7d, half)+"  "+cell(lab30, sp.Last30d, w-2-half))
		}
	case limBandM:
		blank()
		heading("SPEND", "")
		rows = append(rows, lr("session", limMoney(sp.Session), w), lr("last 24h", limMoney(sp.Last24h), w))
		if o.longer {
			rows = append(rows, lr("last 7d", limMoney(sp.Last7d), w), lr("last "+lab30, limMoney(sp.Last30d), w))
		}
	default:
		blank()
		cw := (w - 9) / 4
		cols := func(a, b, c, d string) string {
			return padR("", 9) + padL(a, cw) + padL(b, cw) + padL(c, cw) + padL(d, w-9-3*cw)
		}
		rows = append(rows, dimStyle.Render(cols("session", "24h", "7d", lab30)))
		rows = append(rows, cols(limMoney(sp.Session), limMoney(sp.Last24h), limMoney(sp.Last7d), limMoney(sp.Last30d)))
	}
	if o.note {
		var parts []string
		if n := max(sp.Session.Unpriced, sp.Last24h.Unpriced, sp.Last7d.Unpriced, sp.Last30d.Unpriced); n > 0 {
			word := "steps"
			if n == 1 {
				word = "step"
			}
			parts = append(parts, fmt.Sprintf("%d %s unpriced (not in totals)", n, word))
		}
		if !sp.Since30d.IsZero() {
			parts = append(parts, "* since "+tz().In(sp.Since30d).Format("Jan 2"))
		}
		if len(parts) > 0 {
			rows = append(rows, dimStyle.Render(padL(Trunc(strings.Join(parts, "; "), w), w)))
		}
	}
	blank()

	// Cap.
	fig := "$-"
	if sp.Today.Any {
		fig = fmt.Sprintf("$%.2f", sp.Today.USD)
	}
	if sp.Today.Unpriced > 0 && sp.Today.Any {
		fig += "+"
	}
	frac := 0.0
	if sp.RepoCap > 0 {
		sep := " / "
		if narrow {
			sep = "/"
		}
		fig += fmt.Sprintf("%s$%.0f", sep, sp.RepoCap)
		frac = sp.Today.USD / sp.RepoCap
		if sp.RepoCapOverride {
			if narrow {
				fig += " (ovr)"
			} else {
				fig += fmt.Sprintf(" (override, config $%.0f)", sp.RepoCapConfig)
			}
		}
	}
	capLab := "today"
	if sp.RepoCap > 0 && narrow {
		capLab = "cap"
	}
	capBarW := w - labW - 1 - 1 - ansi.StringWidth(fig)
	if sp.RepoCap > 0 && capBarW >= 3 {
		st := lipglossNone
		repoCapped := false
		for _, c := range sp.CappedNow {
			if c.Scope == "repo" {
				repoCapped = true
			}
		}
		switch {
		case repoCapped:
			st = redStyle
		case frac >= 0.8:
			st = yellowStyle
		}
		rows = append(rows, padR(capLab, labW+1)+st.Render(dashBar(frac, capBarW, g.bfill, g.bempty))+" "+fig)
	} else {
		rows = append(rows, lr(capLab, fig, w))
	}

	// Paused.
	switch {
	case len(s.Paused) == 0:
		if o.pausedRow {
			rows = append(rows, lr("paused", dimStyle.Render("none"), w))
		}
	case o.pausedRow:
		for i, p := range s.Paused {
			who := Trunc(p.Family+p.Role, 14)
			if who == "" {
				who = "all"
			}
			in := "resumes in " + remaining(p.At.Sub(now))
			if narrow {
				in = "in " + remaining(p.At.Sub(now))
			} else {
				in = p.Kind + ", " + in
			}
			lab := ""
			if i == 0 {
				lab = "paused"
			}
			rows = append(rows, lr(lab, who+"  "+in, w))
		}
	}
	return rows
}

var lipglossNone = lipgloss.NewStyle()
