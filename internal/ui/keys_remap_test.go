package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func remapped(t *testing.T, m Model, o map[keymap.Screen]map[string][]string) Model {
	t.Helper()
	k, err := keymap.NewKeyMap(o)
	if err != nil {
		t.Fatal(err)
	}
	return m.WithKeyMap(k)
}

func TestRemapGlobalQuit(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"quit": {"x"}}})
	if m = pressKey(m, "q"); m.confirmQuit {
		t.Fatal("old key q still asks to quit")
	}
	if m = pressKey(m, "x"); !m.confirmQuit {
		t.Fatal("remapped key x does not ask to quit")
	}
}

func TestRemapViewsAndNextView(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{
		keymap.ScreenGlobal: {"view_calm": {"9"}, "next_view": {"M"}},
	})
	if m = pressKey(m, "5"); m.view == 5 {
		t.Fatal("old key 5 still opens calm")
	}
	if m = pressKey(m, "9"); m.view != 5 {
		t.Fatalf("view %d after 9", m.view)
	}
	m.view = 1
	if m = pressKey(m, "M"); m.view != 2 {
		t.Fatalf("view %d after N", m.view)
	}
	tab, _ := m.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	if tab.view != 2 {
		t.Fatalf("old key tab still changes the view: %d", tab.view)
	}
}

func TestRemapPause(t *testing.T) {
	f := &fakeCtl{}
	m, _ := ctlModel(f)
	m = remapped(t, m, map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"pause": {"P"}}})
	m = pressKey(m, "p")
	if f.pause != 0 {
		t.Fatal("old key p still pauses")
	}
	pressKey(m, "P")
	if f.pause != 1 {
		t.Fatalf("pause calls %d after P", f.pause)
	}
}

func TestRemapDashboardMove(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenDashboard: {"move_right": {"x"}}})
	m.view = 1
	before := m.focus
	if m = pressKey(m, "x"); m.focus == before {
		t.Fatal("remapped key does not move focus")
	}
	f := m.focus
	if m = arrow(m, tea.KeyRight); m.focus != f {
		t.Fatal("old key right still moves focus")
	}
}

func TestRemapOpenCalm(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"open": {"z"}}})
	m.view = 5
	if m = pressKey(m, "enter"); m.calmOpen {
		t.Fatal("old key enter still opens")
	}
	if m = pressKey(m, "z"); !m.calmOpen {
		t.Fatal("remapped key z does not open")
	}
}

func TestConfirmRemapAndEnterCancels(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"confirm": {"Y"}}})
	m.confirmQuit = true
	if m = pressKey(m, "enter"); m.confirmQuit {
		t.Fatal("enter did not cancel the quit prompt")
	}
	m.confirmQuit = true
	if m = pressKey(m, "y"); m.confirmQuit {
		t.Fatal("old key y did not cancel")
	}
	m.confirmQuit = true
	if _, cmd := m.handleKey(keyMsg("Y")); cmd == nil {
		t.Fatal("remapped Y did not confirm quit")
	}
}

func TestSearchSuspendsMap(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"quit": {"x"}}})
	m.view = 6
	m.il.searching = true
	m = pressKey(m, "x")
	if m.confirmQuit || m.il.search != "x" {
		t.Fatalf("quit=%v query=%q", m.confirmQuit, m.il.search)
	}
}

func TestDefaultsNoKeyboard(t *testing.T) {
	m := model(100, 30, snapshot.Snapshot{})
	if m.keys != nil {
		t.Fatal("keys set by default")
	}
	if m = pressKey(m, "q"); !m.confirmQuit {
		t.Fatal("default q does not ask to quit")
	}
}

func TestFootersShowRemappedKeys(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), map[keymap.Screen]map[string][]string{keymap.ScreenDashboard: {"move_right": {"x"}}, keymap.ScreenCalm: {"open": {"m"}}})
	if f := m.dashFooter(); !strings.Contains(f, "left/x box") {
		t.Errorf("dash footer %q", f)
	}
	if f := m.calmFooter(); !strings.Contains(f, "m details") {
		t.Errorf("calm footer %q", f)
	}
}

type kmo = map[keymap.Screen]map[string][]string

// agentsHoldModel is view 2 with a card selected and holding enabled.
func agentsHoldModel(t *testing.T, o kmo) Model {
	t.Helper()
	m := stagesModel(160, 45, busyStages())
	m = m.WithHold(func(int, string, bool) (string, error) { return "ok", nil })
	m = m.WithApprove(func(int) (string, error) { return "ok", nil })
	m = remapped(t, m, o)
	for st := 0; st < stageCount; st++ {
		m.stage, m.card = st, 0
		if m.cardIssue() > 0 {
			return m
		}
	}
	t.Fatal("no card with an issue")
	return m
}

