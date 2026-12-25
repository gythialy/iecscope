// Package ui draws the window from state. It never blocks: every network call
// is handed to the session on a goroutine and the frame is rebuilt when the
// session reports back.
//
// Two goroutines therefore share one state: the frame, and the operation a
// button started. App.mu is the lock between them — a frame holds it for its
// whole pass, an operation holds it around the fields it touches and never
// across a call that waits — so a pane helper must not take it again, and an
// operation asks for a frame only after it has let go.
package ui

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"

	"github.com/egoist/mygo"
	mygoi18n "github.com/egoist/mygo/i18n"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/trace"
	"github.com/gythialy/iecscope/internal/applog"
	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/mcp"
	"github.com/gythialy/iecscope/internal/record"
	"github.com/gythialy/iecscope/internal/redundancy"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// visibleRows bounds what one frame draws. The buffer keeps far more; drawing
// all of it costs a frame per append for no one's benefit.
const visibleRows = 400

// App is the window's state. The view reads it and handlers change it; no
// widget keeps its own copy of anything here.
//
// Two goroutines touch this state: the frame, and the operation a button starts,
// because every one of those waits on the wire and cannot run on the frame that
// drew the button. mu is the one lock between them: a frame holds it for its whole
// pass, an operation holds it around the fields it reads or writes, and neither
// holds it across a call that waits.
// phaseState is one interrogation snapshot: which milestone the answer
// reached, how many objects it brought, and whether it ever ran.
type phaseState struct {
	phase session.Phase
	count int
	seen  bool
	// gen is the interrogation run that produced this snapshot. Zero is a
	// hand-set test snapshot, which the guard lets through only when no run
	// has minted a generation yet.
	gen uint64
}

type App struct {
	mu sync.Mutex

	Rows *ledger.Buffer
	Sess *session.Session
	// Dark is the theme: a signal, because the palette every style is written
	// with is chosen from it.
	Dark *u.Signal[bool]

	// instances is the list of endpoints this window runs (F12.1). It is never
	// nil: New builds one when the caller has none, so a pane never has to ask.
	// Its own lock is the manager's, not mu — a frame reads snapshots through
	// it rather than holding the window while a port is being opened.
	instances *instance.Manager

	// screen is which of the two surfaces the window shows: the instance list,
	// where an instance is chosen, and the workspace of the chosen one. It is a
	// signal because v1 builds structure from signals: the body runs once, and a
	// plain field could not make the next frame draw another screen.
	screen *u.Signal[screen]
	// panel is the workspace's open view. Also a signal, for the same reason.
	panel *u.Signal[panel]

	// wi is the new-instance wizard's draft (F12.4), open or not.
	wi wizardForm

	// st is the instance-settings drawer of S12, open or not.
	st settingsForm

	// ds is the dataset editor's draft (F13.1), and datasets is the library
	// (F13.3). The library is a store, not a copy: the pane reads it every frame.
	ds       *editorForm
	datasets *dataset.Library

	ledgerSel int
	// moreOpen is the topbar's more menu, as a signal the window owns.
	moreOpen *u.Signal[bool]

	// selSeen is the frame the table last reported, so a field set by a handler
	// is not overwritten by the table's own value every frame.
	selSeen uint64
	// selSig is the frame chosen in the ledger: the table writes it.
	selSig *u.Signal[uint64]

	// agentDialogSig is the agent gate's dialog state, made once.
	agentDialogSig *u.Signal[bool]

	// station is what the last station event said, per instance (S4). The
	// workspace draws the newest answer and the points table names the master
	// that wrote a point.
	station map[string]stationState

	// openID is the instance whose workspace is on show, and lives is the
	// session each master instance owns. A master's link belongs to that
	// instance — its parameters, its ledger counters, its state — so the window
	// switches which session a pane talks to instead of sharing one.
	//
	// A station owns no session here: answering a master is the station's work
	// (F10.1), not a client link. A signal, because the title, the panes and the
	// sidebar all read it.
	openID *u.Signal[string]
	lives  map[string]*session.Session

	// phaseSeq is the interrogation's progress as one signal: the phase, the
	// object count, whether it ever ran, and the generation that produced it.
	// Show conditions and pane keys subscribe with Get(); Peek is reserved for
	// one-shot handler reads (phaseSnapshot) that must not subscribe. Reading it
	// with Peek inside a Show froze the strip on its first evaluation, which is
	// why a fast loopback answer hid the pending line entirely (M1).
	//
	// reached is every milestone this answer passed through. The confirmed phase
	// lasts as long as the station needs to send its data — on loopback that is
	// microseconds — so a frame drawn afterwards cannot catch it. A view that
	// had the phase on screen once is what S2.4 asserts, and this is the record
	// of that.
	phaseSeq  *u.Signal[phaseState]
	reached   map[session.Phase]bool
	reachedMu sync.Mutex
	// phaseGen mints one generation per interrogation click. A stale Post from
	// an older run must never overwrite a newer run's state.
	phaseGenMu sync.Mutex
	phaseGen   uint64

	// lang is the language the window is drawn in: a signal, because every label
	// is made in it and a change remakes the tree.
	lang *u.Signal[i18n.Lang]

	form   connectForm
	cmd    commandForm
	selSeq uint64
	// cmdScroll drives the command column's scroll offset.
	cmdScroll *u.ScrollState
	// ledgerScroll keeps the ledger's sideways offset when the window is
	// narrower than the table's columns.
	ledgerScroll *u.ScrollState
	// inspectorOpen is the narrow ledger's bottom strip expansion (S18/S19).
	inspectorOpen *u.Signal[bool]
	// residentOpen expands the commands view's resident telegrams below
	// 1280, where the 388 column would squeeze the form out of the window.
	residentOpen *u.Signal[bool]
	// pointSel is the points row the inspector reads: the last row pressed.
	// Zero means none, which is what an empty table shows.
	pointSel uint32
	// objCat is the points table's category filter: 0 is every row, 1–4 are
	// AI/DI/AO/DO as the board's category list names them.
	objCat int
	// objSearch filters point rows by IOA text (empty = every row).
	objSearch string
	// fileDir is the file page's direction filter: "" is every operation, else
	// the operation word the result carries (下载/上传/目录).
	fileDir string

	// filterCells are the filter bar's seven inputs, keyed by their label. v1
	// binds a TextInput to a signal rather than to a *string, and the bar and
	// the dialog edit the same fields. See filterField.

	// textCells and boolCells are the bridges in cells.go: one cell per bound
	// field, keyed by name, kept in step with the field it was made for.
	textCells map[string]*u.Signal[string]
	boolCells map[string]*u.Signal[bool]

	// intCells is the same bridge for a number typed into a text field.
	intCells map[string]*u.Signal[string]

	// numCells are NumberInput's float64 cells, keyed by name (cells.go):
	// the settings window's stepped fields. The bridge target is a
	// function, not a *float64, because the ceiling's twin is an int field
	// and the backoff's is a seconds string — the conversion lives with
	// the caller.
	numCells  map[string]*u.Signal[float64]
	numFields map[string]func() float64
	numSet    map[string]func(float64)
	// numWrites counts set() calls per stepped field (both writers, P0 F
	// probe): it prices the duplicate write, never a duplicated step.
	numWrites map[string]int

	// pending are the copies from a bound cell back into its field, run once
	// the frame is drawn: a cell read as it is made would be a read inside the
	// body, which is what DynamicOn forbids.
	pending []func()

	// segCells are the segmented controls' choices, one cell per control.
	segCells map[string]*u.Signal[int]
	// segHooks fire when a segmented choice changes (settings appearance
	// previews ride these, since the deferred copy only runs on rebuild).
	segHooks map[string]func(int)

	// bumpQueued keeps one remake per frame however many setters ran.
	// textFields, boolFields, intFields and segFields are what each cell stands
	// for, so a frame that did not rebuild the body still copies its typed value
	// back into the field.
	textFields map[string]*string
	boolFields map[string]*bool
	intFields  map[string]*int
	segFields  map[string]*int

	// redMsg is the redundancy pane's refusal line, as a cell.
	redMsg *u.Signal[string]

	// errCells are the draft's refusals, one cell per field: the input beside a
	// field follows its cell, and the cell is filled when a step is judged.
	errCells map[string]*u.Signal[string]

	// screenIndex folds the screen and the frame counter into one index for
	// TabPanels: the panes show state that is not a signal.
	screenIndex *u.Signal[int]

	// tick counts frames: the panes show state that is not a signal, so they are
	// remade on this counter, which the window's frame loop moves.
	tick *u.Signal[int]

	// panelMovedBy says who moved the pane last: the switch, or something else.
	// The switch only re-syncs its own cell when it was not the one that moved it.
	panelMovedBy paneMover

	// armCell is the save-as dialog's "press again to overwrite" line: the press
	// arms it, and the line follows the cell.
	armCell *u.Signal[bool]

	// pausedSig is the ledger's pause, as the status chip follows it.
	pausedSig *u.Signal[bool]

	// viewSwitchCell is the toolbar's view switch, made once with the window.
	viewSwitchCell *u.Signal[int]

	// langCell is the window's language: every label is made in it, so a change
	// remakes the tree.
	langCell *u.Signal[i18n.Lang]

	// instancesCell is the snapshot the list screen follows: the manager is not
	// a signal, so a cell carries what it holds to the table and its footer.
	instancesCell *u.Signal[[]*instance.Instance]

	// drain runs what a window's queue holds; a test window sets it, and Frame
	// calls it so a goroutine's work lands before the frame is drawn.
	drain func()

	// cellLoop is the frame loop that keeps the fields in step with the cells
	// their controls write. It is made once, on the first frame.
	cellLoop *u.FrameLoop
	// settingsLoop is the settings child's own copy of that loop (its frame
	// loop never sees the main window's), made once on its first frame.
	settingsLoop *u.FrameLoop
	// settingsCtx is the settings child's context, captured on its first
	// frame: the queue a theme commit posts the child's re-theme onto.
	settingsCtx *u.Context

	// drawMu guards rendering, which the frame writes and a redraw reads.
	// busyMu guards busy alone: a read operation clears it from its goroutine
	// while the frame reads it, and the window's own lock is held by the painter
	// that is reading — a second Lock on it here would deadlock.
	busyMu sync.Mutex
	// cmdMu guards the drawer's own flags: an execute clears them from its
	// goroutine while a button's binding reads them on the frame's thread.
	cmdMu sync.Mutex
	// liveMu guards liveTrackd and reduceMotion: the painter reads them while a
	// read operation can too.
	liveMu sync.Mutex
	// liveTrackd is each connection's last ledger length and when it changed:
	// the pulse's memory (S14.7-9). Guarded by a.mu like the rest of the state.
	liveTrackd map[string]*liveTrack
	// reduceMotion is the desktop asking for less motion (S14.9): the pulse stops
	// whether the frames are moving or not.
	reduceMotion bool

	// stationMu guards station alone: a station's events arrive on its own
	// goroutine while the frame reads the map, and a lock of this map's own is
	// what keeps the reader from having to know whether it is held.
	stationMu sync.Mutex
	// ctx is the window this app draws into, taken on the first frame. It is the
	// way back to the main thread from a dial's goroutine: Context.Post queues
	// the write for the frame to run.
	ctx *u.Context

	// pendMu guards pending: the deferred copies are queued from the frame's
	// painters and taken by the frame loop, on the same thread but not always in
	// the same call.
	pendMu sync.Mutex

	drawMu sync.Mutex

	// rendering is true while the tree is being built: a painter must not change
	// the tree's shape, and bump is a no-op inside one.
	rendering bool

	// rev counts the state changes the tree's shape depends on. v1 builds the
	// tree once and repaints what a signal says changed, so a plain field cannot
	// make the next frame draw a dialog; the setter bumps this instead.
	rev *u.Signal[int]

	// dialogCells hold each dialog's open state: DialogBase subscribes to one,
	// and a cell made inside the frame would close the dialog it opened.
	dialogCells map[string]*u.Signal[bool]

	// cmp is the field comparison (F3.4): which frames are pinned beside the
	// one being read, in the order they were pinned. Empty means the detail
	// panel shows one frame, as it always did.
	cmp []uint64

	// global is the settings window's state: the draft a pane edits and the
	// committed copy 保存 writes through. Separate from form: form is the
	// per-connection parameters (F1.4), this is the app-wide ones (F9.6).
	global   globalSettings
	settings globalDraft

	// settingsWin is the live settings child window, set by the shell when
	// one opens; nil in a Tester, where the DialogBase mount stands in.
	settingsWin *mygo.Window
	// cmdFolded is the counter/parameter cards' collapsed state, so the
	// command column's first screen stays reachable at short heights.
	cmdFolded *u.Signal[bool]
	// foldClicks/residentClicks count the two fold buttons' presses (P0
	// arrival probe): a real-machine report can then separate "the click
	// never arrived" from "it arrived and the frame did not refresh".
	// Tester asserts the same counters; remove only after the P1 pass.
	foldClicks     int
	residentClicks int

	// filter is the text of the five filter fields, as typed; the compiled form
	// lives in the buffer, where it is judged once per appended frame.
	filter    ledger.Query
	filterMsg string

	// rec is the recording in progress, if any; replay is the controls' state.
	rec    *record.Recorder
	replay replayState

	// paused freezes the ledger at pauseSeq while frames keep arriving; the
	// advanced filter dialog edits the three fields the bar does not show.
	paused       bool
	pauseSeq     uint64
	advancedOpen bool
	// focusRow asks the next frame to move the keyboard focus to the selected
	// row after an arrow key, so the focus ring follows the selection.
	focusRow bool

	// F6: the file transfer client and the section's fields. The client holds no
	// master: it is pointed at the session's on every operation, so a pane that
	// is not connected says so instead of transferring into a void. fileMu
	// guards file (see fileMsgNow); painters already hold mu under drawFrame.
	files  *filetransfer.Client
	fileMu sync.Mutex
	file   fileForm

	// F7.1: the redundant session, nil unless the operator opened one, and the
	// fields that describe it.
	dual *redundancy.Dual
	red  redundancyForm

	// F10: the simulated outstation and the patrol.
	sim       *sim.Outstation
	simCancel context.CancelFunc
	simF      simForm
	patrol    patrolForm

	// clock is the clock drawer's state (S20): opened from the toolbar, its
	// cell made with the window so the first frame can mount it.
	clock clockForm

	// agent is the Agent access group: its switches and the endpoint they own.
	agent agentPanel

	// logs is the audit trail as the log pane last read it, with the moment it
	// read and the failure that kept it from reading, if any.
	logs   []mcp.AuditLine
	logAt  time.Time
	logErr string

	// Sets is the parameter set store; nil when the config directory could not
	// be opened, in which case the section says so instead of pretending.
	Sets     *configStore
	setName  string
	setItems []configItem
	setMsg   string
	// saveOpen is the Save-as dialog; saveName is the draft it edits and saveArm
	// is the name it has already asked about once.
	saveOpen bool
	saveName string
	saveArm  string
	// connectedWith is the set name the live session was opened with, so that
	// deleting it while connected can be refused.
	connectedWith string

	busy   bool
	notice string

	// deleteAsk is the instance a delete is waiting on: its id, and whether the
	// dialog is up. Delete is not undoable, so the row's menu asks before it
	// runs (S14.6). Empty id means no dialog.
	deleteAsk string

	// clearAsk is whether the ledger-clear confirmation is up (S19.2/S19.5):
	// clearing drops the retained frames, so the press that asks for it
	// confirms first, like the delete above.
	clearAsk bool

	// mastersOverride replaces an instance's master count in a headless frame:
	// a test cannot connect a master, and the sidebar's connection rows only
	// exist when one is connected. Nil in a real window.
	mastersOverride *int

	// connMock stands in for peers the runtime does not expose (connections.go);
	// connSelSig is the chosen link per instance, a signal because the row's
	// selected look and the breadcrumb follow it.
	connMock   []connRow
	connSelSig *u.Signal[map[string]int]

	// detailOpen is which frame-detail nodes the operator unfolded; the map
	// is the window's, not the frame's, so a handler's write survives a redraw.
	detailOpen map[string]bool

	// connsOpenSig is the set of stations whose full master list is showing. The
	// canvas draws the folded line as a button, so it has to open: a station
	// with more than connRowsShown masters had no way to reach the rest.
	connsOpenSig *u.Signal[map[string]bool]

	// The inspector's copy line (S19.3): what the last copy took, readable
	// without rebuilding the ledger.
	copiedSig *u.Signal[string]
	// ledgerPicked is the ledger's several-row choice, keyed by sequence.
	ledgerPicked *u.Set[uint64]
	// pulse is the live dot's breathing, made once with the window.
	pulse *u.Animated
	// hexText is what the detail pane's hex dissector holds.
	hexText string
	// recDone is the last recording's closing line, kept so the stop's
	// answer is still there after the redraw that follows it.
	recDone string

	// exportNote/exportErr/exportTarget are the objects pane's CSV export:
	// what the last export wrote, why it could not, and where it writes.
	exportNote   string
	exportErr    bool
	exportTarget string

	// log is the app log: where refusals that outlive the ledger are kept.
	log *applog.Log

	// sidebarSig is the sidebar's width: the divider drags it and the layout
	// file remembers it (shell.go).
	sidebarSig *u.Signal[float32]
	// collapsedSig is the set of stations whose link subtree is folded; the
	// layout file remembers it too (shell.go, S14.19/20).
	collapsedSig *u.Signal[map[string]bool]
	// sidebarRows are the instance rows the last rebuild made: the handles the
	// keyboard walks the list by (S14.18) and the one the open instance is
	// scrolled to (S14.22). sidebarRevealed is the instance last scrolled to.
	sidebarRows     map[string]u.Element
	sidebarRevealed string
	// reveal, when set, is how 查看数据目录 opens a folder in a test: the
	// runtime's own way is the fallback (sidebar.go).
	reveal func(string)
	// sidebarMenus is one row menu's open state, keyed by row.
	sidebarMenus map[string]*u.Signal[bool]
	// renaming is the instance whose row is edited in place (S14.23), renameText
	// what its field holds and renameErr the refusal under the field (S14.29).
	// Signals, because the rail is drawn from them: the field appears on the
	// row the id names, and the refusal line while it stands.
	renaming   *u.Signal[string]
	renameText *u.Signal[string]
	renameErr  *u.Signal[string]
	// renameRefused is the name the manager last refused, so the rebuild a
	// refusal causes does not put the same refusal to it twice; renameFocus is
	// the instance whose field still has to take the keyboard.
	renameRefused string
	renameFocus   string
	// layoutRoot is where the layout file lives; layoutWatched keeps the
	// width watcher single, and layoutCancel stops a pending save.
	layoutRoot    string
	layoutWatched bool
	layoutCancel  func()
}

