package ui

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
	"  Log tab           view 3: v raw/parsed, up/down/pgup/pgdn scroll (pause), G/end follow",
	"  esc               close help; back to the list; collapse the card (detail: up/down job, enter job page, pgup/pgdn text)",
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
	"  R / r  ctrl+l     R (views 2 and 6): reload issues from GitHub (wakes the issues loop); r, ctrl+l: wipe and redraw only",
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
		"Config (c): how this serve is set up. Read-only: nothing here changes GitHub or settings.",
		"",
	}},
	{Title: "Move", Rows: []string{
		"  j/k  down/up   scroll the rows",
	}},
	{Title: "Other", Rows: []string{
		"  ?              this help (esc or ? comes back to config)",
		"  esc  c         close the config screen",
		"  r  ctrl+l      redraw the screen",
		"  ctrl+c         stop now",
		"",
		"Every other key does nothing here, including q (it does not quit on this page).",
	}},
}

// helpFor returns the help sections of a view. Views 1 (Dashboard), 2
// (Agents), 3 (Master-detail), 4 (Timeline), 5 (Calm) and 6 (Issue list) list only their own
// keys.
func helpFor(view int) []helpSection {
	switch view {
	case viewConfig:
		return configHelp
	case viewJobPage:
		return jobPageHelp()
	case viewDetail:
		return detailHelp()
	case 1:
		return dashHelp()
	case 2:
		return stagesHelp()
	case 3:
		return masterDetailHelp()
	case 4:
		return timelineHelp()
	case 5:
		return calmHelp()
	case 6:
		return issueListHelp()
	}
	return []helpSection{{Rows: helpText}}
}

// dashHelp is the help of view 1 (Dashboard): exactly the keys that work there.
func dashHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Dashboard (view 1). Keys act on the selected issue; changes ask y/N.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  left/right     previous / next box (not a stage column as in view 2)",
			"  j/k  down/up   move inside the focused box (Budget, Jobs: no rows)",
		}},
		{Title: "Look", Rows: []string{
			"  enter          open the box's pick (issue, job, event; scanner row: page)",
			"  esc            back to where you were",
			"  o              open the issue in the browser (needs an issue)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h              needs a person: toggle ard:needs-human (needs an issue)",
			"  H              hold: toggle ard:hold (needs an issue)",
			"  t              retry a failed issue (needs a failed issue)",
			"  a              approve the plan (needs an issue waiting for approval)",
		}},
		// #744 and #780 add the Filter group here; no filter key works on view 1 yet.
		{Title: "Run", Rows: []string{
			"  n              Next tick box only: wake the loop; scanner row: run it",
		}},
		{Title: "Other", Rows: []string{
			"  1-6 tab/shift+tab   switch view     c  config     p  pause / unpause",
			"  +/-  job slots     r  redraw     q  quit     ctrl+c  stop now     ?  close",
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
			"  left/right     previous / next stage column",
			"  j/k  down/up   next / previous card",
		}},
		{Title: "Look", Rows: []string{
			"  enter          open the issue page (esc comes back here)",
			"  w              show why this card is waiting, and how to clear it",
			"  o              open the issue (or PR) in the browser",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h              needs a person: add or remove ard:needs-human",
			"  H              hold: add or remove ard:hold (ard stops starting work on it)",
			"  a              approve the plan (cards waiting for approval only)",
			"  t              retry a failed issue: clear ard:executor:failed",
		}},
		{Title: "Choose what you see", Rows: []string{
			"  /              search and filter issues: jumps to the Issue list (view 6)",
			"  n              wake this column's loop (Scanners: run the scanner, y/N)",
			"  R              reload the issues from GitHub now",
		}},
		{Title: "Everywhere", Rows: []string{
			"  1-6 tab        switch view     c  config     p  pause / unpause",
			"  + / -          more / fewer job slots       r  redraw     q  quit",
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
			"  j/k  down/up   next / previous row     pgup/pgdn  ctrl+u/ctrl+d  ten rows",
		}},
		{Title: "Look", Rows: []string{
			"  enter          open the issue page (esc comes back to this row)",
			"  o              open the issue in the browser",
		}},
		{Title: "Search and filter", Rows: []string{
			"  /              search the title and description as you type (plain text, any case)",
			"                 enter keeps the search, esc clears it",
			"  f / F          show open, closed or all issues (next / previous; starts at open)",
			"  l              filter bar: pick statuses and one label (space toggles, c clears, esc closes)",
		}},
		{Title: "Sort", Rows: []string{
			"  s              next sort column: #, Title, Status, Cost, Updated (arrow in the header)",
			"  S              reverse the order (the default is number, newest first)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h              needs a person: toggle ard:needs-human",
			"  H              hold: toggle ard:hold",
			"  t              retry a failed issue",
			"  a              approve the plan (issues waiting for approval only)",
		}},
		{Title: "Everywhere", Rows: []string{
			"  R              reload the issues from GitHub now",
			"  1-6 tab        switch view     c  config     p  pause / unpause",
			"  + / -          more / fewer job slots       r  redraw     q  quit",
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
			"  j/k  down/up   next / previous issue (on the Log tab only j/k move)",
			"  1-6  tab/shift+tab   switch view / next or previous view",
		}},
		{Title: "Look", Rows: []string{
			"  enter          open the issue page; esc comes back (needs an issue)",
			"  [ / ]          previous / next detail tab (Why, Plan, Jobs, Log, Labels)",
			"  o              open the issue in the browser (needs an issue)",
			"  Log tab:  v  raw / parsed     up/down  pgup/pgdn  ctrl+u/ctrl+d  scroll",
			"            (scrolling stops following)     G  end  follow the log again",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h              needs a person: toggle ard:needs-human (needs an issue)",
			"  H              hold: toggle ard:hold (needs an issue)",
			"  t              retry a failed issue (needs a failed issue)",
			"  a              approve the plan (needs an issue waiting for approval)",
		}},
		// #780 adds f/F and / (Filter) here; no filter key works on view 3 yet.
		{Title: "Other", Rows: []string{
			"  c  config      p  pause / unpause      + / -  job slots",
			"  r  ctrl+l  redraw     q  quit (asks)     ctrl+c  stop now     ?  close",
			"  Unlike view 2: left/right and esc do nothing here (tabs are [ and ]);",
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
			"  j/k  down/up   previous / next item in the Not workable list",
		}},
		{Title: "Look", Rows: []string{
			"  enter          show or hide why the highlighted item cannot start (needs an item)",
			"  esc            hide that explanation",
			"  o              open the issue in the browser (needs a selection)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h              needs a person: toggle ard:needs-human (needs a selection)",
			"  H              hold: toggle ard:hold (needs a selection)",
			"  t              retry a failed issue (needs a failed issue selected)",
			"  a              approve the plan (needs an issue waiting for approval)",
			"  These four act on the issue selected in views 2 and 3, not the highlighted row here.",
		}},
		// #744/#780 add Filter here; no filter or run key works on view 4.
		{Title: "Other", Rows: []string{
			"  1-6  tab/shift+tab   switch view     c  config     p  pause / unpause",
			"  + / -  job slots     r  ctrl+l  redraw     q  quit (asks)     ctrl+c  stop now",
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
			"  j/k  down/up   select the next / previous Do next item",
			"  1-6  tab/shift+tab   switch view / next or previous view",
		}},
		{Title: "Look", Rows: []string{
			"  enter          open or close the card details (not the issue page, as in view 2)",
			"  esc            close the card details",
			"  o              open the issue in the browser (needs a selection)",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h              needs a person: toggle ard:needs-human (needs a selection)",
			"  H              hold: toggle ard:hold (needs a selection)",
			"  t              retry a failed issue (needs a failed issue selected)",
			"  a              approve the plan (needs an issue waiting for approval)",
		}},
		// #744/#780 add Filter here; no filter key works on view 5.
		{Title: "Run", Rows: []string{
			"  p              pause / unpause",
			"  + / -          more / fewer job slots",
		}},
		{Title: "Other", Rows: []string{
			"  c              config",
			"  r  ctrl+l      redraw the screen",
			"  q              quit (asks)",
			"  ctrl+c         stop now",
			"  ?              close help",
			"  Here: n, R, w, [ ] and left/right do nothing.",
		}},
	}
}

