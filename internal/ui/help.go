package ui

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/albertcbrown/ard/internal/keymap"
)

// helpSection is one titled group of help rows. The title is empty for the
// text of views that have no page-specific help yet.
type helpSection struct {
	Title string
	Rows  []string
}

// helpText is the shared help of the views without page-specific help.
var helpText = []string{
	"Keys act on the selected issue. Anything that changes GitHub asks first.",
	"",
	"Navigate",
	"  j/k  down/up      move selection (1: box; 5: Do next)",
	"  enter             open the issue detail (view 1: the focused box's pick; 5: expand)",
	"  [ / ]             view 3: previous / next detail tab (Why, Plan, Jobs, Log, Labels)",
	"  Log tab           view 3: v raw/parsed, s autoscroll, up/down/pgup/pgdn scroll, g/G top/bottom, w wrap, left/right scroll sideways (wrap off); the job page and scanner log too",
	"  esc               close help; back to the list; collapse the card (detail: up/down row, left/right panel, enter open, pgup/pgdn text)",
	"  scanner page      view 1 Next tick: enter on a scanner row; up/down run, enter its log (finished: redacted copy only)",
	"  job page          up/down file, enter view the file (read-only), esc back; the log is the committed redacted copy only",
	"",
	"Views",
	"  1-6  tab/shift+tab   switch to view 1-6 / next or previous view",
	"                       1 Dashboard  2 Agents  3 Master-detail  4 Timeline  5 Calm  6 Issue list",
	"",
	"Header meters (top right)",
	"  cpu, mem and disk free of this machine; green ok, ? yellow warn, ! red critical, - unknown",
	"  disk shows the fullest volume; c config lists the thresholds; none are shown under executor k8s",
	"",
	"Act on the selected issue",
	"  a                 approve: add ard:approved (asks y/N)",
	"  h                 needs-human: toggle ard:needs-human (asks y/N)",
	"  H                 hold: toggle ard:hold (asks y/N)",
	"  t                 retry: clear ard:executor:failed on a failed issue (asks y/N)",
	"  o                 open the issue in the browser",
	"  n                 view 1, Next tick box: wake the selected loop now; on a scanner row, run it now (asks y/N)",
	"",
	"Controller",
	"  c                 config screen: how this serve is set up (j/k scroll; esc/c close)",
	"  p                 pause / unpause (pause file, asks before unpausing)",
	"  + / -             raise / lower max_pods (1..min(2x config,16)); lowering drains, never kills",
	"  R / r  ctrl+l     R (views 2 and 6): reload issues from GitHub (wakes the mirror poller); r, ctrl+l: wipe and redraw only",
	"  q                 quit (asks)",
	"  ctrl+c            stop now",
	"",
	"dry-run: the pause file and slot override still apply locally; they are local controls, not GitHub effects.",
}

// viewConfig selects the help of the config screen (c). It is not a view
// that can be switched to; views are 1-6.
const viewConfig = 0

// viewJobPage selects the help of the job detail page. Like viewConfig it
// is not a switchable view.
const viewJobPage = -1

// viewDetail selects the help of the issue detail page. Not a switchable view.
const viewDetail = -2

// configHelp lists exactly the keys the config screen handles. There are no
// keys here that change an issue, filter or run anything, so those groups
// are left out.
var configHelp = []helpSection{
	{Rows: []string{
		"Config (c): how this serve is set up. Read-only except U, which asks first.",
		"",
	}},
	{Title: "Move", Rows: []string{
		"  {move_down}/{move_up}  down/up   scroll the rows",
	}},
	{Title: "Starter", Rows: []string{
		"  {starter_update:15}apply a starter update (opens the ard-init PR; needs drift)",
	}},
	{Title: "Other", Rows: []string{
		"  ?              this help (esc or ? comes back to config)",
		"  esc  {config}         close the config screen",
		"  {redraw+:15}redraw the screen",
		"  ctrl+c         stop now",
		"",
		"Every other key does nothing here, including q (it does not quit on this page).",
	}},
}