// New returns the window state. It opens on the instance list (F12.1): the
// window's own session is one endpoint among them, and the list is where the
// others are made.
func New(rows *ledger.Buffer, s *session.Session, sets *configStore, instances *instance.Manager) *App {
	if instances == nil {
		// A window with no data root keeps its instances in memory. The app
		// always passes one; a test that does not gets a list that still works.
		instances = instance.NewManager("", instance.DefaultCeiling)
	}
	// The library lives beside the instance list, in the same data root: one
	// directory an operator can copy between machines (F13.3).
	datasets := dataset.NewLibrary(instances.Root())
	a := &App{
		Rows: rows, Sess: s, Sets: sets, instances: instances,
		datasets: datasets, lang: u.NewSignal(i18n.System),
		Dark: u.NewSignal(false),
		// The window opens where the operator left it. An empty list — or an
		// instance deleted since — opens on the first-launch screen rather than on
		// a table with no rows.
		// The canvas makes 概览 the view an instance opens on (viewNotes'
		// default).
		screen: u.NewSignal(screenInstances), panel: u.NewSignal(panelOverview),
		openID:        u.NewSignal(""),
		lives:         make(map[string]*session.Session),
		ledgerScroll:  u.NewScrollState(),
		cmdScroll:     u.NewScrollState(),
		inspectorOpen: u.NewSignal(false),
		form:          newConnectForm(), cmd: newCommandForm(), replay: newReplayState(),
		files: filetransfer.New(nil), file: newFileForm(),
		red: newRedundancyForm(), simF: newSimForm(), patrol: newPatrolForm(),
		agent: newAgentPanel(),
		// The cells the frame follows, made with the window: a signal may not be
		// made in a painter, and the first frame reads them.
		rev: u.NewSignal(0), redMsg: u.NewSignal(""), tick: u.NewSignal(0),
		phaseSeq:  u.NewSignal(phaseState{}),
		pausedSig: u.NewSignal(false), ds: newEditorForm(),
		// Every field's refusal, made up front: the inputs beside them follow
		// these cells, and a binding must find one, not make one.
		errCells: newWizardErrCells(),
		armCell:  u.NewSignal(false),
		// The rail's in-place rename (S14.23–S14.29), made with the window: the
		// first frame's rows read these, and a Show that read a nil cell on it
		// would subscribe to nothing.
		renaming:     u.NewSignal(""),
		renameText:   u.NewSignal(""),
		renameErr:    u.NewSignal(""),
		copiedSig:    u.NewSignal(""),
		ledgerPicked: u.NewSet[uint64](),
		// The instance drawer's cell, made with the window: a Show that read a nil
		// cell on the first frame would subscribe to nothing, and the drawer would
		// never mount.
		st:    newSettingsForm(),
		clock: newClockForm(),
	}
	// The app-wide settings open on what this window already does: the data
	// root it writes to, the default master ceiling, the catalogue's language.
	a.global = defaultGlobalSettings(instances.Root())
	// The settings page cell exists before the first frame (B2): a cell
	// created lazily by the first setSettingsPage arrives after the first
	// build's Show conditions already read the page as a plain field, so
	// they subscribed to nothing and froze on the first page until a remount.
	a.settings.pageCell = u.NewSignal(pageNetwork)
	a.settings.page = pageNetwork
	// Appearance persists across launches (Q2): a saved language/theme wins
	// over the system-follow default. An explicit saved language also seeds
	// the cell with its concrete value; System leaves the cell on System so
	// language() resolves it live against the framework locale.
	if saved, err := config.LoadSettings(instances.Root()); err == nil {
		if saved.Language == string(i18n.EN) {
			a.global.Language = i18n.EN
			a.lang.Set(i18n.EN)
		} else if saved.Language == string(i18n.ZH) {
			a.global.Language = i18n.ZH
			a.lang.Set(i18n.ZH)
		}
		if saved.Theme == "light" || saved.Theme == "dark" {
			a.global.Theme = saved.Theme
		}
	}
	// The Dark signal starts false whatever the saved choice says: without
	// applying it here, an explicit light choice at launch reads as the
	// framework's system appearance (dark on a dark-mode host).
	a.applyThemeMode()
	a.log = applog.Open(applog.Options{Dir: appLogDir(instances.Root())})
	if s != nil {
		s.SetReconnect(a.global.Reconnect, a.global.Backoff, a.global.ReplayInit)
		// A refusal is written where it outlives the ledger's buffer. The
		// closure reads a.log when it fires rather than capturing it, so a
		// window that swaps in another log does not keep writing into the
		// old one (S29.3).
		s.OnProtocolError(func(line string) {
			if a.log != nil {
				a.log.Error(line)
			}
		})
	}
	// The station's answers land in the window's own state (S4.2, S4.3): the
	// manager runs the station, but only the window can draw what it heard.
	instances.SetObserver(a.heardFromStation)
	a.wi = newWizardForm(instances)
	a.refreshSets()
	a.loadAgent()
	// The width the last run left, before the first frame lays anything out.
	// The watcher itself waits for the first frame: a Watch is an effect,
	// and registering one outside a window panics.
	a.loadLayout()
	// Cold-start invariant (N2=C): the window always opens on the instance
	// list. LastOpen is remembered for the list's recent row and restored
	// only by an explicit SeedOpenInstance after the first frame — never by
	// focus, Show or settling, so a quiet launch stays on the list.
	return a
}

// language is the language the window draws in. The zero App — a TestMain that
// built one with a struct literal, a test that forgot New — draws in Default
// rather than in the empty tag, which no catalogue answers.
// themeMode is the appearance choice: "light", "dark", or "system" ("" = system).
func (a *App) themeMode() string {
	if a.global.Theme == "" {
		return "system"
	}
	return a.global.Theme
}

func (a *App) applyThemeMode() {
	if a.Dark == nil {
		return
	}
	switch a.themeMode() {
	case "dark":
		a.Dark.Set(true)
	case "light":
		a.Dark.Set(false)
	default:
		// system: keep current effective value (topbar toggle / OS sync owned elsewhere)
	}
}

func (a *App) language() i18n.Lang {
	// The zero App — a test that does not build a window — draws in the default
	// language: it has no cell, and a nil read is not a language.
	if a.lang == nil {
		return i18n.Default
	}
	// Peek, not Get: language() is called from a dial's goroutine as well as from
	// the frame, and reading a signal off the painter's thread walks the effect
	// graph the frame is walking.
	if l := a.lang.Peek(); l != "" {
		return l
	}
	// System: follow the OS language the framework reports (App.Locale);
	// anything outside the shipped pair falls back to the default.
	if tag := mygoi18n.Locale(); strings.HasPrefix(tag, "en") {
		return i18n.EN
	}
	return i18n.Default
}

// setLanguage changes the language the window draws in and asks for the frame
// that redraws it. Nothing restarts: the next frame reads the new tag out of the
// catalogue, and the pane that has already been drawn keeps the language it was
// drawn in until then.
// SeedSystemLanguage resolves the System choice once at startup (production
// entry only): seed the concrete resolved language into the cell — en-prefixed
// framework locale opens in English, anything else in the default. Persisted
// explicit choices were already applied by New, and System is the only value
// that may be resolved here.
func (a *App) SeedSystemLanguage() {
	if a.global.Language != i18n.System {
		return
	}
	a.setLanguage(a.language())
}

func (a *App) setLanguage(l i18n.Lang) {
	a.lang.Set(l)
	if a.langCell != nil {
		a.langCell.Set(l)
	}
	// The frame comes from the language cell, but the test hook that counts what
	// asked for one is fed by the old update hook: keep both fed rather than
	// making the switch depend on which one the window has.
	a.redraw()
}

// redraw asks for a frame from any goroutine.
//
// It goes through the framework's own queue — ui.Context.Post — which runs the
// write on the thread that draws the window. That is the only place a signal may
// be written off a goroutine (see docs/ui/data.md: views read signals on the
// main thread), and the queue is there in a test's window as well as a real one,
// so there is no path where this writes from the caller's goroutine.
func (a *App) redraw() {
	if c := a.ctx; c != nil {
		c.Post(a.redrawOnMain)
		return
	}
	// A window that has not drawn yet: there is no queue to hand the write to,
	// and the first frame is about to run on the main thread anyway.
	a.redrawOnMain()
}

// redrawOnMain is what redraw does once it is on the UI thread: the counter the
// body follows moves, so the next frame draws the new state.
func (a *App) redrawOnMain() {
	a.bump()
}

// Redraw asks for a frame; safe from any goroutine.
func (a *App) Redraw() { a.redraw() }