// scannerHelp is the help of the scanner page: exactly the keys that work
// there. No key changes an issue, filters or runs anything on this page, so
// those groups are left out. n does nothing here.
func scannerHelp() []helpSection {
	return []helpSection{
		{Rows: []string{
			"Scanner page: one scanner's runs and issues. Nothing here changes GitHub.",
			"",
		}},
		{Title: "Move", Rows: []string{
			"  j/k  down/up   previous / next run (run list only)",
			"  pgup/pgdn  ctrl+u/ctrl+d   scroll the log (log only)",
		}},
		{Title: "Look", Rows: []string{
			"  enter          read the selected run's log, read-only (needs a run)",
			"                 running: live tail; finished: redacted copy only",
			"  esc            close the log, or leave the page (back to Next tick)",
		}},
		{Title: "Other", Rows: []string{
			"  r  ctrl+l      redraw the screen",
			"  q              quit (asks)     ctrl+c  stop now",
			"  ?  esc         close help",
			"",
			"Unlike the dashboard: n does not run the scanner here.",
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
			"  up/down  j/k       select a file (here j/k pick a file, not a card)",
			"  pgup/pgdn  ctrl+u/ctrl+d   scroll the file you are viewing",
		}},
		{Title: "Look", Rows: []string{
			"  enter              view the selected file, read-only (needs a file)",
			"                     unlike view 2, it does not open the issue",
			"  esc                back: file to list, list to the issue detail",
		}},
		{Title: "Other", Rows: []string{
			"  r  ctrl+l          redraw the screen",
			"  q                  quit (asks y/N)",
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
			"  up/down            select a job",
			"  pgup/pgdn  ctrl+u/ctrl+d   scroll the text",
			"  j/k                next / previous blocked issue (not the next card, as in view 2)",
			"                     does nothing when no issue is blocked",
		}},
		{Title: "Look", Rows: []string{
			"  enter              open the selected job's page (needs a job)",
			"  o                  open the issue in the browser",
			"  esc                back to the list",
		}},
		{Title: "Change the issue (asks y/N)", Rows: []string{
			"  h                  needs a person: toggle ard:needs-human",
			"  H                  hold: toggle ard:hold",
			"  t                  retry a failed issue (needs a failed issue)",
			"                     there is no a (approve) here, unlike view 2",
		}},
		{Title: "Other", Rows: []string{
			"  c                  config",
			"  q                  quit (asks y/N)",
			"  r  ctrl+l          redraw the screen",
			"  ctrl+c             stop now",
			"  ?  esc             close help",
			"",
			"Every other key does nothing here, including 1-6, tab, a, n, p, +/-, R, w.",
		}},
	}
}

// helpLines flattens helpFor(view) into display lines.
func helpLines(view int) []string { return flattenHelp(helpFor(view)) }

// helpLinesFor returns the help lines of what the model shows now.
func helpLinesFor(m Model) []string {
	if m.scPage {
		return flattenHelp(scannerHelp())
	}
	if m.detail && !m.jobPage && !m.cfgScreen {
		return helpLines(viewDetail)
	}
	return helpLines(m.view)
}