// helpFor returns the help sections of a view. Views 1 (Dashboard), 2
// (Agents), 3 (Master-detail), 4 (Timeline), 5 (Calm) and 6 (Issue list) list only their own
// keys.
func helpFor(view int) []helpSection { return Model{}.helpFor(view) }

// helpFor returns the help sections of a view with the keys of m's key map.
func (m Model) helpFor(view int) []helpSection {
	return m.withOperatorHelp(m.helpForBase(view), helpScope(view))
}

// helpScope is the keymap screen of a help page.
func helpScope(view int) keymap.Screen {
	switch view {
	case viewConfig:
		return keymap.ScreenConfig
	case viewJobPage:
		return keymap.ScreenJob
	case viewDetail:
		return keymap.ScreenIssueDetail
	}
	return Model{view: view}.viewScreen()
}

// operatorHelp is the Operator section every help page shows when the pane is on.
var operatorHelp = helpSection{Title: "Operator", Rows: []string{
	"  {operator_focus:15}type to the operator (every key is text; ctrl+c still stops)",
	"  {operator_zoom:15}zoom the operator pane / restore it",
	"  esc            leave the input; restore a zoomed pane",
}}

// withOperatorHelp inserts the Operator section directly under the page's intro.
func (m Model) withOperatorHelp(secs []helpSection, s keymap.Screen) []helpSection {
	if !m.op.on || len(secs) == 0 {
		return secs
	}
	sec := m.expandHelp(s, []helpSection{operatorHelp})[0]
	out := append([]helpSection{}, secs[:1]...)
	out = append(out, sec)
	return append(out, secs[1:]...)
}

func (m Model) helpForBase(view int) []helpSection {
	switch view {
	case viewConfig:
		return m.expandHelp(keymap.ScreenConfig, configHelp)
	case viewJobPage:
		return m.expandHelp(keymap.ScreenJob, jobPageHelp())
	case viewDetail:
		return m.expandHelp(keymap.ScreenIssueDetail, detailHelp())
	case 1:
		return m.expandHelp(keymap.ScreenDashboard, dashHelp())
	case 2:
		return m.expandHelp(keymap.ScreenAgents, stagesHelp())
	case 3:
		return m.expandHelp(keymap.ScreenMasterDetail, masterDetailHelp())
	case 4:
		return m.expandHelp(keymap.ScreenTimeline, timelineHelp())
	case 5:
		return m.expandHelp(keymap.ScreenCalm, calmHelp())
	case 6:
		return m.expandHelp(keymap.ScreenIssueList, issueListHelp())
	}
	return []helpSection{{Rows: helpText}}
}

var helpTokenRe = regexp.MustCompile(`\{([a-z_]+)(\+?)(?::(\d+))?\}`)

// helpKey is a key as help shows it.
func helpKey(k string) string {
	switch k {
	case "pgdown":
		return "pgdn"
	case "space":
		return "space"
	}
	return k
}

// expandHelp replaces the {action}, {action+} (all keys, two spaces apart)
// and {action:N} (padded to N columns) tokens of the help templates with the
// effective keys of the screen. {paging} is the page up/down pair.
func (m Model) expandHelp(s keymap.Screen, secs []helpSection) []helpSection {
	out := make([]helpSection, len(secs))
	for i, sec := range secs {
		out[i].Title = sec.Title
		for _, row := range sec.Rows {
			out[i].Rows = append(out[i].Rows, m.expandRow(s, row))
		}
	}
	return out
}