func TestRemapAgentsHold(t *testing.T) {
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"hold": {"x"}}})
	if pressKey(m, "H").confirmHold != nil {
		t.Fatal("old key H still holds")
	}
	if pressKey(m, "x").confirmHold == nil {
		t.Fatal("remapped key x does not hold")
	}
}

func TestRemapAgentsOpenAndMove(t *testing.T) {
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"open": {"l"}, "move_right": {"d"}}})
	if pressKey(m, "enter").detail {
		t.Fatal("old key enter still opens")
	}
	if !pressKey(m, "l").detail {
		t.Fatal("remapped key l does not open")
	}
	m.stage = 0
	if pressKey(m, "d").stage != 1 {
		t.Fatal("remapped key d does not move right")
	}
	if got := arrow(m, tea.KeyRight).stage; got != 0 {
		t.Fatalf("old key right moved to %d", got)
	}
}

func TestRemapAgentsWhySearch(t *testing.T) {
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"why": {"W"}, "search": {"S"}}})
	if pressKey(m, "w").cardWhy || !pressKey(m, "W").cardWhy {
		t.Fatal("why remap wrong")
	}
	if pressKey(m, "/").view == 6 || pressKey(m, "S").view != 6 {
		t.Fatal("search remap wrong")
	}
}

func TestRemapAgentsWakeReload(t *testing.T) {
	var calls []string
	run := func(k, n string) (string, error) { calls = append(calls, k+":"+n); return "ok", nil }
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"wake": {"W"}, "reload": {"L"}}}).WithRunNow(run)
	m.stage = stWork
	if _, cmd := m.handleKey(keyMsg("n")); cmd != nil {
		t.Fatal("old key n still wakes")
	}
	if _, cmd := m.handleKey(keyMsg("W")); cmd == nil {
		t.Fatal("remapped key W does not wake")
	}
	if _, cmd := m.handleKey(keyMsg("R")); cmd != nil {
		t.Fatal("old key R still reloads")
	}
	if _, cmd := m.handleKey(keyMsg("L")); cmd == nil {
		t.Fatal("remapped key L does not reload")
	}
}

func TestRemapAgentsMoveStageApproveRetryBrowser(t *testing.T) {
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"approve": {"A"}, "retry": {"T"}, "open_browser": {"B"}}})
	var opened []string
	m.open = func(u string) error { opened = append(opened, u); return nil }
	if pressKey(m, "a").confirmApprove != nil {
		t.Fatal("old key a still approves")
	}
	if got := pressKey(m, "A"); got.confirmApprove == nil && !strings.Contains(got.toast, "no plan waiting") {
		t.Fatalf("remapped key A did nothing: %q", got.toast)
	}
	if got := pressKey(m, "t"); got.toast != "" {
		t.Fatalf("old key t still retries: %q", got.toast)
	}
	if got := pressKey(m, "T"); !strings.Contains(got.toast, "nothing to retry") {
		t.Fatalf("remapped key T: %q", got.toast)
	}
	if pressKey(m, "o"); len(opened) != 0 {
		t.Fatal("old key o still opens the browser")
	}
	if got := pressKey(m, "B"); len(opened) != 1 || !strings.Contains(got.toast, "opened") {
		t.Fatalf("remapped key B: %v", opened)
	}
}

func TestRemapAgentsOpenList(t *testing.T) {
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"open": {"enter", "l"}}})
	if !pressKey(m, "enter").detail || !pressKey(m, "l").detail {
		t.Fatal("enter and l should both open")
	}
}

func TestRemapUnboundKeyIsNoop(t *testing.T) {
	m := agentsHoldModel(t, nil)
	before := m
	got := pressKey(m, "Z")
	if got.stage != before.stage || got.card != before.card || got.view != before.view || got.detail || got.confirmHold != nil {
		t.Fatal("unbound key changed the model")
	}
}

func TestNilKeyMapEqualsDefaults(t *testing.T) {
	a := agentsHoldModel(t, nil)
	b := agentsHoldModel(t, kmo{})
	for _, k := range []string{"H", "enter", "w", "j", "a"} {
		x, y := pressKey(a, k), pressKey(b, k)
		if x.card != y.card || x.detail != y.detail || x.cardWhy != y.cardWhy || (x.confirmHold == nil) != (y.confirmHold == nil) || x.toast != y.toast {
			t.Fatalf("key %q differs between nil and empty keymap", k)
		}
	}
}