// Connect dials with the current parameters. It blocks, so callers run it on a
// goroutine of their own.
func (a *App) Connect() { a.connect() }

// View is the whole window.
func (a *App) View() {
	// The tree is built once; from then on v1 repaints what a cell says changed
	// and does not run this body again. A frame loop is what keeps the fields in
	// step with the cells their controls write: each frame ends with what the
	// operator typed already in the field the send reads.
	// The deferred copies run at the start of each frame, before the tree is
	// rebuilt: they close over the values the last build made, and running them
	// while those are still current is the whole point.
	a.drawFrame(func() {
		a.watchLayout()
		a.view()
	})
}

// drawFrame runs one drawing pass under the window's lock. Every read of the
// mutable state above happens inside one of these, which is why a pane helper
// never takes the lock itself: it is called from a frame, the only reader.
// drawFrame runs one drawing pass under the window's lock.
func (a *App) drawFrame(draw func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	draw()
}

// screen is which of the window's two surfaces is on show.
type screen uint8

const (
	// screenInstances is the list of endpoints (F12.1), the management screen:
	// rows, their state, and the actions on each. Cold start always lands here.
	screenInstances screen = iota
	// screenWorkspace is one instance's workspace: the rail, the ledger, the
	// panes the rest of this package draws.
	screenWorkspace
	// screenDataset is the dataset editor and screenAssets the library: two
	// screens for two questions, "what does this device have" and "which devices
	// do I have" (F13.1, F13.3).
	screenDataset
	screenAssets
)

// Workspace puts the window on the ledger surface. The window opens on the
// instance list, so a headless renderer — the screenshots tool — says which
// surface it wants instead of clicking its way there.
func (a *App) Workspace() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.screen.Set(screenWorkspace)
}

// SeedOpenInstance restores the remembered instance after the first frame:
// cold start always lands on the instance list, so reopening the last
// workspace is an explicit act here, never a side effect of focus, Show or
// a frame settling. See the cold-start invariant in New. It only moves the
// screen; the endpoint start rides the same explicit press as the list's
// own start action (openInstance), so this stays safe off the window thread.
func (a *App) SeedOpenInstance(id string) {
	if id == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	inst, err := a.instances.Get(id)
	if err != nil || a.openID.Peek() != "" || a.screen.Peek() != screenInstances {
		return
	}
	a.openID.Set(id)
	a.panel.Set(panelOverview)
	a.viewCellSync()
	a.screen.Set(screenWorkspace)
	a.sessionFor(inst)
}

// SelectView puts the workspace on one of its tabs by index. It is the
// screenshots tool's way in: the tool photographs every view, and clicking the
// strip would be a second path the tests would have to agree with.
func (a *App) SelectView(index int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if index >= 0 && index < len(viewTabs) {
		a.panel.Set(viewTabs[index].id)
		a.viewCellSync()
		a.viewCellSync()
		a.bump()
	}
}

// OpenSettings opens the settings window, and SelectSettingsTab chooses one of
// its five pages. Same reason: a headless renderer photographs each page, and a
// page it cannot reach is a page nobody looked at.
func (a *App) OpenSettings() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.openSettingsWindow()
}

func (a *App) SelectSettingsTab(index int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if index >= 0 && index < len(settingsPages) {
		a.setSettingsPage(settingsPages[index].page)
		a.bump()
	}
}

// Surface names a screen the window can be put on, for a headless renderer that
// wants a frame of it without clicking its way there. The names are the
// contract's screen boards, so a board with no name here is a screen the
// screenshots tool cannot reach — which is exactly the gap that let five
// designed screens ship unrendered.
type Surface string

const (
	SurfaceInstances Surface = "instances"
	SurfaceWorkspace Surface = "workspace"
	SurfaceDataset   Surface = "dataset"
	SurfaceAssets    Surface = "assets"
)

// Pane names a workspace panel, matching the contract's board names.
type Pane string

const (
	PaneLedger     Pane = "ledger"
	PaneCommands   Pane = "commands"
	PaneObjects    Pane = "objects"
	PaneFiles      Pane = "files"
	PaneSimulation Pane = "simulation"
	PaneBuilder    Pane = "builder"
	PaneRedundancy Pane = "redundancy"
	PaneDetail     Pane = "detail"
	// PaneSettings is the ledger panel's settings surface. The contract draws it
	// as its own board (`settings-*`), and the code reaches it through
	// panelConnect, so the name a board can ask for is `settings`, not `ledger`.
	PaneSettings Pane = "settings"
	// PaneLogs is the audit trail: drawn by the contract's notes boards, reached
	// in the app through the more menu.
	PaneLogs Pane = "logs"
)

// Show puts the window on a named surface and, for the workspace, a named pane.
// An unknown name is reported rather than silently ignored: a screenshot tool
// that quietly renders the default screen would fill the board list with
// pictures of the wrong things.
func (a *App) Show(surface string, pane string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch Surface(surface) {
	case SurfaceInstances:
		a.screen.Set(screenInstances)
	case SurfaceWorkspace:
		a.screen.Set(screenWorkspace)
	case SurfaceDataset:
		a.screen.Set(screenDataset)
	case SurfaceAssets:
		a.screen.Set(screenAssets)
	default:
		return fmt.Errorf("unknown surface %q", surface)
	}
	if pane == "" {
		return nil
	}
	if a.screen.Get() != screenWorkspace {
		return fmt.Errorf("pane %q needs surface %q, not %q", pane, SurfaceWorkspace, surface)
	}
	switch Pane(pane) {
	case PaneLedger, PaneSettings:
		// One panel, two names: the ledger surface and the settings surface it
		// draws are the same code path, and the contract names them separately.
		a.panel.Set(panelConnect)
		a.viewCellSync()
	case PaneLogs:
		a.panel.Set(panelLogs)
		a.viewCellSync()
	case PaneCommands:
		a.panel.Set(panelCommands)
		a.viewCellSync()
	case PaneObjects:
		a.panel.Set(panelObjects)
		a.viewCellSync()
	case PaneFiles:
		a.panel.Set(panelFiles)
		a.viewCellSync()
	case PaneSimulation:
		a.panel.Set(panelSimulation)
		a.viewCellSync()
	case PaneBuilder:
		a.panel.Set(panelBuilder)
		a.viewCellSync()
	case PaneRedundancy:
		a.panel.Set(panelRedundancy)
		a.viewCellSync()
	case PaneDetail:
		a.panel.Set(panelDetail)
		a.viewCellSync()
	default:
		return fmt.Errorf("unknown pane %q", pane)
	}
	return nil
}

// link is the session the panes talk to: the open instance's own, or the
// window's when no instance is open.
//
// The window's session predates the instance list and still backs the panes a
// test drives without creating anything. Once an instance is open, every call
// goes to that instance's session, so two masters in one window keep two links
// instead of fighting over one.
//
// Called with mu held.
func (a *App) link() *session.Session {
	// Peek, not Get: this is called from the dial's goroutine, and reading a
	// signal there walks the effect graph the frame is walking on its own thread.
	id := a.openID.Peek()
	if id == "" {
		return a.Sess
	}
	if s := a.lives[id]; s != nil {
		return s
	}
	return a.Sess
}

// sessionFor returns the session a master instance owns, creating it on first
// use. A station owns none: its answer to a master is the station's work, and a
// client link on it would be a second, invented endpoint.
func (a *App) sessionFor(inst *instance.Instance) *session.Session {
	if inst.Spec.Role != instance.Master {
		return nil
	}
	if s := a.lives[inst.ID]; s != nil {
		return s
	}
	s := session.New(a.Rows)
	s.SetParams(paramsForInstance(inst.Spec))
	s.SetReconnect(a.global.Reconnect, a.global.Backoff, a.global.ReplayInit)
	a.lives[inst.ID] = s
	return s
}

// replayRunning reports whether a replay holds the ledger. It reads the
// replay's signal (painter side), so a Disabled binding that asks is re-run
// when the replay starts or stops (S18.3).
func (a *App) replayRunning() bool { return a.replay.running() }

// closeSession drops the session of an instance that stopped or was removed, so
// a later start dials with the parameters the instance has then.
// stationOpen reports whether the open instance is a station. A station answers
// masters, so the strip offers no connect button for it.
//
// Called with mu held.
func (a *App) stationOpen() bool {
	if a.openID.Get() == "" {
		return false
	}
	inst, err := a.instances.Get(a.openID.Get())
	return err == nil && inst.Spec.Role == instance.Slave
}

// phaseState subscribes the caller to the interrogation snapshot: a Show
// condition, a pane key or a text binding that reads it re-runs when the
// phase moves, which is what makes the pending line appear on the frame
// after the click. Handlers that must not subscribe (a wait condition)
// Peek the signal directly; there is no non-subscribing production reader.
func (a *App) phaseState() phaseState {
	if a.phaseSeq == nil {
		return phaseState{}
	}
	return a.phaseSeq.Get()
}

// nextPhaseGen mints the generation for one interrogation run.
func (a *App) nextPhaseGen() uint64 {
	a.phaseGenMu.Lock()
	defer a.phaseGenMu.Unlock()
	a.phaseGen++
	return a.phaseGen
}

// currentPhaseGen is the newest minted generation, read under its lock.
func (a *App) currentPhaseGen() uint64 {
	a.phaseGenMu.Lock()
	defer a.phaseGenMu.Unlock()
	return a.phaseGen
}

// setPhaseOn publishes one interrogation snapshot on the captured window's
// queue: the recorder goroutine writes reached under its own lock, the signal
// follows on the frame's thread, so no reader ever races a write. With no
// window there is no queue: the snapshot is dropped rather than written
// off-thread, because the first frame has nothing to show for an answer
// nobody asked on screen yet.
//
// The ctx parameter is the capture, not the pre-1.0 view context: `go tool
// mygo migrate-ui` reads a *u.Context parameter as the old view context and
// takes it away, leaving u.Current() to run in the goroutine — which panics
// there (ui.Current: a goroutine takes the context before it starts). Keep the
// parameter; interrogateOn (view.go) and its caller in redundancy.go are the
// same shape.
func (a *App) setPhaseOn(ctx *u.Context, gen uint64, phase session.Phase, count int) {
	a.reachedMu.Lock()
	if a.reached == nil {
		a.reached = make(map[session.Phase]bool)
	}
	a.reached[phase] = true
	a.reachedMu.Unlock()
	if ctx == nil {
		return
	}
	ctx.Post(func() {
		// Generation guard: a late Post from an older run must not overwrite
		// a newer run's snapshot — including a hand-set snapshot a test
		// planted for the current run (gen 0 while a run is minted): queued
		// real Posts must not clobber it before the frame that asserts it.
		// A planted snapshot is identified by gen==0 sitting over a minted
		// generation; a real Post of the minted run then yields to it.
		if a.phaseSeq == nil {
			return
		}
		cur := a.phaseSeq.Peek()
		if cur.gen == 0 && cur.seen && a.currentPhaseGen() != 0 {
			return
		}
		if gen != 0 && gen < a.currentPhaseGen() {
			return
		}
		if cur.gen != 0 && gen < cur.gen {
			return
		}
		a.phaseSeq.Set(phaseState{phase: phase, count: count, seen: true, gen: gen})
	})
}

// reachedPhase reports whether the answer passed through a milestone.
func (a *App) reachedPhase(phase session.Phase) bool {
	a.reachedMu.Lock()
	defer a.reachedMu.Unlock()
	return a.reached[phase]
}

func (a *App) closeSession(id string) {
	if s := a.lives[id]; s != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = s.Disconnect(ctx)
		cancel()
		delete(a.lives, id)
	}
}

// paramsForInstance turns an instance's specification into the parameters its
// session dials with. It is the only place the two shapes meet: the wizard
// collects what the operator typed, the session wants what the protocol runs
// with.
func paramsForInstance(spec instance.Spec) session.Params {
	p := session.DefaultParams()
	if spec.Proto == instance.Proto101 {
		// A 101 line is the port and its framing, not an address: the session
		// opens the device and runs FT1.2 over it, and the link address belongs
		// to the link rather than to the socket (S10.4).
		p.Carrier = session.Carrier{
			Kind:  session.CarrierSerial,
			Proto: trace.Proto101,
			Serial: session.SerialSettings{
				Device:   spec.Device,
				Baud:     spec.Baud,
				DataBits: spec.DataBits,
				StopBits: spec.Stop,
				Parity:   session.LineParity(spec.Parity),
			},
			LinkAddr: uint16(spec.LinkAddr),
		}
		if spec.Balanced {
			// A balanced line has two initiators, so this end needs its own
			// address as well as the other's.
			p.Carrier.OwnAddr = uint16(spec.OA)
		}
		if spec.CA > 0 {
			p.CA = spec.CA
		}
		return p
	}
	p.Addr = spec.Host
	if spec.Port > 0 {
		p.Addr = net.JoinHostPort(spec.Host, strconv.Itoa(spec.Port))
	}
	if spec.CA > 0 {
		p.CA = spec.CA
	}
	return p
}

// bump tells the frame that the tree's shape changed: which screen, which pane,
// whether a dialog is up, which step. Called from the setters, never from a
// painter — a painter that bumps is a frame that never settles.
func (a *App) bump() {
	// A painter never changes the tree's shape: while the body is running, a
	// setter that reaches this is a painter writing state, and rebuilding the
	// body from inside itself is the loop the framework reports as effects
	// waking each other. The write still happened; the shape it implies lands on
	// the next bump from a handler.
	if a.rev == nil {
		return
	}
	// rendering is written by the frame and read here, and a redraw can come
	// from a goroutine an operation started: they share one small lock of their
	// own rather than the window's, which a caller of bump may already hold.
	a.drawMu.Lock()
	busy := a.rendering
	a.drawMu.Unlock()
	if busy {
		return
	}
	a.rev.Update(func(n int) int { return n + 1 })
}