func (m Model) expandRow(s keymap.Screen, row string) string {
	if strings.Contains(row, "{paging}") {
		up, dn := m.km().Keys(s, "page_up"), m.km().Keys(s, "page_down")
		var parts []string
		for j := 0; j < len(up) && j < len(dn); j++ {
			parts = append(parts, helpKey(up[j])+"/"+helpKey(dn[j]))
		}
		row = strings.ReplaceAll(row, "{paging}", strings.Join(parts, "  "))
	}
	return helpTokenRe.ReplaceAllStringFunc(row, func(tok string) string {
		g := helpTokenRe.FindStringSubmatch(tok)
		ks := m.km().Keys(s, g[1])
		if len(ks) == 0 { // the log scroll keys live in their own scope
			ks = m.km().Keys(keymap.ScreenLog, g[1])
		}
		if len(ks) == 0 {
			return tok
		}
		lab := helpKey(ks[0])
		if g[2] == "+" {
			hs := make([]string, len(ks))
			for j, k := range ks {
				hs[j] = helpKey(k)
			}
			lab = strings.Join(hs, "  ")
		}
		if g[3] != "" {
			w, _ := strconv.Atoi(g[3])
			if n := w - len([]rune(lab)); n > 0 {
				lab += strings.Repeat(" ", n)
			}
		}
		return lab
	})
}

// dashHelp is the help of view 1 (Dashboard): exactly the keys that work there.
func dashHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Dashboard (view 1). Keys act on the selected issue; changes ask y/N.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_left}/{move_right}     previous / next box (not a stage column as in view 2)",
			"  {move_down}/{move_up}  down/up   move inside the focused box (Budget, Jobs: no rows)",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}open the box's pick (issue, job, event; scanner row: page)",
			"  esc            back to where you were",
			"  {open_browser:15}open the issue in the browser (needs an issue)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:15}needs a person: toggle ard:needs-human (needs an issue)",
			"  {hold:15}hold: toggle ard:hold (needs an issue)",
			"  {retry:15}retry a failed issue (needs a failed issue)",
			"  {approve:15}approve the plan (needs an issue waiting for approval)",
		}},
		// #744 and #780 add the Filter group here; no filter key works on view 1 yet.
		{Title: "Run", Rows: []string{
			"  {run_now:15}Next tick box only: wake the loop; scanner row: run it",
			"  {full_log:15}Recent events: open the full controller log (esc returns)",
			"  {starter_update:15}apply an update of the starter .ard/ files (asks first; needs drift)",
			"  {starter_toggle:15}in the starter update dialog: mark an edited file to replace with the starter",
			"  {budget_down}/{budget_up}  Budget & limits box only: lower / raise today's spend cap by $10",
		}},
		{Title: "Other", Rows: []string{
			"  1-6 {next_view}/{prev_view}   switch view     {config}  config     {pause}  pause / unpause",
			"  {slot_up}/{slot_down}  job slots     r  redraw     {quit}  quit     ctrl+c  stop now     ?  close",
			"  (w and R work in view 2 only)",
		}},
	}
}

// stagesHelp is the help of view 2 (Agents).
func stagesHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Agents (view 2): what each agent does, by stage. Keys act on the selected card.",
			"Anything that changes GitHub asks first.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_left}/{move_right}     previous / next stage column",
			"  {move_down}/{move_up}  down/up   next / previous card",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}open the issue page (esc comes back here)",
			"  {why:15}show why this card is waiting, and how to clear it",
			"  {open_browser:15}open the issue (or PR) in the browser",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:15}needs a person: add or remove ard:needs-human",
			"  {hold:15}hold: add or remove ard:hold (ard stops starting work on it)",
			"  {approve:15}approve the plan (cards waiting for approval only)",
			"  {retry:15}retry a failed issue: clear ard:executor:failed",
		}},
		{Title: "Choose what you see", Rows: []string{
			"  {search:15}search and filter issues: jumps to the Issue list (view 6)",
			"  {wake:15}wake this column's loop (Scanners: run the scanner, y/N)",
			"  {reload:15}reload the issues from GitHub now",
		}},
		{Title: "Everywhere", Rows: []string{
			"  1-6 {next_view:11}switch view     {config}  config     {pause}  pause / unpause",
			"  {slot_up} / {slot_down}          more / fewer job slots       r  redraw     {quit}  quit",
		}},
	}
}