func TestAgentsFooterRemap(t *testing.T) {
	m := agentsHoldModel(t, kmo{keymap.ScreenAgents: {"hold": {"x"}}})
	if f := m.stagesFooter(); !strings.Contains(f, "x hold") {
		t.Errorf("footer %q", f)
	}
	d := agentsHoldModel(t, nil)
	if f := d.stagesFooter(); !strings.Contains(f, "←/→ stage  j/k move  enter open  h human  H hold  a approve  R reload  ? help") {
		t.Errorf("default footer %q", f)
	}
}

func TestRemapTimeline(t *testing.T) {
	m := remapped(t, tlModel(120, 40, tlBusy()), kmo{keymap.ScreenTimeline: {"open": {"space"}, "move_down": {"n"}}})
	if m = pressKey(m, "j"); m.tlSel != 0 {
		t.Fatalf("old key j moved: %d", m.tlSel)
	}
	if m = pressKey(m, "n"); m.tlSel != 1 {
		t.Fatalf("remapped key n: %d", m.tlSel)
	}
	if pressKey(m, "enter").tlWhy {
		t.Fatal("old key enter toggles why")
	}
	m = pressKey(m, " ")
	if !m.tlWhy {
		t.Fatal("remapped space does not toggle why")
	}
	if got, _ := m.handleKey(keyMsg("esc")); got.tlWhy {
		t.Fatal("esc does not close why")
	}
}

func TestRemapMasterDetailTabs(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), kmo{keymap.ScreenMasterDetail: {"next_tab": {"."}}})
	m.view = 3
	if pressKey(m, "]").tab != 0 || pressKey(m, ".").tab != 1 {
		t.Fatal("next_tab remap wrong")
	}
}

func TestRemapLog(t *testing.T) {
	var es []AgentEntry
	for i := 0; i < 100; i++ {
		es = append(es, ent(AgentLine{Kind: "tool", Tool: "Read", Arg: fmt.Sprintf("file%03d", i)}))
	}
	src := &fakeAgentLog{res: AgentLogResult{State: LogRunning, Entries: es}}
	m := load(t, logModel(160, 45, "running", src))
	m = remapped(t, m, kmo{keymap.ScreenMasterDetail: {"raw_log": {"V"}}, keymap.ScreenLog: {"scroll_bottom": {"F"}, "scroll_page_up": {"P"}, "scroll_page_down": {"M"}}})
	if pressKey(m, "v").logMode != modeParsed || pressKey(m, "V").logMode != modeRaw {
		t.Fatal("raw_log remap wrong")
	}
	if got, _ := m.handleKey(keyMsg("pgup")); got.logVP.off {
		t.Fatal("old pgup still scrolls")
	}
	m = pressKey(m, "P")
	if !m.logVP.off {
		t.Fatal("remapped page_up does not scroll")
	}
	if m = pressKey(m, "G"); !m.logVP.off {
		t.Fatal("old key G still follows")
	}
	if m = pressKey(m, "F"); m.logVP.off {
		t.Fatal("remapped F does not follow")
	}
	lw, lrows := m.logWidthRows()
	topOf := func(m Model) int { _, s := m.logAllLines(lw); return m.logVP.top(s, lrows) }
	if got, _ := m.handleKey(keyMsg("pgdown")); topOf(got) != topOf(m) {
		t.Fatal("old pgdown still scrolls")
	}
	m = pressKey(m, "P")
	top := topOf(m)
	if m = pressKey(m, "M"); topOf(m) <= top {
		t.Fatal("remapped page_down does not scroll")
	}
	m = pressKey(m, "F")
	m = pressKey(m, "P")
	// Arrows scroll the log; j/k keep moving the list.
	if m, _ = send(m, "up"); !m.logVP.off {
		t.Fatal("up does not scroll the log")
	}
	m = pressKey(m, "F")
	if m, _ = send(m, "k"); m.logVP.off {
		t.Fatal("k scrolled the log")
	}
}

func TestRemapIssueListSortAndSearch(t *testing.T) {
	o := map[keymap.Screen]map[string][]string{keymap.ScreenIssueList: {"sort": {"x"}, "search": {"Q"}}}
	m := remapped(t, listModel(120, 30), o)
	if m = pressKey(m, "s"); m.il.sort != 0 {
		t.Fatal("old sort key still sorts")
	}
	if m = pressKey(m, "x"); m.il.sort == 0 {
		t.Fatal("new sort key does not sort")
	}
	if m = pressKey(m, "/"); m.il.searching {
		t.Fatal("old search key still searches")
	}
	if m = pressKey(m, "Q"); !m.il.searching {
		t.Fatal("new search key does not search")
	}
	sort := m.il.sort
	m = pressKey(m, "x") // input mode: typed, not run
	if m.il.search != "x" || m.il.sort != sort {
		t.Fatalf("search=%q sort=%d: mapped key fired while typing", m.il.search, m.il.sort)
	}
}