func (a *App) view() {
	// The body runs once, as v1 requires; what changes after that is bound to
	// signals. The screen and the pane are cells, and viewBody names each screen
	// with Show, so a change to either draws the other screen on the next frame.
	if a.rev == nil {
		a.rev = u.NewSignal(0)
	}
	// The window's own context, kept for the goroutines that ask for a frame.
	if c := u.Current(); c != nil {
		a.ctx = c
	}
	if a.cellLoop == nil {
		// The loop lives in the view, where the framework puts it: a pane shows
		// state the window does not own as signals, and the counter it moves is
		// what makes the next frame draw that state again.
		// The loop belongs to this view: when the window is torn down — a test's
		// tester goes away, the app closes — it stops, and does not keep writing
		// this window's counter from the next one's frames.
		loop := u.OnFrame(func(u.Frame) bool {
			a.flushCells()
			// 已发送 returns to 发送 on a timer (S14.16), and the panes are no
			// longer remade per frame, so the frame loop is where that timer
			// runs now: the state flip has to ask for the redraw itself.
			if before := a.cmd.sendState; before == sendDone {
				a.settleSend(time.Now())
				if a.cmd.sendState != before {
					a.bump()
				}
			}
			// The table's choice is a signal the frame writes; the field the rest
			// of the window reads follows it here, on a frame, because the table
			// is not rebuilt when the choice moves — a table rebuilt per frame
			// could not keep the focus its keys need.
			// The table's choice reaches the window here; the window's choice
			// reaches the table when it is written by a handler (which sets both),
			// so only the cell's own movement is copied across.
			if a.selSig != nil {
				if v := a.selSig.Peek(); v != a.selSeen {
					a.selSeen, a.selSeq = v, v
				}
			}
			a.tick.Update(func(n int) int { return n + 1 })
			// The view switch follows the pane, not a signal of its own: a
			// pane moved by anything but a segment press (the 更多 menu, a row
			// opening its view, a screen change) is brought to the switch
			// here, on the frame, where a write is the frame's own and not a
			// painter's. The pane is the truth; the cell is only what the
			// segmented control reads.
			a.viewCellSync()
			return true
		})
		a.cellLoop = loop
		u.OnCleanup(func() {
			loop.Stop()
			a.cellLoop = nil
		})
	}
	if a.screenIndex == nil {
		// TabPanels takes a signal of the chosen index; what moves it is written
		// by the frame loop and by the screen setter, never read. The index is the
		// screen — the enum's order is TabPanels' order — and a pane or a frame
		// changes the value in place so the same screen is redrawn.
		a.screenIndex = u.NewSignal(int(screenInstances))
		// The index is the screen, and it is kept in step with the field.
		u.Watch(func() screen { return a.screen.Get() }, func(v, prev screen) {
			if v != prev {
				a.screenIndex.Set(int(v))
			}
		})
		// The window-lifetime watches live here, made once with the screen
		// mirror: the system-dark mirror and the settings-dismiss cancel must
		// not be (re)made inside a per-frame branch that may never re-run.
		u.Watch(func() bool { return u.Current().Theme().Dark }, func(v, _ bool) {
			if a.Dark != nil && a.themeMode() == "system" {
				a.Dark.Set(v)
			}
		})
		settingsCell := a.settingsOpenCell()
		u.Watch(func() bool { return settingsCell.Get() }, func(open, _ bool) {
			if !open {
				a.cancelSettingsWindow()
			}
		})
	}
	// Two things in the tree are global rather than per-pane: the language every
	// label is made in, and the theme every style is written with. Changing
	// either remakes the tree, which is what the key is for — a real dependency,
	// not a counter anything has to bump.
	u.DynamicOn(func() string {
		dark := false
		if a.Dark != nil {
			dark = a.Dark.Get()
		}
		// rev is read so a handler's bump remakes the body: panes keyed only on
		// the frame counter remake at most every other frame, which is too
		// late for a press that must show its consequence immediately.
		rev := 0
		if a.rev != nil {
			rev = a.rev.Get()
		}
		return string(a.lang.Get()) + "/" + fmt.Sprint(dark) + "/" + fmt.Sprint(rev) + "/" + fmt.Sprint(a.panel.Get())
	}, func(string) {
		a.viewBody()
	})
}

func (a *App) viewBody() {
	// 已发送 goes back to 发送 on a timer, and the timer has to run without a
	// pointer: settling here means the button returns 1.2s after the answer
	// even if the operator walks away (S14.16).
	if a.cmd.sendState == sendDone {
		a.settleSend(time.Now())
	}
	// One DynamicOn over the whole window, keyed on the three things that decide
	// what it shows: the screen, the pane, and a frame counter. The panes hold
	// state the window does not own as signals — a session's state, the points a
	// station answered, the ledger as it fills — so the counter is how a frame
	// redraws them, which is what v1 asks an app to do when its data is not a
	// signal. The body writes nothing: a write here is the effect waking itself.
	// TabPanels is the framework's own name for "structure that follows a
	// signal": it remakes a branch with its body untracked, so a pane's own reads
	// cannot make the switch that chose it run again. The key folds the screen
	// and the frame counter into one index, which is how a pane whose data is not
	// a signal is redrawn.
	// The screen and the pane are signals, and each screen names itself with a
	// Show: a change to either draws the other screen on the next frame. The tree
	// is NOT remade on a frame counter — that would rebuild every input on every
	// frame, and an input that is replaced cannot keep its focus or its text.
	a.viewScreens()
}

// viewScreens draws the screen the window is on.
// applyWindowTheme is the one place the framework theme is chosen, called
// from viewScreens before any screen draws: an explicit choice is a single
// SetTheme, System registers both and mirrors the OS into Dark. The settings
// child window's content takes the same source from applySettingsTheme —
// one rule, both windows (F9.6).
func (a *App) applyWindowTheme() {
	// The committed mode is the only truth: the settings draft never previews,
	// so there is no open-window case to special-case here.
	if a.themeMode() == "system" {
		u.Current().SetThemes(theme(false), theme(true))
	} else {
		u.Current().SetTheme(theme(a.Dark.Peek()))
	}
}

func (a *App) viewScreens() {
	// TabPanels, the framework's own "structure that follows a signal": it
	// remakes a branch with the body untracked, so a pane's own reads cannot make
	// the choice that made it run again. The index is the screen; the memo behind
	// it also reads the pane and the counter, so a pane whose data is not a
	// signal is redrawn when the counter moves.
	p := paletteFor(a.Dark.Peek())
	a.applyWindowTheme()
	u.Show(func() bool { return a.screen.Get() == screenInstances }, func() {
		a.instancesView()
	})
	u.Show(func() bool { return a.screen.Get() == screenWorkspace }, func() {
		a.workspace()
	})
	u.Show(func() bool { return a.screen.Get() == screenDataset }, func() {
		a.datasetScreen()
	})
	u.Show(func() bool { return a.screen.Get() == screenAssets }, func() {
		a.assetsScreen()
	})
	// The delete confirmation is drawn last on every screen: it is modal, and
	// a dialog that only appears on one screen is a dialog that cannot be used
	// where the row actually is (S14.6).
	//
	// Inside a Dynamic because the dialog appears after the tree was built: the
	// body reads the cell that asks for it, and reading it is what subscribes.
	u.Dynamic(func() { a.deleteDialog(p) })
	u.Dynamic(func() { a.clearDialog(p) })
	// The settings window likewise: global, so the gear in any screen's
	// topbar reaches it (instancesView draws its own gear too).
	u.Dynamic(func() { a.settingsWindow(p) })
	// The wizard is opened from the sidebar's plus on every workspace screen,
	// so it is mounted globally for the same reason the delete confirmation is:
	// a dialog that only exists on one screen is a dialog that cannot be used
	// where the control actually is.
	u.Dynamic(func() { a.wizardDialog(p, a.language()) })
}

// workspace is the ledger screen the canvas draws: the connection strip, the
// rail, the frame list with its inspector, and the status bar.
func (a *App) workspace() {
	p := paletteFor(a.Dark.Peek())
	// Alma's shape: one sidebar down the whole left edge, holding the lights, the
	// instances and the panes; the topbar then starts where it ends instead of
	// running under it. A sidebar that stopped below a full-width topbar left the
	// window with two top-left corners, and the second one held the brand.
	paneFill(s.Grow(1), s.Basis(0),
		s.Width(s.Percent(100))).Children(func() {
		// One shell for every screen: the sidebar, its drag edge and the
		// content column (see shell.go).
		a.shell(p, func() {
			paneFill(s.Grow(1), s.Basis(0),
				// A flex item's automatic minimum is its content's width, so a
				// column without MinWidth(0) cannot be narrower than its longest
				// row — and the row overflowed the window instead of shrinking.
				s.MinWidth(0), s.MinHeight(0)).Children(func() {
				// The chrome is made once: a toolbar rebuilt every frame is a
				// segment that cannot keep the press that chose it.
				a.topbar(p)
				a.strip(p)
				u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
					s.Width(s.Percent(100))).Children(func() {
					// Only the pane is remade: the chrome above is made once, so
					// a toolbar segment and a pane button both keep the press
					// that chose them.
					u.DynamicOn(a.paneBodyKey, func(key string) {
						switch a.panel.Peek() {
						case panelConnect:
							// 连接参数（F1.4）不再是全局设置页：它属于实例。
							// 设置窗口接管了 F9.6 的全局项，这里画实例的连接档案。
							a.overviewPanel(p)
						case panelOverview:
							// 概览视图（骨架 §3）：只读档案卡 + 「修改」入口。
							// 档案卡与实例设置抽屉是同一组字段，抽屉只是可编辑版本。
							a.overviewPanel(p)
						case panelLogs:
							a.logsPanel(p)
						case panelObjects:
							a.objectsPanel(p)
						case panelCommands:
							a.commandsPanel(p)
						case panelBuilder:
							a.BuilderPane(p)
						case panelDetail:
							a.detailPanel(p)
						case panelRedundancy:
							a.redundancyPanel(p)
						case panelSimulation:
							a.simulationPanel(p)
						case panelFiles:
							a.filesPanel(p)
						case panelLedger:
							a.ledgerPanel(p)
						default:
							a.ledgerPanel(p)
						}
					})
				})
			})
		})
		a.status(p)
		a.advancedFilterDialog(p, a.language())
		// 设置是独立窗口（骨架 §1）：画在整帧之上，盖住主框架。
		// The clock drawer is a sheet on the same layer: the toolbar opens it,
		// and it holds the C_CS_NA_1 write and read of the open link (S20).
		a.clockDrawer(p)
	})
}

// narrowInspectorCards is the narrow strip's vertical card column: frame
// content, field parse, command results and selected-object actions in order.
func (a *App) narrowInspectorCards(p palette, rows []ledger.Row) {
	row, _, ok := a.pickRow(rows)
	panelColumn(p, s.Width(s.Percent(100))).Children(func() {
		if !ok {
			u.Column().Style(s.Padding(14, 14), s.Gap(4)).Children(func() {
				u.Text(i18n.T(a.language(), i18n.EmptyLedger)).Style(
					s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
			})
			return
		}
		a.inspectorFrame(p, row)
		a.inspectorResults(p)
		a.inspectorSession(p, rows)
		a.inspectorActions(p, row)
	})
}

// ledgerPanel is the 报文 view: the filter bar, the frame list and the
// inspector beside it. It was the switch's default arm; it has its own case
// now so every panel in the enum is wired — an enum entry without a case is a
// tab that opens onto nothing.
// narrowInspectorStrip is the <1280 form of the inspector: one collapsed
// line, expanding to the same inspector content below the table.
func (a *App) narrowInspectorStrip(p palette, rows []ledger.Row) {
	l := a.language()
	if a.inspectorOpen == nil {
		a.inspectorOpen = u.NewSignal(false)
	}
	panelColumn(p, s.Width(s.Percent(100)), s.NoShrink(true),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		paneHeadRow(s.Padding(0, 12), s.Align(s.Center), s.Gap(8)).Children(func() {
			row, _, ok := a.pickRow(rows)
			_ = row
			_ = ok
			u.Text(i18n.T(l, i18n.InspectorSelected)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Row().Style(s.Grow(1), s.Basis(0))
			arrow := "▸"
			if a.inspectorOpen.Peek() {
				arrow = "▾"
			}
			b := foldBtn(arrow)
			b.OnClick(func() {
				a.inspectorOpen.Set(!a.inspectorOpen.Peek())
				a.bump()
			})
		})
		u.Show(func() bool { return a.inspectorOpen.Get() }, func() {
			// N4=A: expanded is one vertical card column capped at 40% of the
			// window height with vertical scroll only — never a sideways box.
			// The Show already re-runs on resize, so this size is this frame's.
			size := u.Untrack(func() u.Size { return u.Current().Size().Get() })
			h := size.Height * 0.4
			scrollArea(h, s.Width(s.Percent(100))).Children(func() {
				a.narrowInspectorCards(p, rows)
			})
		})
	})
}

func (a *App) ledgerPanel(p palette) {
	// One snapshot for the table and the inspector: a full copy of the ring
	// twice a frame is what a 50k-row ledger cannot afford.
	rows := a.viewRows()
	u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.Width(s.Percent(100))).Children(func() {
			paneFill(s.Grow(1), s.Basis(0),
				s.MinHeight(0)).Children(func() {
				// The bar and the milestone line follow the frame counter: they are a
				// few controls, and their words move on their own. The table below is
				// remade only when its frames change, because a table rebuilt per
				// frame cannot keep the focus its keys need.
				u.DynamicOn(func() int { return a.tick.Get() }, func(int) {
					a.interrogateLine(p, a.language())
					a.filterbar(p)
				})
				u.Box().TrackScroll(a.ledgerScroll).Style(
					s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)), s.Overflow(s.ScrollX),
				).Children(func() {
					a.telegrams(p, rows)
				})
			})
			// Below 1280 the inspector's 388 would leave the table no floor to
			// scroll on, so it moves to the bottom strip below (骨架 §4) instead
			// of being squeezed beside the table.
			u.Show(func() bool { return u.Current().Size().Get().Width >= 1280 }, func() {
				a.inspector(p, rows)
			})
		})
		// Narrow strip: collapsed one line; expanded shows the same inspector
		// content (same rows snapshot) capped at 40% of the window height.
		u.Show(func() bool { return u.Current().Size().Get().Width < 1280 }, func() {
			a.narrowInspectorStrip(p, rows)
		})
	})
}