// issueListHelp is the help of view 6 (Issue list): exactly the keys that work there.
func issueListHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Issue list (view 6): open and recently closed issues in a table.",
			"Closed issues older than 7 days are not shown. Anything that changes GitHub asks first.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_down}/{move_up}  down/up   next / previous row     {paging}  ten rows",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}open the issue page (esc comes back to this row)",
			"  {open_browser:15}open the issue in the browser",
		}},
		{Title: "Search and filter", Rows: []string{
			"  {search:15}search the title and description as you type (plain text, any case)",
			"                 enter keeps the search, esc clears it",
			"  {state_next} / {state_prev}          show open, closed or all issues (next / previous; starts at open)",
			"  {filter_bar:15}filter bar: pick statuses and one label (space toggles, c clears, esc closes)",
		}},
		{Title: "Sort", Rows: []string{
			"  {sort:15}next sort column: #, Title, Status, Cost, Updated (arrow in the header)",
			"  {sort_reverse:15}reverse the order (the default is number, newest first)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:15}needs a person: toggle ard:needs-human",
			"  {hold:15}hold: toggle ard:hold",
			"  {retry:15}retry a failed issue",
			"  {approve:15}approve the plan (issues waiting for approval only)",
		}},
		{Title: "Everywhere", Rows: []string{
			"  {reload:15}reload the issues from GitHub now",
			"  1-6 {next_view:11}switch view     {config}  config     {pause}  pause / unpause",
			"  {slot_up} / {slot_down}          more / fewer job slots       r  redraw     {quit}  quit",
		}},
	}
}

// masterDetailHelp is the help of view 3 (Master-detail): exactly the keys
// that work there.
func masterDetailHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Master-detail (view 3): the issue list and the selected issue's detail.",
			"Keys act on the selected issue. Anything that changes GitHub asks first.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_down}/{move_up}  down/up   next / previous issue (on the Log tab only j/k move)",
			"  1-6  {next_view}/{prev_view}   switch view / next or previous view",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}open the issue page; esc comes back (needs an issue)",
			"  {prev_tab} / {next_tab}          previous / next detail tab (Why, Plan, Jobs, Log, Labels)",
			"  {open_browser:15}open the issue in the browser (needs an issue)",
			"  Log tab:  {raw_log}  view           up/down  {paging}  scroll",
			"            {autoscroll} autoscroll on/off (scrolling up turns it off)   {follow+}  bottom, autoscroll on   {scroll_top+}  top",
			"            {wrap}  line wrap on/off      {full_screen}  full screen (esc leaves it)   left/right  scroll sideways (wrap off)",
			"            {filter} filter by regex (tab: search)   {search} search (highlight only)   {match_next}/{match_prev}  next / previous match   {mark}  mark the end of a live log",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:15}needs a person: toggle ard:needs-human (needs an issue)",
			"  {hold:15}hold: toggle ard:hold (needs an issue)",
			"  {retry:15}retry a failed issue (needs a failed issue)",
			"  {approve:15}approve the plan (needs an issue waiting for approval)",
		}},
		// #780 adds f/F and / (Filter) here; no filter key works on view 3 yet.
		{Title: "Other", Rows: []string{
			"  {config:3}config      {pause}  pause / unpause      {slot_up} / {slot_down}  job slots",
			"  {redraw+:11}redraw     {quit}  quit (asks)     ctrl+c  stop now     ?  close",
			"  Unlike view 2: esc does nothing here, and left/right only scroll the Log tab sideways (tabs are [ and ]);",
			"  n, R and w work in other views only.",
		}},
	}
}

// timelineHelp is the help of view 4 (Timeline): exactly the keys that work
// there.
func timelineHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Timeline (view 4): what is running, what is due, and what cannot start.",
			"Anything that changes GitHub asks first.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_down}/{move_up}  down/up   previous / next item in the Not workable list",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}show or hide why the highlighted item cannot start (needs an item)",
			"  esc            hide that explanation",
			"  {open_browser:15}open the issue in the browser (needs a selection)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:15}needs a person: toggle ard:needs-human (needs a selection)",
			"  {hold:15}hold: toggle ard:hold (needs a selection)",
			"  {retry:15}retry a failed issue (needs a failed issue selected)",
			"  {approve:15}approve the plan (needs an issue waiting for approval)",
			"  These four act on the issue selected in views 2 and 3, not the highlighted row here.",
		}},
		// #744/#780 add Filter here; no filter or run key works on view 4.
		{Title: "Other", Rows: []string{
			"  1-6  {next_view}/{prev_view}   switch view     {config}  config     {pause}  pause / unpause",
			"  {slot_up} / {slot_down}  job slots     {redraw+:11}redraw     {quit}  quit (asks)     ctrl+c  stop now",
			"  ?  close help",
			"  Unlike view 2: enter explains instead of opening the issue; n, R, w, left/right do nothing.",
		}},
	}
}