func TestRemapIssueListMoveAndFilters(t *testing.T) {
	o := map[keymap.Screen]map[string][]string{keymap.ScreenIssueList: {
		"move_down": {"n"}, "state_next": {"x"}, "filter_bar": {"w"}, "sort_reverse": {"z"}}}
	m := remapped(t, listModel(120, 30), o)
	if m = pressKey(m, "j"); m.il.sel != 0 {
		t.Fatal("old move key moves")
	}
	if m = pressKey(m, "n"); m.il.sel != 1 {
		t.Fatalf("new move key: sel=%d", m.il.sel)
	}
	if m = pressKey(m, "f"); m.il.state != 0 {
		t.Fatal("old state key works")
	}
	if m = pressKey(m, "x"); m.il.state != 1 {
		t.Fatal("new state key does not work")
	}
	if m = pressKey(m, "l"); m.il.bar {
		t.Fatal("old filter key works")
	}
	if m = pressKey(m, "z"); !m.il.asc {
		t.Fatal("new sort_reverse key does not work")
	}
	if m = pressKey(m, "w"); !m.il.bar {
		t.Fatal("new filter key does not open the bar")
	}
}

func TestRemapIssueListHoldClosedToast(t *testing.T) {
	o := map[keymap.Screen]map[string][]string{keymap.ScreenGlobal: {"hold": {"x"}}}
	m := remapped(t, listModel(120, 30), o)
	m.il.state = ilClosed
	m.il.sel = 0
	m = pressKey(m, "H")
	if strings.Contains(m.toast, "is closed") {
		t.Fatal("old hold key toasts")
	}
	m = pressKey(m, "x")
	if !strings.Contains(m.toast, "is closed") {
		t.Fatalf("toast %q", m.toast)
	}
}

func TestRemapIssueDetailKeys(t *testing.T) {
	var opened []string
	o := map[keymap.Screen]map[string][]string{
		keymap.ScreenIssueDetail: {"next_blocked": {"n"}},
		keymap.ScreenGlobal:      {"needs_human": {"x"}, "open_browser": {"b"}},
	}
	m := remapped(t, detailModel(160, 45, 1), o)
	m.open = func(u string) error { opened = append(opened, u); return nil }
	m.hold = func(int, string, bool) (string, error) { return "", nil }
	m = pressKey(m, "j")
	m = pressKey(m, "o")
	if m.detailIssue != 1 || len(opened) != 0 {
		t.Fatalf("old keys acted: issue=%d opened=%v", m.detailIssue, opened)
	}
	m = pressKey(m, "n")
	m = pressKey(m, "b")
	if m.detailIssue != 2 || len(opened) != 1 {
		t.Fatalf("new keys: issue=%d opened=%v", m.detailIssue, opened)
	}
	m = pressKey(m, "h")
	if m.confirmHold != nil {
		t.Fatal("old needs_human key prompts")
	}
	m = pressKey(m, "x")
	if m.confirmHold == nil {
		t.Fatal("new needs_human key does not prompt")
	}
	if m = pressKey(m, "enter"); m.confirmHold != nil {
		t.Fatal("enter did not cancel the prompt")
	}
}

func TestRemapIssueDetailOpenAndPrompt(t *testing.T) {
	o := map[keymap.Screen]map[string][]string{
		keymap.ScreenGlobal:    {"open": {"l"}, "confirm": {"Y"}},
		keymap.ScreenIssueList: {"filter_bar": {"w"}},
		keymap.ScreenDashboard: {"full_log": {"L"}},
	}
	m := remapped(t, pageModel(160, 45, 3, "body").WithJobs(baseJobs()), o)
	m.hold = func(int, string, bool) (string, error) { return "", nil }
	if m, _ = send(m, "enter"); m.jobPage {
		t.Fatal("enter still opens a job")
	}
	m, cmd := send(m, "l")
	if !m.jobPage || cmd == nil {
		t.Fatal("remapped open does not open the job page")
	}
	m.jobPage = false
	m = pressKey(m, "h")
	if m.confirmHold == nil {
		t.Fatal("hold prompt did not open from detail")
	}
	if m = pressKey(m, "enter"); m.confirmHold != nil {
		t.Fatal("enter did not cancel the prompt")
	}
	m = pressKey(m, "h")
	if _, cmd = m.handleKey(keyMsg("Y")); cmd == nil {
		t.Fatal("remapped confirm key did not confirm the prompt")
	}
}