func (a *App) topbar(p palette) {
	l := a.language()
	topbarBand(p,
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(16), s.Align(s.Center)).DragWindow().Children(func() {
		// The canvas's headrow: the breadcrumb on the left, three icon buttons on
		// the right. Nothing else — the connection's state and its own actions
		// live in the toolbar below, which is what B owns.
		a.breadcrumb(p, l)
		// The spacer gives up its room first (MinWidth 0): at the 1080 minimum
		// the breadcrumb + three buttons still fit because the gap collapses
		// before any button does. Help must never silently disappear (B-5);
		// there is no width at which this row hides it — all three buttons
		// are NoShrink and the spacer is the only flexing element.
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		// App.Theme (S31.1) reads the mode the button just committed: the
		// value is a binding, so a press moves it without a rebuild.
		a.iconButton(p, iconTheme, themeLabel(a.Dark.Peek(), l), ObsAppTheme, func() {
			a.toggleTheme()
		}).Value(func() string { return a.themeMode() })
		// 骨架 §2: A topbar owns app.help. It says the manual is not
		// written yet rather than opening nothing: a button that does
		// nothing is worse than one that says so.
		//
		// 骨架 §2: help is visible at every width; the topbar row flexes the
		// breadcrumb spacer before it ever crowds the four icon buttons out.
		a.iconButton(p, iconHelp, i18n.T(l, i18n.ActionHelp), ObsAppHelp, func() {
			a.notice = i18n.T(a.language(), i18n.HelpPending)
			// The status bar that draws the notice was built before this press.
			a.bump()
		})
		a.iconButton(p, iconSettings, i18n.T(l, i18n.ActionSettings), ObsAppSettings, func() {
			a.openSettingsWindow()
		})
	})
}

// breadcrumb is the canvas's .crumb: the instance, a separator, the connection it
// is showing. It replaces the 实例 back button the window used to carry — the
// list is one click away in the sidebar, and the board spends this line saying
// where the operator is instead of how to leave.
func (a *App) breadcrumb(p palette, l i18n.Lang) {
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		return
	}
	u.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(func() {
		// The instance's name is the way back to the list: the board makes it a
		// link, and a link that goes nowhere is worse than a button. Padded to a
		// 20px target: the name is 13px tall on its own, and a target smaller than
		// the shell test's floor is one a pointer misses.
		//
		// ObsWorkspaceTopbar (S13.1) is this bar's own presence, and it rides the
		// tooltip: labelling the text would print the observable's name on screen.
		// The ink is stated: a bare button over the bar's own background draws its
		// label in the button ink, which on this surface is the ground's colour
		// and reads as nothing.
		b := crumbBtn(p, inst.Spec.Name, s.NoShrink(true),
			s.Padding(4, 2), s.MinHeight(20))
		b.Tooltip(observableText(l, ObsWorkspaceTopbar))
		// The id rides the description as well as the tooltip: a step looks
		// the return control up by its id, not by the words it draws.
		b.Description(ObsWorkspaceTopbar)
		b.OnClick(func() { a.screen.Set(screenInstances) })
		u.Text("/").Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		// A function value: the tail follows the chosen connection (S14.3),
		// which is a signal the chrome above does not rebuild on.
		//
		// App.Breadcrumb.Tail (S31.4) is this segment: the step reads the words
		// it says, so the id rides the description and the text stays the text.
		u.Text(func() string { return a.breadcrumbTail(l, inst) }).Style(
			s.FontSize(typeLabel), s.TextColor(p.Text)).
			Description(ObsAppBreadcrumbTail)
	})
}

// instanceSummary is the status bar's reading of the open instance: the name, the
// protocol and the endpoint, as the canvas draws it ("RTU-2 · 104 从站 · 2404").
// A 101 row has no port: its endpoint is the device node.
func instanceSummary(l i18n.Lang, inst *instance.Instance) string {
	proto := "104"
	where := fmt.Sprint(inst.Spec.Port)
	if inst.Spec.Proto == instance.Proto101 {
		proto = "101"
		where = inst.Spec.Device
	}
	role := i18n.T(l, i18n.InstancesRoleMaster)
	if inst.Spec.Role == instance.Slave {
		role = i18n.T(l, i18n.InstancesRoleSlave)
	}
	return fmt.Sprintf("%s · %s %s · %s", inst.Spec.Name, proto, role, where)
}

// breadcrumbTail is what the breadcrumb says after the instance: the connection
// the window is on. A station shows its chosen master (S14.3), defaulting to
// the first; a client shows its own link's pane.
func (a *App) breadcrumbTail(l i18n.Lang, inst *instance.Instance) string {
	if inst.Spec.Role == instance.Slave {
		return i18n.Tf(l, i18n.SidebarMasterRow, a.connSelected(inst.ID)+1)
	}
	return i18n.T(l, i18n.PaneInstances)
}

// brand is the canvas mark: a 22px square with the initials and the product
// name beside it.
// titleBarLeft is the room the traffic lights take on the left of a hidden title
// bar, so a topbar drawn under them starts where they end.
//
// The floor is macOS's own: AppKit places the three lights at x=9, 32 and 55,
// 14 wide, so they end at 69. MyGo reports the same frame, but on the first pass
// they have not been laid out and it reports zero — and a topbar that trusts that
// zero puts its brand mark under the close button for good.
func titleBarLeft(bar u.TitleBar) float32 {
	if bar.Left > 69 {
		return bar.Left
	}
	return 69
}

func (a *App) brand(p palette) {
	u.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		brandMark(p).Children(func() {
			u.Text("is").Style(s.FontSize(11), s.FontWeight(s.Bold),
				s.TextColor(p.OnAccent))
		})
		u.Text("iecscope").Style(s.FontSize(typeBody), s.FontWeight(s.Bold),
			s.TextColor(p.Text))
	})
}

// connectionChip is the canvas's status pill: a dot and the state, in the
// container pair that belongs to it. The state is a function, not a value: a
// session's state is not a signal, so the pill reads it through the frame
// counter and follows it without the bar being rebuilt.
func (a *App) connectionChip(p palette, state func() session.State) {
	l := a.language()
	u.DynamicOn(func() session.State { return state() }, func(st session.State) {
		ink, bg := p.TextMuted, p.Sunken
		switch st {
		case session.Ready:
			ink, bg = p.OkInk, p.OkBG
		case session.Degraded:
			ink, bg = p.WarnInk, p.WarnBG
		case session.Closed:
			ink, bg = p.ErrInk, p.ErrBG
		}
		pill(stateLabel(l, st), pillStyle{
			Ink: ink, BG: bg, Height: 22, PadX: 9, Radius: 999,
			Font: typeLabel, Dot: true, Bold: true,
			Tooltip: observableText(l, ObsConnectionBarState),
			Desc:    []string{ObsConnectionBarState},
		})
	})
}

// iconButton is the canvas's 30px topbar control. Label names it for assistive
// technology and Tooltip says the same thing on hover. id is the flow's own name
// for the control (S31's three entries) — it goes on the description rather than
// the label, so nothing draws an id on screen. The element comes back so a
// caller can give it the state the step reads (App.Theme's light/dark).
func (a *App) iconButton(p palette, icon *u.SVG, name, id string, fn func()) u.Element {
	b := toolbarButton(p, icon, name)
	if id != "" {
		b = b.Description(id)
	}
	b.OnClick(fn)
	return b
}

// moreMenu holds the screens the canvas does not draw yet: builder, redundancy
// and the agent log. They stay reachable without putting four icons on a rail
// the canvas gives five.
func (a *App) moreMenu(p palette) {
	l := a.language()
	// MenuBase rather than PopoverMenuButton: the latter wraps the element it is
	// given, and the wrapper is what the toolbar squeezes to six pixels when the
	// bar runs out of room. Here the trigger is the button, styled by the same
	// helper as its neighbours, so its width is the width it asks for.
	parts := u.MenuBase(a.moreOpenCell())
	toolbarTrigger(p, parts.Trigger, iconMore)
	// Toolbar.More (S31.7) is this trigger: the step asks whether its menu is
	// open, and the id rides the description beside the word it draws.
	parts.Trigger.Label(i18n.T(l, i18n.ActionMore)).
		Tooltip(i18n.T(l, i18n.ActionMore)).
		Description(ObsToolbarMore)
	parts.Popup(func(panel u.Element) {
		panel.Style(menuPanelStyle(p)...)
		// Each entry clears the switch: these panes have no segment, and a
		// switch left highlighting 命令 while 构造器 is on screen says the window
		// is somewhere it is not. All three go through menuItemOf, the one
		// geometry helper — the inline padding-only styles were the
		// empty-frame topbar menu the operator reported (A).
		menuItemOf(p, parts, i18n.T(l, i18n.PaneBuilder), false, func() {
			a.panel.Set(panelBuilder)
			a.viewCellSync()
		})
		menuItemOf(p, parts, i18n.T(l, i18n.PaneRedundancy), false, func() {
			a.panel.Set(panelRedundancy)
			a.viewCellSync()
		})
		menuItemOf(p, parts, i18n.T(l, i18n.PaneLogs), false, func() {
			a.panel.Set(panelLogs)
			a.viewCellSync()
			a.loadAudit()
		})
	})
}

// moreOpenCell is the more menu's own open state: made with the window, so the
// pane rebuilds that follow a frame do not lose which menu is showing.
func (a *App) moreOpenCell() *u.Signal[bool] {
	if a.moreOpen == nil {
		a.moreOpen = u.NewSignal(false)
	}
	return a.moreOpen
}

// viewSwitch is the toolbar's view switch: the canvas's .seg-wrap with one
// .seg per view, the chosen one on the panel background and in bolder ink.
// It is a segmented control, not five loose buttons, so the track carries the
// group and the selection reads as one of five rather than five unrelated
// actions.
func (a *App) viewSwitch(p palette, l i18n.Lang) {
	labels := a.viewTabs_(l)
	// The switch reads the pane it stands for, rather than keeping a second
	// answer to the same question. It used to hold a cell of its own, kept in
	// step by viewCellSync at every place that set the pane — and the places that
	// forgot (the 更多 menu's three panes) left the highlight on a view that was
	// no longer showing. One source, no step to forget.
	//
	// A choice sets the pane; the pane is what the segments draw from.
	a.segmentedSignal(p, a.viewChoice(), i18n.T(l, i18n.PaneOverview), labels...).
		Label(observableText(l, ObsViewSegmentSelected))
}

// viewChoice is the switch's value: the pane's slot, or -1 for a pane with no
// segment. A press writes the pane, which is the only state there is.
func (a *App) viewChoice() *u.Signal[int] {
	if a.viewSwitchCell == nil {
		a.viewSwitchCell = u.NewSignal(a.viewIndex())
		// Watch-less by design (see segCell): a watch made here belongs to the
		// builder effect and may never fire for a press the remake already
		// consumed. The segmented control's OnChange (parts.go) calls
		// applyViewChoice directly on the press instead.
	}
	return a.viewSwitchCell
}

// applyViewChoice is the segment press: switch cell -> pane, in the handler.
func (a *App) applyViewChoice(v int) {
	if v < 0 || v >= len(viewTabs) {
		return
	}
	a.panelMovedBy = viewPaneSwitch
	a.panel.Set(viewTabs[v].id)
	a.bump()
}

// viewCellSync brings the switch's cell in line with the pane when something
// other than the switch moved it: a row opening its own view, a screen change.
func (a *App) viewCellSync() {
	if a.viewSwitchCell == nil {
		return
	}
	// The pane is the truth: bring the switch's cell to whatever the pane now
	// is, including -1 for a pane with no segment (the 更多 menu's panes), so
	// the switch shows nothing chosen rather than a stale choice.
	if idx := a.viewIndex(); idx != a.viewSwitchCell.Peek() {
		a.viewSwitchCell.Set(idx)
	}
}

// viewCell is the view switch's choice, made once with the window along with the
// watch that turns it into the open pane.
// paneMover names what moved the open pane last.
type paneMover int

const (
	viewPaneNone paneMover = iota
	viewPaneSwitch
)