// calmHelp is the help of view 5 (Calm): exactly the keys that work there.
func calmHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Calm (view 5): what needs you, then what is running.",
			"Keys act on the selected Do next item. Anything that changes GitHub asks first.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_down}/{move_up}  down/up   select the next / previous Do next item",
			"  1-6  {next_view}/{prev_view}   switch view / next or previous view",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}open or close the card details (not the issue page, as in view 2)",
			"  esc            close the card details",
			"  {open_browser:15}open the issue in the browser (needs a selection)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:15}needs a person: toggle ard:needs-human (needs a selection)",
			"  {hold:15}hold: toggle ard:hold (needs a selection)",
			"  {retry:15}retry a failed issue (needs a failed issue selected)",
			"  {approve:15}approve the plan (needs an issue waiting for approval)",
		}},
		// #744/#780 add Filter here; no filter key works on view 5.
		{Title: "Run", Rows: []string{
			"  {pause:15}pause / unpause",
			"  {slot_up} / {slot_down}          more / fewer job slots",
		}},
		{Title: "Other", Rows: []string{
			"  {config:15}config",
			"  {redraw+:15}redraw the screen",
			"  {quit:15}quit (asks)",
			"  ctrl+c         stop now",
			"  ?              close help",
			"  Here: n, R, w, [ ] and left/right do nothing.",
		}},
	}
}

// scannerHelp is the help of the scanner page: exactly the keys that work
// there. No key changes an issue or filters on this page, so those groups
// are left out. n runs the scanner (Run).
func scannerHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Scanner page: one scanner's runs and issues. Runs and issues of one scanner.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_down}/{move_up}  down/up   previous / next run (run list only)",
			"  up/down  {paging}   scroll the log (log only);  {scroll_top+}  top,  {scroll_bottom+}  bottom",
			"  {autoscroll}   toggle autoscroll (log only); scrolling up turns it off",
			"  {full_screen}   toggle full screen (log only; esc leaves it);  {wrap}   toggle line wrap (log only);  left/right  scroll sideways (wrap off)",
			"  {filter}   filter the log by regex (tab: search);  {search}   search (highlight only);  {match_next}/{match_prev}   next / previous match;  {mark}   mark the end of a live log",
		}},
		{Title: "Look", Rows: []string{
			"  {open:15}read the selected run's log, read-only (needs a run)",
			"                 running: live tail; finished: redacted copy only",
			"  esc            close the log, or leave the page (back to Next tick)",
			"  full / cap     in the Next tick box a scanner held at max_open or the global cap shows",
			"                 full or cap instead of its last-run age, until a run is recorded",
		}},
		{Title: "Run", Rows: []string{
			"  {run_now:15}run this scanner on the next scanners tick (asks first)",
			"                 while it runs, queues another run after it ends",
			"                 built-in scanners can be forced too; not in the log",
			"                 gates still apply: max_open and the global cap record",
			"                 a dropped run; no free slot, the usage limit and skipped",
			"                 do not, and the forced mark is used up",
			"                 while paused, it runs on unpause",
		}},
		{Title: "Other", Rows: []string{
			"  {redraw+:15}redraw the screen",
			"  {quit:15}quit (asks)     ctrl+c  stop now",
			"  ?  esc         close help",
			"",
			"1-6, tab, c, p, +/-, o, a, h, H and t do nothing here.",
		}},
	}
}

