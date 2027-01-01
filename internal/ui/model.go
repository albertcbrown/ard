package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/albertcbrown/ard/internal/keymap"
	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// Model is the Bubble Tea model. It is read-only: it takes snapshots and
// draws them.
type Model struct {
	logPrefs  logPrefs  // line wrap, shared by the three log views for the session
	logFilter logFilter // filter and search, shared like logPrefs
	logMarks  logMarks  // marks of the Log tab's live log
	jobMarks  logMarks  // marks of the job page's live log

	Repo    string // owner/repo
	LogPath string // shown in the header
	version string // ard build version, shown under the brand

	take func(context.Context) snapshot.Snapshot
	open func(url string) error
	keys *keymap.KeyMap // effective key map; nil means the built-in defaults
	// approve runs the approval and returns a status line. It may block.
	approve func(n int) (string, error)
	// runNow forces a scanner or wakes a loop now; kind is "scanner" or "loop".
	runNow func(kind, name string) (string, error)
	// hold adds (release false) or removes (release true) a hold label:
	// ard:needs-human or ard:hold.
	hold func(n int, label string, release bool) (string, error)

	snap           snapshot.Snapshot
	width, height  int // height: rows above the operator dock
	termHeight     int // terminal rows
	op             operatorState
	feed           *feedState // operator feed lines; nil = none
	selected       int
	help           bool
	cfgScreen      bool           // the full-screen config view is open
	cfgTop         int            // first visible row of the config view
	stage, card    int            // view 2: focused stage column and card
	cardWhy        bool           // view 2: enter shows why for the focused card
	ascii          bool           // draw ASCII instead of ambiguous-width glyphs
	focus          dashBoxID      // view 1: the focused box
	boxSel         [boxCount]int  // view 1: selected row of each box
	dashNav        []dashNavEntry // view 1: focus and selections to restore on esc
	view           int            // active view, 1..6
	il             ilState        // view 6: issue list search, filters, sort and selection
	calmSel        int            // selected item of the calm view
	calmOpen       bool           // calm view card expanded
	sized          bool           // a WindowSizeMsg has arrived
	confirmQuit    bool
	confirmUnpause bool
	tlSel          int                 // view 4: selected Not-workable item
	tlWhy          bool                // view 4: explanation line open
	env            func(string) string // locale lookup; nil means os.Getenv
	tab            int                 // detail tab of view 3
	detail         bool                // full-screen issue detail is open
	detailIssue    int                 // issue shown in the detail
	detailScroll   int                 // first visible line of the description
	descFull       bool                // the full-page description reader is open
	descFullScroll int                 // first visible line in the reader
	detailJob      int                 // selected job row in the detail, oldest first; -1 until chosen
	detailJobs     []IssueJob          // every job of detailIssue, oldest first; nil until loaded
	detailJobsFor  int                 // issue detailJobs was requested for; 0 when none
	detailJobsErr  string
	backStack      []backEntry // pages esc returns to, newest last

	related          RelatedSource // Related panel data; nil keeps the snapshot's blockers and PR
	detailRelated    *Related      // nil until loaded
	detailRelatedFor int           // issue the related rows were requested for; 0 when none
	detailRelatedErr string
	relatedSel       int // selected Related row
	detailFocus      int // focusJobs, focusRelated or focusDesc

	jobs          JobSource // job page data; nil keeps enter inert
	jobPage       bool      // the job page is open
	jobView       bool      // a file of the job is open
	jobID         string
	jobFile       int // selected output file
	jobFacts      *JobFacts
	jobFiles      []JobFile
	jobErr        string
	jobLoaded     bool
	jobText       []string // raw lines of the open file; cleaned when drawn
	jobTextErr    string
	jobTextOK     bool
	jobTextLoaded bool

	jobLive         bool      // the open log view tails a running job
	jobLog          logHolder // tail entries held for the live log view
	jobLogState     string
	jobLogNote      string
	jobLogErr       string
	jobLogLoaded    bool
	jobVP           logViewport // scroll state of the file view
	jobCache        *linesCache
	jobLogMode      logMode
	jobPromptFolded bool // the prompt header of the log view is collapsed
	jobPrompt       *JobPrompt
	jobPromptErr    string
	jobPromptFor    string // job the prompt was requested for

	scanners    ScannerSource // scanner page data; nil keeps enter inert on scanner rows
	scPage      bool          // the scanner page is open
	scLog       bool          // a run's log is open
	scName      string
	scFacts     *ScannerFacts
	scRuns      []ScannerRunRow
	scIssues    []ScannerIssueRow
	scErr       string
	scLoaded    bool
	scSel       int         // selected run, newest first
	scSelKey    string      // key of the selected run; the selection follows it
	scVP        logViewport // scroll state of the run log
	scSeqs      []uint64    // entry sequence number of each scLogText line
	scLogText   []string
	scLogErr    string
	scLogState  string
	scLogNote   string
	scLogLoaded bool

	ctlLog  bool        // the controller log page is open
	ctlVP   logViewport // scroll state of the controller log
	ctlText []string
	ctlSeqs []uint64
	ctlErr  string
	readLog func(path string) ([]string, error) // tests inject a fake; nil reads the file

	agentLog   AgentLogSource // Log tab agent output; nil keeps events only
	logKey     string         // issue/job the held output belongs to
	logEntries []logEntry     // agent output held, oldest first, capped
	logState   string
	logNote    string
	logErr     string
	logLoaded  bool
	logTrimmed bool        // older output was dropped or scrolled out of the tail
	logMode    logMode     // transcript, parsed or raw
	logVP      logViewport // scroll state of the Log tab
	logCache   *linesCache // rendered Log tab lines, shared by Model copies

	ctl            Controls
	now            func() time.Time
	toast          string
	toastUntil     time.Time
	confirmApprove *snapshot.QueueItem
	confirmRunNow  *runNowPrompt
	starter        StarterSource  // starter_update action; nil keeps the key inert
	starterDlg     *starterDialog // the starter update confirm dialog
	starterBusy    bool           // an update is being proposed
	confirmHold    *holdPrompt
	reload         *issueReload // pending R: reload issues from GitHub
	status         string       // result of the last approval, shown in the footer
}