func (a *App) strip(p palette) {
	l := a.language()
	// The strip reads the session the workspace is on (link), not the window's
	// own: with an instance open, the endpoint, the state and the totals belong
	// to that instance. Every value below is a binding over the frame counter —
	// a session is not a signal, and a text built here would keep whatever the
	// link said when the window opened.
	stripBand(p,
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 14), s.Gap(14), s.Align(s.Center)).Children(func() {
		// The toolbar's left half is the view switch (skeleton §2: B toolbar
		// owns view.switch). Five segments, always all five: a view that only
		// appears in a menu is the "five panels collapsed into one ≡" failure.
		a.viewSwitch(p, l)
		// 更多 sits beside the switch, not in the topbar: the board puts it here
		// (.toolbar > .seg-wrap + .more), and it opens the panes that have no
		// segment of their own.
		a.moreMenu(p)
		// The parameters are not in this bar. The canvas draws them in the status
		// bar (Workspace-A: footer.status carries CA · K · W · T0), and the toolbar
		// carries only the switch and the connection's own four actions. Having
		// them in both places was two answers to one question.
		// The spacer gives up its room first: it is the only element in the bar
		// with nothing to show, and without a floor of its own the row squeezed
		// the buttons at the end instead of the gap before them.
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		// ActionInterrogate.Hint (S2.3): the wait is stated where the button
		// that caused it is, so the operator sees the request went out.
		// A text binding over the subscribed snapshot, not a Show branch:
		// Show only rebuilds when its bool flips, and waiting=true survives
		// the Sent→Confirmed→Done walk, so the hint would freeze on whichever
		// phase built the branch first. The binding re-reads on every phase
		// write; an unseen or finished answer draws no text.
		u.Text(func() string {
			st := a.phaseState()
			if !st.seen || st.phase == session.PhaseDone {
				return ""
			}
			return observableText(l, ObsActionInterrogateHint)
		}).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))
		// The spacer gives up its room first: it is the only element in the bar
		// with nothing to show, and without a floor of its own the row squeezed
		// the buttons at the end instead of the gap before them.
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		// S14.14: below overflowAt the four actions do not fit beside the
		// parameters, so they move into one button. Two Shows rather than one
		// Dynamic: a Dynamic's children are laid out without the parent row's
		// constraints, and the buttons inside it were squeezed to five pixels.
		//
		// Each Show wraps a DynamicOn over the state the four actions draw,
		// because the last action in the set is 连接 or 断开 depending on the
		// session — and a Show only re-runs when its condition flips. Reading
		// the state inside a Show that never flips meant the button kept
		// whatever the link said when the bar was first built: a session that
		// came up afterwards left 连接 on screen and 断开 nowhere.
		//
		// The key is that state, NOT the frame counter: a strip remade every
		// frame replaces the node a press landed on before the press is
		// released, and the engine drops a click whose node went (mygo
		// pointerUp: flagRemoved). That is what swallowed the 连接 click on the
		// real machine — AX focus on the button, OnClick never run — while the
		// neighbours in the same row (the switch, 更多, the rail) kept their
		// presses because nothing remade them. Same cause as the Commands
		// pane's fold button (cmdPaneKey).
		u.Show(func() bool { return u.Current().Size().Get().Width >= overflowAt }, func() {
			u.DynamicOn(a.stripActionsKey, func(string) {
				a.stripActions(p, l)
			})
		})
		u.Show(func() bool { return u.Current().Size().Get().Width < overflowAt }, func() {
			u.DynamicOn(a.stripOverflowKey, func(string) {
				a.stripOverflow(p, l)
			})
		})
	})
}

// stripActionsKey is what the toolbar's action half is remade on: the state
// those four buttons draw, and NOT the frame counter. A strip remade every
// frame replaces the node a press landed on before the press is released, and
// the engine drops a click whose node went (mygo pointerUp: flagRemoved) —
// which is what ate the 连接 press while the rail, the switch and 更多 in the
// same row answered. cmdPaneKey is the same fix for the other half of the
// window.
//
// The field list is what stripActions and the buttons it builds actually read:
//
//   - stationOpen: a station answers masters, so the slot holds a disabled 连接
//     with the reason beside it instead of a live button — a different tree.
//   - the link's state: 连接 or 断开, and the state the connect press closes
//     over (a press on a link that is already Connecting is refused). A button
//     built while the link was down keeps that captured state until the strip
//     is remade, so the state is part of the key and not only the label.
//   - recOn / recDone: the record toggle's label — 记录, 停止记录 (n), or what
//     stopping wrote — and its description, which only the last of the three
//     carries.
//
// busy and the interrogation's phase are read too, but in bindings (a
// Disabled func and a Text body), which re-read every frame without remaking
// the node a press is on: putting them in the key would remake the strip on
// every phase write for a change a binding already shows. commandChosen is not
// read by anything here and so is not in the key.
func (a *App) stripActionsKey() string {
	// Read so the key is recomputed every frame, as cmdPaneKey does: the
	// link's state and the recording's are plain fields, not signals, and only
	// a re-read sees them move. The string decides the remake, so the strip is
	// rebuilt only when what it draws changed.
	_ = a.tick.Get()
	st, _ := a.link().State()
	return fmt.Sprint(a.stationOpen(), "/", st, "/", a.rec != nil, "/", a.recDone)
}

// stripOverflowKey is what the overflow half is remade on. Its own tree is
// static — one anchor and four menu items whose labels never move, and whose
// handlers read the link when a press lands rather than when the menu was
// built — so the key holds the row's state rather than the anchor's: the same
// fields as stripActionsKey, so a state that remakes one half remakes the
// other. What it must not hold is the frame counter: a menu rebuilt under a
// press loses the press the same way the 连接 button did.
func (a *App) stripOverflowKey() string {
	_ = a.tick.Get()
	st, _ := a.link().State()
	return fmt.Sprint(a.stationOpen(), "/", st, "/", a.rec != nil, "/", a.recDone)
}

// stripActions is the toolbar's right half at full width.
//
// It asks the link for its state on every build rather than once, because the
// trailing action is 连接 or 断开 depending on it: a session that came up after
// the bar was drawn left the button saying 连接 forever, and 断开 never appeared
// at all. The bar is built inside the live half of the frame (see strip), so
// reading the state here is enough — the wrapper is what makes it rebuild.
func (a *App) stripActions(p palette, l i18n.Lang) {
	state, _ := a.link().State()
	a.interrogateAction(p, l, state)
	a.clockAction(l)
	a.recordAction(p, l)
	a.stripConnect(p, l, state)
}

// clockAction is the toolbar's clock button. It opens the drawer rather than
// starting an exchange: the drawer is where the write, the read and the two
// result lines live, and one press should not do two jobs.
func (a *App) clockAction(l i18n.Lang) {
	b := btn(i18n.T(l, i18n.ActionClockSync)).Style(s.NoShrink(true))
	b.OnClick(func() { a.openClock() })
}

// stripOverflow is the same four behind one button. It is a popover, not a
// menu of views: the views stay in the switch, and a view that moved in here
// would be the "five panels collapsed into one" failure the switch exists to
// prevent.
func (a *App) stripOverflow(p palette, l i18n.Lang) {
	// The anchor is the toolbar's own button, built by the shared helper so it
	// matches the other three.
	anchor := toolbarButton(p, iconMore, i18n.T(l, i18n.ActionMoreActions))
	// The contract's id goes on the tooltip: a Label would replace the icon with
	// the id's own text, and a button drawn as a word is a button whose width
	// follows the word.
	anchor.Tooltip(observableText(l, ObsToolbarOverflow))
	// The anchor keeps its own width: PopoverMenuButton wraps the button it is
	// given, and a wrapper with no floor is squeezed to the glyph when the bar
	// runs out of room — a 6px press target an operator cannot hit.
	anchor.Style(s.MinWidth(30), s.Width(30), s.NoShrink(true))
	// Each item reads the session when it is pressed, not when the menu was
	// built: a popover stays open across a dial, and a captured state would make
	// 断开 call 连接's branch on a link that is already up.
	anchor.PopoverMenuButton(func(m *u.Menu) {
		m.Item(i18n.T(l, i18n.ActionInterrogate)).OnClick(func() {
			st, _ := a.link().State()
			a.interrogateAction(p, l, st)
		})
		m.Item(i18n.T(l, i18n.ActionClockSync)).OnClick(func() {
			a.openClock()
		})
		m.Item(i18n.T(l, i18n.ActionRecord)).OnClick(func() { a.recordAction(p, l) })
		m.Item(i18n.T(l, i18n.ActionDisconnect)).OnClick(func() {
			st, _ := a.link().State()
			a.stripConnect(p, l, st)
		})
	})
}

