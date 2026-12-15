package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/snapshot"
)

// jobsRow is one role of the Jobs box.
type jobsRow struct {
	stage, role string
	jobs        snapshot.RoleJobs
	hasJobs     bool
	periods     [4]snapshot.SpendPeriod // session, 24h, 7d, 30d
	capped      bool
}

// jobsColumn is one column of the table: a header and its cells.
type jobsColumn struct {
	head  string
	cells []string // plain text, "" is unknown (drawn as "-")
	fails []int    // jobs column only
}

func moneyCell(p snapshot.SpendPeriod, known bool) string {
	if !known || !p.Any {
		return ""
	}
	s := fmt.Sprintf("$%.2f", p.USD)
	if p.Unpriced > 0 {
		s += "+"
	}
	return s
}

// jobsTable collects the rows: roles with spend in any period or a job this
// session, by session spend, then 24h, then name.
func jobsTable(m Model) []jobsRow {
	sp := m.snap.Spend
	idx := map[[2]string]*jobsRow{}
	var rows []*jobsRow
	get := func(stage, role string) *jobsRow {
		k := [2]string{stage, role}
		if r, ok := idx[k]; ok {
			return r
		}
		r := &jobsRow{stage: stage, role: role}
		idx[k] = r
		rows = append(rows, r)
		return r
	}
	for _, r := range sp.Roles {
		ps := [4]snapshot.SpendPeriod{r.Session, r.Last24h, r.Last7d, r.Last30d}
		if !ps[0].Any && !ps[1].Any && !ps[2].Any && !ps[3].Any {
			continue
		}
		get(r.Stage, r.Role).periods = ps
	}
	for _, j := range m.snap.SessionJobs {
		r := get(j.Stage, j.Role)
		r.jobs, r.hasJobs = j, true
	}
	for _, c := range sp.CappedNow {
		if r, ok := idx[[2]string{c.Stage, c.Role}]; ok && c.Scope == "role" {
			r.capped = true
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.periods[0].USD != b.periods[0].USD {
			return a.periods[0].USD > b.periods[0].USD
		}
		if a.periods[1].USD != b.periods[1].USD {
			return a.periods[1].USD > b.periods[1].USD
		}
		if a.stage != b.stage {
			return a.stage < b.stage
		}
		return a.role < b.role
	})
	out := make([]jobsRow, len(rows))
	for i, r := range rows {
		out[i] = *r
	}
	return out
}

// jobsRows is the body of the Jobs box, w cells wide and at most h rows. When
// space is short it drops, in order: the key and running lines, the 30d and
// 7d columns, the jobs column, rows (folded into "+N more roles"). 24h and
// session stay.
func jobsRows(m Model, w, h int) []string {
	rows := jobsTable(m)
	if len(rows) == 0 {
		return []string{dimStyle.Render("no jobs or spend yet")}
	}
	band := limBand(w)
	roleW := 17
	sessHead := "session"
	if band == limBandS {
		roleW, sessHead = 13, "sess"
	}
	known := !m.snap.SessionFrom.IsZero()

	// Columns by drop level: 0 all, 1 no 30d, 2 no 7d, 3 no jobs, 4 session only.
	build := func(level int) []jobsColumn {
		var cols []jobsColumn
		if level < 3 {
			c := jobsColumn{head: "jobs"}
			for _, r := range rows {
				cell, f := "", 0
				if known && r.hasJobs {
					cell = fmt.Sprint(r.jobs.Done + r.jobs.Failed)
					f = r.jobs.Failed
					if f > 0 {
						cell += fmt.Sprintf(" %d!", f)
					}
				}
				c.cells = append(c.cells, cell)
				c.fails = append(c.fails, f)
			}
			cols = append(cols, c)
		}
		heads := []string{sessHead, "24h", "7d", "30d"}
		n := 4 - min(level, 2)
		if level == 4 {
			n = 1
		}
		for p := 0; p < n; p++ {
			c := jobsColumn{head: heads[p]}
			for _, r := range rows {
				c.cells = append(c.cells, moneyCell(r.periods[p], p > 0 || known))
			}
			cols = append(cols, c)
		}
		return cols
	}
	widths := func(cols []jobsColumn) (ws []int, total int) {
		total = roleW
		for _, c := range cols {
			cw := ansi.StringWidth(c.head)
			for _, s := range c.cells {
				cw = max(cw, ansi.StringWidth(s))
			}
			ws = append(ws, cw)
			total += 1 + cw
		}
		return
	}
	var cols []jobsColumn
	var ws []int
	for level := 0; level <= 4; level++ {
		cols = build(level)
		var total int
		ws, total = widths(cols)
		if total <= w {
			break
		}
		if level == 4 {
			roleW = max(w-total+roleW, 1)
		}
	}

	line := func(role string, cells func(i int) string) string {
		var b strings.Builder
		b.WriteString(role)
		b.WriteString(strings.Repeat(" ", max(roleW-ansi.StringWidth(role), 0)))
		for i := range cols {
			b.WriteString(" ")
			b.WriteString(cells(i))
		}
		return b.String()
	}
	out := []string{dimStyle.Render(line("ROLE", func(i int) string { return padLeft(cols[i].head, ws[i]) }))}
	shown := len(rows)
	fold := 0
	if len(rows)+1 > h {
		shown = max(h-2, 0)
		fold = len(rows) - shown
	}
	for ri := 0; ri < shown; ri++ {
		r := rows[ri]
		name := Trunc(r.stage+":"+r.role, roleW)
		pad := strings.Repeat(" ", max(roleW-ansi.StringWidth(name), 0))
		if r.capped {
			name = yellowStyle.Render(name)
		}
		var b strings.Builder
		b.WriteString(name + pad)
		for i, c := range cols {
			cell := c.cells[ri]
			b.WriteString(" ")
			switch {
			case cell == "":
				b.WriteString(dimStyle.Render(padLeft("-", ws[i])))
			case c.head == "jobs" && c.fails[ri] > 0:
				bang := fmt.Sprintf(" %d!", c.fails[ri])
				base := strings.TrimSuffix(cell, bang)
				b.WriteString(padLeft(base, ws[i]-len(bang)) + redStyle.Render(bang))
			default:
				b.WriteString(padLeft(cell, ws[i]))
			}
		}
		out = append(out, b.String())
	}
	if fold > 0 {
		out = append(out, dimStyle.Render(fmt.Sprintf("+%d more roles", fold)))
	}
	// Spare rows hold the key and the running count.
	if spare := h - len(out); spare >= 3 && len(cols) > 0 && cols[0].head == "jobs" {
		out = append(out, "", dimStyle.Render(Trunc("jobs = ended this session; 1! = 1 failed", w)))
		spare -= 2
		if spare >= 1 {
			out = append(out, dimStyle.Render(Trunc(fmt.Sprintf("running now: %d (see Running)", len(m.snap.Running)), w)))
		}
	} else if spare >= 1 {
		out = append(out, dimStyle.Render(Trunc(fmt.Sprintf("running now: %d (see Running)", len(m.snap.Running)), w)))
	}
	if len(out) > h && h > 0 {
		out = out[:h]
	}
	return out
}

// jobsTitleCount is the Jobs title count: jobs ended this session and running.
func jobsTitleCount(s snapshot.Snapshot) int {
	n := len(s.Running)
	for _, j := range s.SessionJobs {
		n += j.Done + j.Failed
	}
	return n
}