// Controls are the local actions the keys p, + and - perform. They are local
// controls (pause file, slot override), not GitHub effects.
type Controls interface {
	Pause() error
	Unpause() error
	SlotUp() (string, error)
	SlotDown() (string, error)
	// BudgetUp and BudgetDown move today's repo spend cap by $10.
	BudgetUp() (string, error)
	BudgetDown() (string, error)
}

// ToastFor is how long a toast stays on screen.
const ToastFor = 4 * time.Second

// WithControls returns m with the p, + and - keys wired to c; nil keeps them inert.
func (m Model) WithControls(c Controls) Model { m.ctl = c; return m }

func (m Model) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func (m *Model) setToast(s string) {
	m.toast, m.toastUntil = s, m.clock().Add(ToastFor)
}

type approveDoneMsg struct {
	n    int
	role string
	line string
	err  error
}

// WithApprove enables the approve key; fn runs the operator's approval.
func (m Model) WithApprove(fn func(n int) (string, error)) Model {
	m.approve = fn
	return m
}

// runNowPrompt is the pending "run scanner now" confirmation.
type runNowPrompt struct{ Name string }

type runNowDoneMsg struct {
	kind, name, line string
	err              error
	running          bool // the scanner was running when the run was queued
}

// WithKeyMap sets the effective key map. Nil keeps the built-in defaults.
func (m Model) WithKeyMap(k *keymap.KeyMap) Model {
	m.keys = k
	return m
}

var (
	defaultKeysOnce sync.Once
	defaultKeys     *keymap.KeyMap
)

// km is the key map in effect: the one set with WithKeyMap, else the defaults.
func (m Model) km() *keymap.KeyMap {
	if m.keys != nil {
		return m.keys
	}
	defaultKeysOnce.Do(func() { defaultKeys, _ = keymap.NewKeyMap(nil) })
	return defaultKeys
}

// keyLabel is the first effective key of an action on a screen, as shown in
// footers; "space" is shown as written.
func (m Model) keyLabel(s keymap.Screen, name string) string {
	ks := m.km().Keys(s, name)
	if len(ks) == 0 {
		return ""
	}
	return ks[0]
}

// WithRunNow enables the n key; fn forces a scanner or wakes a loop.
func (m Model) WithRunNow(fn func(kind, name string) (string, error)) Model {
	m.runNow = fn
	return m
}

// holdPrompt is the pending hold/release confirmation.
type holdPrompt struct {
	Issue   int
	Label   string
	Release bool
}

type holdDoneMsg struct {
	n       int
	label   string
	release bool
	line    string
	err     error
}

// WithHold enables the hold keys; fn adds or removes the given label.
func (m Model) WithHold(fn func(n int, label string, release bool) (string, error)) Model {
	m.hold = fn
	return m
}

type tickMsg struct{}
type snapMsg snapshot.Snapshot

// RefreshEvery is the redraw interval.
const RefreshEvery = time.Second

// viewNames are the names of views 1..5.
var viewNames = [6]string{"Dashboard", "Agents", "Master-detail", "Timeline", "Calm", "Issue list"}

// New returns a Model. take must make no GitHub call; open may be nil.
func New(repo, logPath, version string, take func(context.Context) snapshot.Snapshot, open func(string) error) Model {
	return Model{Repo: repo, LogPath: logPath, take: take, open: open, version: version, view: 3, ascii: asciiFromEnv(), logCache: &linesCache{}, jobCache: &linesCache{}}
}