// stripConnect is the bar's trailing action: 断开 on a live link, 连接
// otherwise, and a note for a station that has nothing to dial.
func (a *App) stripConnect(p palette, l i18n.Lang, state session.State) {
	if a.stationOpen() {
		// A station answers masters; there is nothing for this window to dial.
		// The bar draws the action the slot always holds, disabled, with the
		// reason beside it: removing the button made the three before it move,
		// and the operator then pressed the neighbour of the one they meant.
		// (Workspace-A was corrected to draw exactly this, 2026-12-08.)
		b := btn(i18n.T(l, i18n.ActionConnect)).Style(s.NoShrink(true))
		b.Disabled(true)
		u.Text(i18n.T(l, i18n.NoticeStationNoLink)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
	} else if state == session.Ready || state == session.Degraded {
		// A live link offers 断开. Connecting is not live yet: the canvas keeps
		// 连接 on the bar and disables it, so the click that started the dial
		// has an answer on screen (S2.1) instead of a button that vanished
		// before the link was up.
		a.dangerAction(p, i18n.T(l, i18n.ActionDisconnect), a.disconnect)
	} else {
		a.connectAction(p, l, state)
	}
}

// interrogateAction is the strip's interrogation button. While an answer is
// running the button is disabled: a second C_IC_NA_1 would interleave a second
// answer with the first, and the object count in S2.5 would then be two
// stations' worth.
func (a *App) interrogateAction(p palette, l i18n.Lang, state session.State) {
	b := btn(i18n.T(l, i18n.ActionInterrogate)).Style(s.NoShrink(true))
	// A binding: the button exists from the first frame, when the link is not up
	// yet, and has to become pressable the moment the link is ready.
	b.Disabled(func() bool {
		_ = a.tick.Get()
		st, _ := a.link().State()
		return st != session.Ready || a.busyNow()
	})
	b.OnClick(func() {
		if a.busy {
			return
		}
		a.setBusy(true)
		// Capture the window context on the frame thread, before the goroutine
		// exists — the startInstance pattern (instances.go). The run posts to
		// this window even if a.ctx is later replaced.
		win := u.Current()
		go a.interrogateOn(win)
	})
}

// connectAction is the strip's connect button. ActionConnect (S2.1) is the
// button's name, and it reports itself disabled while the dial is in flight —
// the state that says the click was taken.
func (a *App) connectAction(p palette, l i18n.Lang, state session.State) {
	// ActionConnect (S2.1) is this button: it reports itself disabled while the
	// dial is in flight, and the contract's step watches exactly that.
	//
	// The session's state is the honest source here, not a.busy: busy is the
	// window's own flag, and a frame drawn a moment after the dial started has
	// busy set while the state has not moved yet. Either one being in flight is
	// enough to disable the button.
	b := btn(i18n.T(l, i18n.ActionConnect)).Style(s.NoShrink(true))
	// ActionConnect (S2.1) is a widget id, not a message: it names the control
	// the step watches for its disabled state, so it goes where a widget's id
	// goes — on the tooltip, which does not replace the words the button shows.
	b.Tooltip(ObsActionConnect)
	// A binding, not a value: the dial starts on this press, and the button has
	// to say so on the frame after it.
	// The frame counter is read so the binding runs again every frame: a
	// session's state is not a signal, and the counter is what stands for it.
	b.Disabled(func() bool {
		_ = a.tick.Get()
		// busyCell, not the field: the field is cleared from a read operation's
		// goroutine, and reading it here is a race. The cell is written through
		// the window's queue like every other signal.
		if a.busyNow() {
			return true
		}
		st, _ := a.link().State()
		return st == session.Connecting
	})
	b.OnClick(func() {
		if a.busy || state == session.Connecting {
			return
		}
		a.setBusy(true)
		go a.connect()
	})
}

// recordAction is the strip's record toggle. A recording belongs to the whole
// window, so it lives here rather than in a pane. Once stopped, the button
// carries what stopping wrote (S18.1): the count and the directory, so the
// answer is where the press was.
func (a *App) recordAction(p palette, l i18n.Lang) {
	// A binding, not a value: the strip is now remade on the state it draws
	// (stripActionsKey) and not every frame, so a label read once would freeze
	// on whichever of the three it was when the strip was built — and while a
	// recording runs the count in 停止记录 (n) moves without remaking anything.
	// The frame counter is read so the binding runs again each frame; the node
	// a press is on stays put, which is what keeps the press.
	label := func() string {
		_ = a.tick.Get()
		if a.rec != nil {
			return i18n.Tf(l, i18n.ActionStopRecord, a.rec.Frames())
		}
		if a.recDone != "" {
			return a.recDone
		}
		return i18n.T(l, i18n.ActionRecord)
	}
	b := btn(label).Style(s.NoShrink(true))
	if a.rec == nil && a.recDone != "" {
		// The closing line is a frame count and a directory, and it was long
		// enough to push 断开 out of the window: 551pt on the real machine, its
		// left edge at x=1586.9 in a 1440 window, so the press meant for 断开
		// landed on the status line instead (accept26 O1). The canvas keeps 录制
		// a button of the row's own size with 断开 beside it (Workspace-A:
		// 总召 / 时钟同步 / 录制 / 连接 or 断开), so the line gets a ceiling here
		// — recordDoneWidth — and is cut with an ellipsis (mygo's button shapes
		// its label on one line, ending in "…" when the button is narrower than
		// the words). The whole line stays the button's accessible name, which
		// is where S18.1 reads Recording.Status, and its tooltip, so nothing the
		// operator lost on the bar is lost to the machine either.
		b.Style(s.MaxWidth(recordDoneWidth))
		b.Tooltip(a.recDone)
		b.Description(ObsRecordingStatus)
	}
	b.OnClick(func() { a.toggleRecord() })
}

// dangerAction is the disconnect button: the canvas outlines it in the error
// colour instead of filling it.
func (a *App) dangerAction(p palette, label string, fn func()) {
	b := btn(label).Style(s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
	b.OnClick(func() {
		if a.busy {
			return
		}
		a.setBusy(true)
		go fn()
	})
}

// viewRows is what the ledger and the inspector both read: the filter's rows,
// frozen at the pause cursor when the list is paused. The wire keeps running.
func (a *App) viewRows() []ledger.Row {
	rows := a.Rows.Snapshot()
	if !a.paused {
		return rows
	}
	cut := 0
	for cut < len(rows) && rows[cut].Seq <= a.pauseSeq {
		cut++
	}
	return rows[:cut]
}

func (a *App) telegrams(p palette, rows []ledger.Row) {
	if len(rows) > visibleRows {
		rows = rows[len(rows)-visibleRows:]
	}

	// The framework's Table, for the same reason the other two panes use it: it
	// brings the arrow keys, Home and End, Page Up and Down, the row keys (which
	// follow a frame as the ring wraps), Enter, and building only the rows in
	// view. The hand-written version this replaces was about 80 lines of key
	// handling and a row loop that drew every row it was given.
	//
	// SelectionColor keeps the canvas's selection fill rather than the theme's
	// accent, and KeepAccent keeps it while the inspector holds the focus: the
	// ledger is a log an operator reads while typing in another pane.
	cols := []u.TableColumn{
		{Title: i18n.T(a.language(), i18n.ColTime), Width: colTime},
		{Title: i18n.T(a.language(), i18n.ColDir), Width: colDir},
		{Title: i18n.T(a.language(), i18n.ColSeq), Width: colSeq},
		{Title: i18n.T(a.language(), i18n.ColType), Width: colType},
		{Title: i18n.T(a.language(), i18n.ColCause), Width: colCause},
		{Title: i18n.T(a.language(), i18n.ColCA), Width: colCA},
		{Title: i18n.T(a.language(), i18n.ColIOA), Width: colIOA},
		{Title: i18n.T(a.language(), i18n.ColLength), Width: colLen},
		// The summary takes the room the fixed columns leave, which the Table
		// gives a width-0 column. It needs a floor: eight fixed columns on a
		// narrow window leave it nothing, and a column of zero width is not drawn
		// at all — its header would vanish with it.
		{Title: i18n.T(a.language(), i18n.ColSummary), MinWidth: 80},
	}

	// selSeq stays the one truth: the inspector, the detail page and the firmware
	// view all read it, so the table's index is brought in line with it before
	// the build rather than the other way round.
	a.ledgerSel = indexOfSeq(rows, a.selSeq)

	// v1's table takes the rows and a key: the frame's sequence is its identity,
	// which is what keeps the choice on a row when a filter drops others.
	placeOf := make(map[uint64]int, len(rows))
	for i, r := range rows {
		placeOf[r.Seq] = i
	}
	tbl := u.Table(rows, func(r ledger.Row) uint64 { return r.Seq }, cols,
		func(r ledger.Row, col int) {
			place := placeOf[r.Seq]
			a.ledgerCell(p, r, col, place, place == len(rows)-1)
		})
	// The fixed columns have a floor: below it the table scrolls sideways
	// instead of squeezing a column into an ellipsis.
	const ledgerMinW = colSeq + colTime + colDir + colType + colCause + colCA + colIOA + colLen + 80
	tbl.Style(s.Width(ledgerMinW), s.MinWidth(ledgerMinW))
	// The table's choice is the window's: bound to one signal, the row a press
	// chooses is the row the inspector, the detail page and the firmware view
	// read, and the table draws the selection from the same value.
	// The table's choice is the window's: the signal carries it both ways, and
	// the field is copied here — in the painter, not through a watch — because a
	// watch registered per frame is a watch added again every frame.
	tbl.Select(a.selCell())
	// Cmd+A chooses every visible row (S19.3): the set the copy action reads.
	if a.ledgerPicked != nil {
		tbl.SelectMany(a.ledgerPicked)
	}
	// Enter (or a double click) opens the frame: the table hears the key and
	// hands the row over, which is what S14.9's last step drives.
	tbl.OnActivate(func(r ledger.Row) {
		a.selSeq = r.Seq
		if a.selSig != nil {
			a.selSig.Set(r.Seq)
		}
		a.panel.Set(panelDetail)
		a.viewCellSync()
		a.bump()
	})

	// The key that moved the choice is the proof the table changed it: writing
	// selSeq from the index every frame would undo a selection the table just
	// made when the rows under it shift.
	before := a.selSeq
	if a.ledgerSel >= 0 && a.ledgerSel < len(rows) && rows[a.ledgerSel].Seq != before {
		a.selSeq = rows[a.ledgerSel].Seq
		a.focusRow = false
	}

	// An empty ledger still draws its columns: the header is how an operator
	// knows which columns exist before the first frame arrives, and a table that
	// hid them would look like a different pane.
	//
	// The line under the header is built AFTER the table, and that order is the
	// whole of difference 3-2: it grows to fill what the pane has left, so a
	// row that came first took the space above the table and pushed the header
	// — the one thing a zero-row ledger still shows — down to the bottom of the
	// pane, away from the filter bar it belongs under.
	if len(rows) == 0 {
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Start)).Children(func() {
			u.Column().Style(s.Grow(1), s.Basis(0), s.Padding(20, 24),
				s.Gap(4)).Children(func() {
				u.Text(i18n.T(a.language(), i18n.EmptyLedger)).Style(s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
			})
		})
	}
}

// dataCell is one monospace data column: fixed width, single line, ellipsized.
func (a *App) dataCell(p palette, text string, width float32) {
	u.Text(text).Style(s.Width(width), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"),
		s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
}

// cell is one column in a header row, or a plain text cell.
func (a *App) cell(p palette, text string, width float32, header bool) {
	t := u.Text(text).Style(s.Width(width), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"))
	if header {
		t.Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		return
	}
	t.Style(s.FontSize(typeData), s.TextColor(p.Text))
}

// indexOfSeq is the row holding a sequence, or -1. The ledger picks rows by
// sequence because a filter can drop rows between frames and an index would then
// name a different frame.
func indexOfSeq(rows []ledger.Row, seq uint64) int {
	if seq == 0 {
		return -1
	}
	for i, r := range rows {
		if r.Seq == seq {
			return i
		}
	}
	return -1
}

// ledgerRowID names a ledger row by its place in the buffer: the first row
// is Ledger.Row.1, the identity the flow watches.
func ledgerRowID(place int) string { return fmt.Sprintf("Ledger.Row.%d", place+1) }

// ledgerRowTruncatedID is the description a truncated row carries.
const ledgerRowTruncatedID = ObsLedgerTruncated

// ledgerCell builds one cell of the ledger. place is the row's index in the
// rows the table was given, and last whether it is the newest row: both ride
// descriptions, because the visible words are the frame's own.
func (a *App) ledgerCell(p palette, r ledger.Row, col, place int, last bool) {
	ink := p.Rx
	if r.Dir == ledger.Tx {
		ink = p.Tx
	}
	switch col {
	case 0:
		t := u.Text(r.At.Format("15:04:05.000")).Style(
			s.Width(colTime), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
		if place == 0 {
			t.Description(ledgerRowID(place))
		}
		if r.Truncated {
			t.Description(ledgerRowTruncatedID)
		}
	case 2:
		a.dataCell(p, fmt.Sprint(r.Seq), colSeq)
	case 1:
		u.Text(r.Dir.String()).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold),
			s.TextColor(ink), s.SingleLine(true))
	case 3:
		a.typeBadge(p, r.Type)
	case 4:
		a.dataCell(p, r.Cause, colCause)
	case 5:
		a.dataCell(p, r.CA, colCA)
	case 6:
		a.dataCell(p, r.IOA, colIOA)
	case 7:
		length := u.Text(fmt.Sprint(r.Length)).Style(
			s.Width(colLen), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
		if last {
			length.Description(ObsLedgerLastLength)
		}
	case 8:
		sum := u.Text(r.Summary).Style(
			s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		if last {
			sum.Description(ObsLedgerLastRow)
		}
	}
}

// typeBadge is the canvas's pill around the ASDU type. ui.Badge draws its own
// fill from the theme's text alpha and ignores Background/TextColor, so the
// shared pill is what keeps this one on surface-3.
func (a *App) typeBadge(p palette, name string) {
	u.Row().Style(s.Width(colType), s.NoShrink(true), s.Align(s.Center)).Children(func() {
		// Ledger.Row.Type (S30.1): the type cell announces itself, because
		// for an unassigned type the hex id is the whole answer.
		pill(name, pillStyle{
			Ink: p.Text, BG: p.Pressed, Height: 18, PadX: 5, Radius: 4,
			Font: typeHint, Bold: true, Mono: true,
			Desc: []string{ObsLedgerRowType},
		})
	})
}

// statusReadout is the shared status-bar readout sentence: window Tx/Rx,
// errors, ledger occupancy. The workspace status bar and the instances
// screen footer both draw it, so the two surfaces cannot disagree
// (designer non-blocking item: instances status regresses to shared口径).
func (a *App) statusReadout(l i18n.Lang) string {
	errors, _ := a.resultCounts()
	return fmt.Sprintf("%s %d / %d · %s %d · %s",
		i18n.T(l, i18n.StatusTxRx), a.Rows.Tx(), a.Rows.Rx(),
		i18n.T(l, i18n.StatusErrors), errors,
		i18n.Tf(l, i18n.StatusLedger, a.Rows.Len(), ledger.DefaultCapacity))
}

// statusStamp is the status bar's clock cell: the catalogue's word for the field
// and the value it holds. The board draws UTC hh:mm:ss; this bar used to print
// the label alone, which is difference 2-7 of real-app-diff-2026-12-25 — a
// time-stamp field with no time in it.
func statusStamp(l i18n.Lang, now time.Time) string {
	return fmt.Sprintf("%s %s", i18n.T(l, i18n.StatusUTC), now.UTC().Format("15:04:05"))
}

func (a *App) status(p palette) {
	l := a.language()

	// The canvas's footer.status: state chip, who this is, the links, the
	// parameters, then the readouts on the right. Ten sections was a bar that
	// repeated the toolbar (the endpoint), the sidebar (the instance) and the
	// table (the totals) — a status bar is the one line that says the window is
	// alive, and the board keeps it to six things.
	//
	// Status.Bar (S31.5) is this row: a group, so a step can ask about it, and
	// read-only — no button inside it and no tab stop on it (骨架 §2 D 区).
	statusBandRow(p,
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(10), s.Align(s.Center),
	).Role(u.RoleContentInfo).Description(ObsStatusBar).Children(func() {
		// 1. state: the pause chip while paused, the connection chip otherwise
		// (S10.4 — ConnectionBar.State is the chip).
		// The reason a connect died (S23.1): a certificate refusal is named
		// here, in the catalogue's own sentence, so the state chip's
		// "disconnected" is not the whole diagnosis.
		u.Show(func() bool {
			_ = a.tick.Get()
			_, reason := a.link().State()
			// The session's own words, checked against both languages'
			// catalogue entries — the reason may be in either, depending on
			// which language dialled it.
			return strings.Contains(reason, i18n.T(i18n.ZH, i18n.ErrCertRefused)) ||
				strings.Contains(reason, i18n.T(i18n.EN, i18n.ErrCertRefused))
		}, func() {
			u.Text(func() string {
				_, reason := a.link().State()
				return reason
			}).Description(ObsConnectionBarCertError).Style(
				s.FontSize(typeLabel), s.TextColor(p.ErrInk))
		})
		u.Show(func() bool { return a.pausedSig.Get() }, func() {
			a.statusChip(p, p.WarnInk, p.WarnBG, i18n.T(l, i18n.StatePaused))
		}, func() {
			a.connectionChip(p, func() session.State {
				_ = a.tick.Get()
				st, _ := a.link().State()
				return st
			})
		})
		a.statusSep(p)

		// 2. the instance: name · protocol role · port (the board's
		//    "RTU-2 · 104 从站 · 2404").
		u.Text(func() string {
			_ = a.tick.Get()
			inst, err := a.instances.Get(a.openID.Peek())
			if err != nil {
				return ""
			}
			return instanceSummary(l, inst)
		}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))
		a.statusSep(p)

		// 3. how many of its masters are up.
		u.Text(func() string {
			_ = a.tick.Get()
			inst, err := a.instances.Get(a.openID.Peek())
			if err != nil || inst.Spec.Role != instance.Slave {
				return ""
			}
			return mastersLine(l, inst.Masters)
		}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))
		a.statusSep(p)

		// 4. the parameters the frames are read with.
		u.Text(func() string {
			p := a.commandProfile()
			return fmt.Sprintf("%s %d · K %d · W %d · T0 %s",
				i18n.T(l, i18n.FieldCA), a.instanceCA(), p.K, p.W, p.T0)
		}).Style(s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted))

		// 5. the readouts, pushed to the right end.
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		u.Text(func() string {
			_ = a.tick.Get()
			return a.statusReadout(l)
		}).Style(s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true))
		// The ceiling's drops (S19.5): only when there are some, because a
		// zero is not a reading an operator needs. ObsLedgerDropped names the
		// line, and its message is the catalogue's.
		u.Show(func() bool {
			_ = a.tick.Get()
			return a.Rows.Dropped() > 0
		}, func() {
			a.statusSep(p)
			u.Text(func() string {
				_ = a.tick.Get()
				return i18n.Tf(l, i18n.StatusDropped, a.Rows.Dropped())
			}).Style(s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted),
				s.SingleLine(true)).Description(ObsLedgerDropped)
		})
		a.statusSep(p)

		// 6. the clock: a readout with no setting behind it. It prints the time
		//    it is (2-7), and reads it off the frame so the value moves.
		u.Text(func() string {
			_ = a.tick.Get()
			return statusStamp(l, time.Now())
		}).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
	})
}