func TestRemapIssueListOpenAndEnter(t *testing.T) {
	o := map[keymap.Screen]map[string][]string{
		keymap.ScreenGlobal:    {"open": {"l"}},
		keymap.ScreenIssueList: {"filter_bar": {"w"}},
		keymap.ScreenDashboard: {"full_log": {"L"}},
	}
	m := remapped(t, listModel(120, 30), o)
	if m, _ = send(m, "enter"); m.detail {
		t.Fatal("enter still opens the detail")
	}
	if m = pressKey(m, "l"); !m.detail {
		t.Fatal("remapped open does not open the detail")
	}
}

func TestIssueListEnterCancelsPrompt(t *testing.T) {
	m := listModel(120, 30)
	m.hold = func(int, string, bool) (string, error) { return "", nil }
	m = pressKey(m, "H")
	if m.confirmHold == nil {
		t.Fatal("hold prompt did not open from the list")
	}
	if m, _ = send(m, "enter"); m.confirmHold != nil {
		t.Fatal("enter did not cancel the prompt")
	}
}

func jobRemapModel(t *testing.T, o kmo) Model {
	t.Helper()
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), o)
	m.jobPage = true
	m.jobFiles = []JobFile{{Path: "a", Label: "a"}, {Path: "b", Label: "b"}}
	return m
}

func TestRemapJobKeys(t *testing.T) {
	m := jobRemapModel(t, kmo{keymap.ScreenJob: {"move_down": {"n"}, "open": {"u"}}})
	m, _ = m.jobKey("j")
	if m.jobFile != 0 {
		t.Fatal("old key j still moves")
	}
	m, _ = m.jobKey("n")
	if m.jobFile != 1 {
		t.Fatal("remapped key n does not move")
	}
	m, _ = m.jobKey("enter")
	if m.jobView {
		t.Fatal("old key enter still opens")
	}
	m, _ = m.jobKey("u")
	if !m.jobView {
		t.Fatal("remapped key u does not open")
	}
	m, _ = m.jobKey("esc")
	if m.jobView || !m.jobPage {
		t.Fatal("esc must leave the file view")
	}
}

func TestRemapJobQuitAndPage(t *testing.T) {
	m := jobRemapModel(t, kmo{keymap.ScreenGlobal: {"quit": {"x"}}})
	if m, _ = m.jobKey("q"); m.confirmQuit {
		t.Fatal("old key q still quits")
	}
	if m, _ = m.jobKey("x"); !m.confirmQuit {
		t.Fatal("remapped key x does not quit")
	}
	m = jobRemapModel(t, kmo{keymap.ScreenGlobal: {"help": {"?", "f1"}}})
	if m, _ = m.jobKey("esc"); m.jobPage {
		t.Fatal("esc must still go back")
	}
}

func TestRemapScannerKeys(t *testing.T) {
	m := remapped(t, model(100, 30, snapshot.Snapshot{}), kmo{keymap.ScreenScanner: {"move_down": {"n"}, "open": {"u"}, "run_now": {"x"}}})
	m.scPage = true
	m.scRuns = []ScannerRunRow{{Key: "r1"}, {Key: "r2"}}
	m, _ = m.scannerKey("j")
	if m.scSel != 0 {
		t.Fatal("old key j still moves")
	}
	m, _ = m.scannerKey("n")
	if m.scSel != 1 {
		t.Fatal("remapped key n does not move")
	}
	m, _ = m.scannerKey("enter")
	if m.scLog {
		t.Fatal("old key enter still opens")
	}
	m, _ = m.scannerKey("u")
	if !m.scLog {
		t.Fatal("remapped key u does not open")
	}
	m, _ = m.scannerKey("n") // log view ignores move
	if m.scSel != 1 {
		t.Fatal("move must be ignored in the log view")
	}
}

func TestJobScannerFootersShowRemapped(t *testing.T) {
	m := jobRemapModel(t, kmo{keymap.ScreenJob: {"open": {"u"}}})
	if f := m.footer(); !strings.Contains(f, "u view") {
		t.Fatalf("job footer %q does not show o", f)
	}
	m = jobRemapModel(t, nil)
	if f := m.footer(); !strings.HasPrefix(f, "esc back  ↑/↓ file  enter view") {
		t.Fatalf("default job footer changed: %q", f)
	}
}