func (m Model) tick() tea.Cmd {
	return tea.Tick(RefreshEvery, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m Model) fetch() tea.Cmd {
	take := m.take
	return func() tea.Msg { return snapMsg(take(context.Background())) }
}

// Init takes the first snapshot at once.
func (m Model) Init() tea.Cmd { return tea.Batch(m.fetch(), m.waitFeed()) }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height, m.sized = msg.Width, msg.Height, true
		m.termHeight = msg.Height
		m.relayout()
		return m, tea.ClearScreen
	case tea.PasteMsg:
		if m.op.on && m.op.focus {
			m = m.operatorPaste(msg.Content)
		}
	case feedMsg:
		if m.feed != nil {
			m.feed.add(FeedRecord(msg))
		}
		return m, m.waitFeed()
	case tickMsg:
		if m.toast != "" && !m.clock().Before(m.toastUntil) {
			m.toast = ""
		}
		cmds := []tea.Cmd{m.fetch()}
		m.ctlRefresh()
		if c := m.scannerRefresh(); c != nil {
			cmds = append(cmds, c)
		}
		if c := m.logRefresh(); c != nil {
			cmds = append(cmds, c)
		}
		if c := m.jobLogRefresh(); c != nil {
			cmds = append(cmds, c)
		}
		return m, tea.Batch(cmds...)
	case snapMsg:
		m.snap = snapshot.Snapshot(msg)
		m.reloadCheck(m.snap)
		m.move(0)
		m.clampBoxSel()
		m.clampStage(buildStages(m.snap, m.clock()))
		m.calmSel = m.calmSelected(len(calmItems(m.snap)))
		m.tlMove(0)
		return m, m.tick()
	case scannerLoadedMsg:
		m.onScannerLoaded(msg)
	case logLoadedMsg:
		m.onLogLoaded(msg)
	case runLogLoadedMsg:
		m.onRunLogLoaded(msg)
	case jobLoadedMsg:
		was := m.jobFacts != nil && m.jobFacts.Status == "running"
		m.onJobLoaded(msg)
		if c := m.jobLogSwitch(was); c != nil {
			return m, c
		}
	case jobAgentLogMsg:
		m.onJobAgentLog(msg)
	case promptLoadedMsg:
		m.onPromptLoaded(msg)
	case fileLoadedMsg:
		m.onFileLoaded(msg)
	case starterPreviewMsg:
		m.onStarterPreview(msg)
	case starterDoneMsg:
		m.onStarterDone(msg)
	case runNowDoneMsg:
		if msg.err != nil {
			m.setToast(fmt.Sprintf("run %s %s failed: %s", msg.kind, Clean(msg.name), Clean(msg.err.Error())))
		} else if msg.running {
			m.setToast(fmt.Sprintf("%s is running; runs again when it ends", Clean(msg.name)))
		} else {
			m.setToast(Clean(msg.line))
		}
	case approveDoneMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("approve #%d failed: %s", msg.n, Clean(msg.err.Error()))
		} else {
			m.status = Clean(msg.line)
			if !strings.HasPrefix(m.status, "dry-run") && msg.role != "" {
				m.status = fmt.Sprintf("approved #%d; %s starts on the next workers tick", msg.n, Clean(msg.role))
			}
		}
	case holdDoneMsg:
		if msg.err != nil {
			verb := "hold"
			if msg.label == labels.ExecutorFailed {
				verb = "retry"
			} else if msg.release {
				verb = "release"
			}
			m.status = ""
			m.setToast(fmt.Sprintf("%s #%d failed: %s", verb, msg.n, Clean(msg.err.Error())))
		} else {
			m.status = ""
			line := Clean(msg.line)
			if msg.label == labels.Hold && !msg.release && !strings.HasPrefix(line, "dry-run") {
				for _, r := range m.snap.Running {
					if r.Issue == msg.n && r.Stage == string(labels.StageWorker) {
						line = fmt.Sprintf("held #%d; the running worker job finishes first", msg.n)
						break
					}
				}
			}
			if !strings.HasPrefix(line, "dry-run") && !strings.HasPrefix(line, "held #") {
				switch {
				case msg.label == labels.NeedsHuman && !msg.release:
					line = fmt.Sprintf("#%d marked: needs a person", msg.n)
				case msg.label == labels.NeedsHuman:
					line = fmt.Sprintf("#%d cleared: ard can work on it again", msg.n)
				case msg.release && msg.label != labels.ExecutorFailed:
					line = fmt.Sprintf("released #%d", msg.n)
				}
			}
			m.setToast(line)
		}
	case issueJobsLoadedMsg:
		m.onIssueJobsLoaded(msg)
	case relatedLoadedMsg:
		m.onRelatedLoaded(msg)
	case tea.KeyPressMsg:
		nm, cmd := m.handleKey(msg)
		nm, load := nm.loadDetailJobs()
		nm, loadRel := nm.loadDetailRelated()
		return nm, tea.Batch(cmd, load, loadRel)
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	v := tea.NewView(Render(m))
	v.AltScreen = true
	return v
}