// statusSep is the bar's thin divider: the canvas's .status .sep.
func (a *App) statusSep(p palette) {
	u.Text("|").Style(s.FontSize(typeLabel), s.TextColor(p.Hairline))
}

// statusChip is the pill the status bar starts with. It takes a label and a
// pair rather than a state so the paused case can reuse it.
func (a *App) statusChip(p palette, ink, bg s.Color, label string) {
	pill(label, pillStyle{
		Ink: ink, BG: bg, Height: 18, PadX: 7, Radius: 999,
		Font: typeLabel, Dot: true, Bold: true,
	})
}

// resultCounts reads the open link's lifetime counters. The history is
// bounded; the status bar must not fall back to zero when it rolls. It reads
// link(), not the window's fallback session: with an instance open the two
// differ, and the fallback's zero read as this instance's clean bill.
func (a *App) resultCounts() (errors, timeouts uint64) {
	return a.link().ResultCounts()
}

// stateLabel names a connection state in the window's language. session.State
// keeps its own String for the log lines and the headless modes; the window
// draws this one so the label follows the language switch like everything else.
func stateLabel(l i18n.Lang, s session.State) string {
	switch s {
	case session.Connecting:
		return i18n.T(l, i18n.StateConnecting)
	case session.Ready:
		return i18n.T(l, i18n.StateUp)
	case session.Degraded:
		return i18n.T(l, i18n.StateDegraded)
	case session.Closed:
		return i18n.T(l, i18n.StateClosed)
	default:
		return i18n.T(l, i18n.StateIdle)
	}
}

func themeLabel(dark bool, l i18n.Lang) string {
	if dark {
		return i18n.T(l, i18n.ThemeLight)
	}
	return i18n.T(l, i18n.ThemeDark)
}

func duration(d time.Duration) string {
	if d == 0 {
		return "0"
	}
	return fmt.Sprintf("%gs", d.Seconds())
}

// connect, disconnect, interrogate and clockSync run off the UI thread. Each one
// takes the lock for the fields it reads or writes and never across the call that
// waits, so the frame keeps drawing while the wire is busy.
func (a *App) connect() {
	// Everything this goroutine needs is read here, on the caller's thread: a
	// signal or a field read from a goroutine races the frame that draws it.
	a.mu.Lock()
	sess := a.link()
	profile := a.setName
	a.mu.Unlock()

	// The timeout bounds the handshake; the link itself is the session's until
	// Disconnect. WithoutCancel keeps the deadline off the link's context,
	// so a later exchange is not read against a dead handshake.
	// The timeout bounds the handshake only: the link's own context is
	// derived without the deadline inside Connect, so a healthy link is
	// not killed 45s after it came up.
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err := sess.Connect(context.WithoutCancel(ctx), sess.Params())

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	} else {
		a.notice = ""
		a.connectedWith = profile
		// The session now decodes with this profile's field widths, so the filter
		// has to read frames the same way or its columns would drift.
		a.applyFilter()
	}
	a.setBusy(false)
	a.mu.Unlock()
	a.redraw()
}

func (a *App) disconnect() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a.mu.Lock()
	a.connectedWith = ""
	// The strip disconnects the open instance's link, which is a.link(), not
	// the window's fallback session: with an instance open the two differ,
	// and stopping the fallback left the live chain up (and its watcher
	// would have read the drop as accidental and re-dialled).
	sess := a.link()
	a.mu.Unlock()

	err := sess.Disconnect(ctx)

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	}
	a.setBusy(false)
	a.mu.Unlock()
	a.redraw()
}

// interrogate runs one station interrogation. It watches the answer's milestones
// so the strip can say "waiting for ACT_CON" (S2.3), then "confirmed · receiving"
// (S2.4), then the object count (S2.5) — the three things that tell an operator
// the request went out, was taken, and finished.
// interrogateOn runs one interrogation posting to the window captured before
// the goroutine started, so a window swap mid-answer cannot redirect writes.
func (a *App) interrogateOn(winCtx *u.Context) {
	// The flag is the window's, not the request's: whatever way this returns —
	// an answer, a refusal, a panic in a frame request — the buttons have to
	// come back.
	defer func() {
		a.mu.Lock()
		a.setBusy(false)
		a.mu.Unlock()
		a.redraw()
	}()

	a.mu.Lock()
	sess := a.link()
	a.mu.Unlock()
	// The window context was captured by the launch site before this
	// goroutine started (see interrogateAction/startInterrogate): every Post
	// below lands on that window, never on whatever a.ctx later becomes.
	// One generation per click, minted before the first publish: a late Post
	// from a previous answer is stale the moment this run exists.
	gen := a.nextPhaseGen()
	// The wait starts before the request does: S2.3's line means "the request
	// went out and nothing has come back", which is true from the click, not
	// from the first answer frame. Published through Post like every other
	// phase write: this goroutine is not the frame's.
	a.reachedMu.Lock()
	a.reached = map[session.Phase]bool{session.PhaseSent: true}
	a.reachedMu.Unlock()
	a.setPhaseOn(winCtx, gen, session.PhaseSent, 0)
	a.redraw()

	runCtx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	// onPhase runs on the recorder goroutine, not this one. It parks the phase
	// and asks for a frame; drawing here would read the window from a goroutine
	// that does not own it.
	onPhase := func(phase session.Phase, objects int) {
		a.setPhaseOn(winCtx, gen, phase, objects)
		a.redraw()
	}

	took, objects, err := sess.InterrogatePhases(runCtx, onPhase)

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	} else {
		a.notice = i18n.Tf(a.language(), i18n.NoticeInterrogated, took.Milliseconds())
	}
	// The summary stays up until the next interrogation starts, not until the
	// poll returns. Clearing phaseSeen here meant the one frame that says 「总召完成
	// · N 个」 competed with the poll's own exit: when the answer landed and the
	// call returned in the same instant — which on loopback is most of the time —
	// the phase was already hidden before any frame drew it, and the operator
	// never saw that the interrogation finished. What ends the line is the next
	// click, not this goroutine finishing.
	a.setBusy(false)
	a.mu.Unlock()
	a.setPhaseOn(winCtx, gen, session.PhaseDone, objects)
	a.redraw()
}

// selCell is the ledger's chosen frame, as a signal: the table writes it and the
// window reads it.
func (a *App) selCell() *u.Signal[uint64] {
	if a.selSig == nil {
		a.selSig = u.NewSignal(a.selSeq)
	}
	return a.selSig
}

// paneBodyKey is what the whole pane body is remade on: which pane it is, the
// width bucket that folds its columns, and the data that pane draws that no
// handler wrote. It is deliberately NOT the frame counter.
//
// A pane remade every frame replaces the node a press landed on before the
// press is released, and the engine drops a click whose node went (mygo
// pointerUp: flagRemoved). That is what the pane body's controls did on the
// real machine: the toolbar, the sidebar and the view tabs — made once, outside
// this boundary — answered a press, and nothing in the pane body did, while a
// Tester's Click (down and up in one go, no frame between) passed. The frame
// counter is still read, once, because a key function has to run again on every
// frame to see a plain field move; a key read again that prints the same
// remakes nothing.
//
// Each pane names the state it draws that moves without a bump: the ledger's
// own frames, the Commands pane's send, the objects table's rows, the file
// pane's transfers. What moves *into* a control — a point's value, a transfer's
// progress — is read in place by that control instead (objectRow,
// inspectorReadoutLive), so a value that ticks ten times a second does not
// rebuild the buttons beside it.
func (a *App) paneBodyKey() string {
	// Read so this key is recomputed every frame, as paneKey does. Get for the
	// pane: this body has to run when the switch chooses another one; Peek
	// would draw the pane once and never again. The width bucket is part of the
	// key: panes that fold columns or rails at 1280 must remake when the window
	// crosses the breakpoint, not per pixel.
	_ = a.tick.Get()
	switch pane := a.panel.Get(); pane {
	case panelLedger:
		return fmt.Sprint(int(pane), "/", a.paneKey())
	case panelCommands:
		return fmt.Sprint(int(pane), "/", a.cmdPaneKey(), "/", sizeBucket1280())
	case panelObjects:
		return fmt.Sprint(int(pane), "/", a.objectsBodyKey(), "/", sizeBucket1280())
	case panelFiles:
		return fmt.Sprint(int(pane), "/", a.filesBodyKey())
	case panelLogs:
		return fmt.Sprint(int(pane), "/", a.logsBodyKey())
	case panelOverview, panelConnect:
		return fmt.Sprint(int(pane), "/", a.overviewBodyKey())
	case panelDetail:
		return fmt.Sprint(int(pane), "/", a.detailBodyKey())
	case panelRedundancy:
		return fmt.Sprint(int(pane), "/", a.redundancyBodyKey())
	case panelSimulation:
		return fmt.Sprint(int(pane), "/", a.simulationBodyKey())
	case panelBuilder:
		return fmt.Sprint(int(pane), "/", a.builderBodyKey(), "/", sizeBucket1280())
	}
	return fmt.Sprint(int(a.panel.Peek()), "/", sizeBucket1280())
}

// paneKey is what the open pane is remade on. A pane shows state the window does
// not own as signals — a session's phase, the points a station answered, the
// ledger as it fills — so the key folds that state into one string. It is NOT the
// frame counter: a table rebuilt every frame loses the focus its keys need, and
// this key moves only when something the pane draws has actually changed.
func (a *App) paneKey() string {
	st := a.phaseState()
	phase, objects := st.phase, st.count
	// The counter is read so this runs again: every value below is a plain field,
	// and a key that reads no signal is a key that never changes. The counter is
	// divided so the table is remade about once every twenty frames rather than
	// every frame — often enough for a burst of frames, rare enough to keep the
	// keyboard focus through a run of keys.
	_ = a.tick.Get()
	return fmt.Sprint(phase, "/", objects,
		"/", a.Rows.Newest(), "/", a.Rows.Len(),
		"/", a.paused, "/", a.pauseSeq,
		"/", len(a.viewRows()))
}

// cmdPaneKey is what the Commands pane is remade on: the state it draws that
// moves on its own, and NOT the frame counter. A pane remade every frame
// replaces the node a press landed on before that press is released, and the
// engine drops a click whose node went (mygo pointerUp: flagRemoved) — which
// is what made the Counters fold button unclickable on the real machine. It is
// one arm of paneBodyKey, which now gives every pane a key of its own.
func (a *App) cmdPaneKey() string {
	// Read so this key is recomputed every frame, as paneKey does: the
	// session's state and the send's are plain fields, and only a re-read
	// sees them move. The string decides the remake, so the pane is rebuilt
	// only when what it draws changed.
	_ = a.tick.Get()
	st := a.phaseState()
	folded, resident := true, false
	if a.cmdFolded != nil {
		folded = a.cmdFolded.Peek()
	}
	if a.residentOpen != nil {
		resident = a.residentOpen.Peek()
	}
	return fmt.Sprint(st.phase, "/", st.count,
		"/", a.Rows.Newest(), "/", a.Rows.Len(),
		"/", a.cmd.sendState, "/", a.busyNow(),
		"/", folded, "/", resident)
}

// newWizardErrCells makes the wizard's refusal cells, one per field.
func newWizardErrCells() map[string]*u.Signal[string] {
	cells := make(map[string]*u.Signal[string], len(wizardFieldKeys))
	for _, k := range wizardFieldKeys {
		cells[k] = u.NewSignal("")
	}
	return cells
}

// setBusy writes the window's busy flag under its own lock.
func (a *App) setBusy(v bool) {
	a.busyMu.Lock()
	a.busy = v
	a.busyMu.Unlock()
}

// busyNow is the window's busy flag, read under its own lock.
func (a *App) busyNow() bool {
	a.busyMu.Lock()
	defer a.busyMu.Unlock()
	return a.busy
}

// commandChosen reports whether the station has confirmed the selection.
func (a *App) commandChosen() bool {
	a.cmdMu.Lock()
	defer a.cmdMu.Unlock()
	return a.cmd.selected
}

// setChosen writes the drawer's selection flag under its own lock.
func (a *App) setChosen(v bool) {
	a.cmdMu.Lock()
	a.cmd.selected = v
	a.cmdMu.Unlock()
}

// stationState reads one instance's station state under stationMu. The
// ruleIOA set is cloned: the returned struct shares the map with the live
// station, whose goroutine keeps writing it — a caller ranging the set
// after Unlock races that write (detected under -race). Copy-on-read keeps
// every reader on a snapshot.
func (a *App) stationState(id string) stationState {
	a.stationMu.Lock()
	defer a.stationMu.Unlock()
	st := a.station[id]
	if st.ruleIOA != nil {
		cp := make(map[uint32]bool, len(st.ruleIOA))
		for k, v := range st.ruleIOA {
			cp[k] = v
		}
		st.ruleIOA = cp
	}
	return st
}

// cmdErrNow reads the drawer's refusal under its own lock.
func (a *App) cmdErrNow() string {
	a.cmdMu.Lock()
	defer a.cmdMu.Unlock()
	return a.cmd.err
}

// setCmdResult writes the last command result under the same lock.
func (a *App) setCmdResult(msg string) {
	a.cmdMu.Lock()
	a.cmd.result = msg
	a.cmdMu.Unlock()
}

// setCmdErr writes the drawer's refusal under the same lock.
func (a *App) setCmdErr(msg string) {
	a.cmdMu.Lock()
	a.cmd.err = msg
	a.cmdMu.Unlock()
}