// flattenHelp flattens sections into display lines.
func flattenHelp(secs []helpSection) []string {
	var out []string
	for _, s := range secs {
		if s.Title != "" {
			out = append(out, s.Title)
		}
		out = append(out, s.Rows...)
	}
	return out
}

// jobPageHelp is the help of the job detail page: exactly the keys jobKey
// handles. No key here changes an issue, filters or runs anything, so those
// groups are left out.
func jobPageHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Job page: a job's facts and files. Read-only; nothing here changes GitHub.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {move_down}/{move_up}  up/down       select a file (here j/k pick a file, not a card)",
			"  up/down  {paging}   scroll the file you are viewing;  {scroll_top+}  top",
		}},
		{Title: "Look", Rows: []string{
			"  {open:19}view the selected file, read-only (needs a file)",
			"                     unlike view 2, it does not open the issue",
			"  {follow:19}bottom of the file; resume autoscroll on a running job's live log",
			"  {autoscroll:19}toggle autoscroll (a running job's live log)",
			"  {wrap:19}toggle line wrap;  left/right  scroll sideways (wrap off)",
			"  {mark:19}mark the end of a running job's live log",
			"  {raw_log:19}cycle transcript / parsed / raw (live log)",
			"  {toggle_prompt:19}collapse or expand the prompt at the top of the log",
			"  esc                back: file to list, list to the issue detail",
		}},
		{Title: "Other", Rows: []string{
			"  {redraw+:19}redraw the screen",
			"  {quit:19}quit (asks y/N)",
			"  ctrl+c             stop now",
			"  ?  esc             close help",
			"",
			"Every other key does nothing on this page.",
		}},
	}
}

// detailHelp is the help of the issue detail page: exactly the keys the
// detail handler works. No key here filters or runs anything, so those
// groups are left out.
func detailHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Issue page: one issue's facts, jobs and text. Keys act on this issue; changes ask y/N.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  {panel_left}/{panel_right}            previous / next panel: Jobs, Related, Description",
			"  {move_up}/{move_down}            select a row; on Description, scroll a line",
			"  {paging}   scroll the Description (a page when it is focused)",
			"  {scroll_top}/{scroll_bottom}             Description focused: top / bottom",
			"  {next_blocked}/{prev_blocked}                next / previous blocked issue: replaces the page, no back entry",
			"                     does nothing when no issue is blocked",
		}},
		{Title: "Look", Rows: []string{
			"  {open:19}open the selected job's page, or the selected related issue (a PR or other repo opens the browser)",
			"  {open} / {full_screen}          Description focused: read it full page",
			"                     there: scroll keys and {open_browser} work; esc or {full_screen} returns",
			"  {open_browser:19}open the issue in the browser",
			"  {open_pr:19}open the pull request in the browser (needs a PR)",
			"  esc                back one page: full page, the issue you came from, then the list",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  {needs_human:19}needs a person: toggle ard:needs-human",
			"  {hold:19}hold: toggle ard:hold",
			"  {retry:19}retry a failed issue (needs a failed issue)",
			"  {approve:19}approve a plan that waits for approval",
			"                     on a closed issue every change refuses: #N is closed",
		}},
		{Title: "Other", Rows: []string{
			"  {config:19}config",
			"  {quit:19}quit (asks y/N)",
			"  {redraw+:19}redraw the screen",
			"  ctrl+c             stop now",
			"  ?  esc             close help",
			"",
			"Every other key does nothing here, including 1-6, tab, n, p, +/-, R, w.",
		}},
	}
}

// helpLines flattens helpFor(view) into display lines.
func helpLines(view int) []string { return flattenHelp(helpFor(view)) }

func (m Model) helpLines(view int) []string { return flattenHelp(m.helpFor(view)) }

// helpLinesFor returns the help lines of what the model shows now.
func helpLinesFor(m Model) []string {
	if m.scPage {
		return flattenHelp(m.withOperatorHelp(m.expandHelp(keymap.ScreenScanner, scannerHelp()), keymap.ScreenScanner))
	}
	if m.detail && !m.jobPage && !m.cfgScreen {
		return m.helpLines(viewDetail)
	}
	return m.helpLines(m.view)
}
