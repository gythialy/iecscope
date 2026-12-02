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
	"sync"
	"sync/atomic"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/i18n"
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
type App struct {
	mu sync.Mutex

	Rows *ledger.Buffer
	Sess *session.Session
	Dark bool

	// lang is the language the window is drawn in. It is written by the
	// language switch on the frame goroutine and read by every string the
	// frame draws, so it lives under the same lock as the rest of the state.
	lang i18n.Lang

	panel  panel
	form   connectForm
	cmd    commandForm
	selSeq uint64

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
	// is not connected says so instead of transferring into a void.
	files *filetransfer.Client
	file  fileForm

	// F7.1: the redundant session, nil unless the operator opened one, and the
	// fields that describe it.
	dual *redundancy.Dual
	red  redundancyForm

	// F10: the simulated outstation and the patrol.
	sim       *sim.Outstation
	simCancel context.CancelFunc
	simF      simForm
	patrol    patrolForm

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

	// update is the way back to the UI thread, stored atomically because asking
	// for a frame must not take mu: an operation that just wrote a field while
	// holding it would otherwise recurse into the lock the frame is waiting for.
	update atomic.Pointer[func(func())]

	busy   bool
	notice string
}

// New returns the window state.
func New(rows *ledger.Buffer, s *session.Session, sets *configStore) *App {
	a := &App{
		Rows: rows, Sess: s, Sets: sets, lang: i18n.Default,
		form: newConnectForm(), cmd: newCommandForm(), replay: newReplayState(),
		files: filetransfer.New(nil), file: newFileForm(),
		red: newRedundancyForm(), simF: newSimForm(), patrol: newPatrolForm(),
	}
	a.refreshSets()
	a.loadAgent()
	return a
}

// language is the language the window draws in. The zero App — a TestMain that
// built one with a struct literal, a test that forgot New — draws in Default
// rather than in the empty tag, which no catalogue answers.
func (a *App) language() i18n.Lang {
	if a.lang == "" {
		return i18n.Default
	}
	return a.lang
}

// setLanguage changes the language the window draws in and asks for the frame
// that redraws it. Nothing restarts: the next frame reads the new tag out of the
// catalogue, and the pane that has already been drawn keeps the language it was
// drawn in until then.
func (a *App) setLanguage(l i18n.Lang) {
	a.lang = l
	a.redraw()
}

// SetUpdater hands the app the way back to the UI thread.
func (a *App) SetUpdater(fn func(func())) { a.update.Store(&fn) }

// redraw asks for a frame from any goroutine. It reads the way back to the UI
// thread atomically and calls it outside the lock: posting never waits on the
// window, so a pane may ask for a frame while it is drawing one, and a finished
// operation may ask for one the moment it releases mu.
func (a *App) redraw() {
	if fn := a.update.Load(); fn != nil {
		(*fn)(func() {})
	}
}

// Redraw asks for a frame; safe from any goroutine.
func (a *App) Redraw() { a.redraw() }

// Connect dials with the current parameters. It blocks, so callers run it on a
// goroutine of their own.
func (a *App) Connect() { a.connect() }

// View is the whole window.
func (a *App) View(c *u.Context) { a.drawFrame(func() { a.view(c) }) }

// drawFrame runs one drawing pass under the window's lock. Every read of the
// mutable state above happens inside one of these, which is why a pane helper
// never takes the lock itself: it is called from a frame, the only reader.
func (a *App) drawFrame(draw func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	draw()
}

func (a *App) view(c *u.Context) {
	p := paletteFor(a.Dark)
	c.SetTheme(theme(a.Dark))
	u.Column(c).Fill().FillHeight().Background(p.Surface).Children(func() {
		a.topbar(c, p)
		a.strip(c, p)
		u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
			a.rail(c, p)
			u.Column(c).Grow(1).Basis(0).FillHeight().MinHeight(0).FillWidth().Children(func() {
				switch a.panel {
				case panelConnect:
					a.settingsPane(c, p)
				case panelLogs:
					a.logsPanel(c, p)
				case panelObjects:
					a.objectsPanel(c, p)
				case panelCommands:
					a.commandsPanel(c, p)
				case panelBuilder:
					a.BuilderPane(c, p)
				case panelDetail:
					a.detailPanel(c, p)
				case panelRedundancy:
					a.redundancyPanel(c, p)
				case panelSimulation:
					a.simulationPanel(c, p)
				case panelFiles:
					a.filesPanel(c, p)
				default:
					// One snapshot for the table and the inspector: a full copy
					// of the ring twice a frame is what a 50k-row ledger cannot
					// afford.
					rows := a.viewRows()
					u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
						u.Column(c).Grow(1).Basis(0).FillHeight().MinHeight(0).Children(func() {
							a.filterbar(c, p)
							a.telegrams(c, p, rows)
						})
						a.inspector(c, p, rows)
					})
				}
			})
		})
		a.status(c, p)
		a.advancedFilterDialog(c, p, a.language())
	})
}

func (a *App) topbar(c *u.Context, p palette) {
	l := a.language()
	state, _ := a.Sess.State()
	u.Row(c).Height(topbarHeight).Shrink(0).FillWidth().Background(p.Panel).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 12).Gap(16).
		AlignItems(u.Center).Children(func() {
		a.brand(c, p)
		a.sessionTab(c, p)
		a.newSessionNote(c, p)
		u.Row(c).Grow(1).Basis(0)
		a.connectionChip(c, p, state)
		a.iconButton(c, p, iconTheme, themeLabel(a.Dark, l), func() { a.Dark = !a.Dark })
		a.iconButton(c, p, iconSettings, i18n.T(l, i18n.ActionSettings), func() {
			a.panel = panelConnect
		})
		a.moreMenu(c, p)
	})
}

// brand is the canvas mark: a 22px square with the initials and the product
// name beside it.
func (a *App) brand(c *u.Context, p palette) {
	u.Row(c).Shrink(0).Gap(8).AlignItems(u.Center).Children(func() {
		u.Row(c).Width(22).Height(22).Shrink(0).Radius(6).Background(p.Accent).
			Justify(u.Center).AlignItems(u.Center).Children(func() {
			u.Text(c, "is").FontSize(11).Bold().TextColor(p.OnAccent)
		})
		u.Text(c, "iecscope").FontSize(typeBody).Bold().TextColor(p.Text)
	})
}

// sessionTab is the one session this build opens. The canvas draws five tabs;
// multi-session is F9.4, still P2, so the tab area shows the one that exists.
func (a *App) sessionTab(c *u.Context, p palette) {
	u.Row(c).Role(u.RoleTab).AccessSelected(true).
		Height(tabHeight).Shrink(0).Padding(0, 10).Gap(7).Radius(8).
		Background(p.RailActive).Border(1, p.OutlineVar).AlignItems(u.Center).Children(func() {
		u.Text(c, "RTU-1").FontSize(typeCaption).Bold().TextColor(p.Accent)
		u.Text(c, protocolPort(a.Sess.Proto())).FontSize(typeLabel).TextColor(p.RailInk)
	})
}

// newSessionNote is the canvas's disabled "+" and its limit note. It is not a
// button: a control that cannot do anything is worse than a label that says why.
func (a *App) newSessionNote(c *u.Context, p palette) {
	u.Row(c).Shrink(0).Gap(4).AlignItems(u.Center).Children(func() {
		u.Row(c).Width(26).Height(26).Shrink(0).Radius(7).Border(1, p.Field).
			Justify(u.Center).AlignItems(u.Center).Children(func() {
			u.Text(c, "+").FontSize(15).TextColor(p.TextMuted)
		})
		u.Text(c, i18n.T(a.language(), i18n.SessionLimit)).FontSize(typeLabel).TextColor(p.TextMuted)
	})
}

func protocolPort(proto trace.Protocol) string {
	if proto == trace.Proto101 {
		return "101"
	}
	return "104"
}

// connectionChip is the canvas's status pill: a dot and the state, in the
// container pair that belongs to it.
func (a *App) connectionChip(c *u.Context, p palette, state session.State) {
	ink, bg := p.TextMuted, p.Sunken
	switch state {
	case session.Ready:
		ink, bg = p.OkInk, p.OkBG
	case session.Degraded:
		ink, bg = p.WarnInk, p.WarnBG
	case session.Closed:
		ink, bg = p.ErrInk, p.ErrBG
	}
	pill(c, stateLabel(a.language(), state), pillStyle{
		Ink: ink, BG: bg, Height: 22, PadX: 9, Radius: 999,
		Font: typeLabel, Dot: true, Bold: true,
	})
}

// iconButton is the canvas's 30px topbar control. Label names it for assistive
// technology and Tooltip says the same thing on hover.
func (a *App) iconButton(c *u.Context, p palette, icon *u.SVG, name string, fn func()) {
	if b := a.toolbarButton(c, p, icon, name); b.Clicked() {
		fn()
	}
}

// moreMenu holds the screens the canvas does not draw yet: builder, redundancy
// and the agent log. They stay reachable without putting four icons on a rail
// the canvas gives five.
func (a *App) moreMenu(c *u.Context, p palette) {
	l := a.language()
	b := a.toolbarButton(c, p, iconMore, i18n.T(l, i18n.ActionMore))
	b.PopoverMenuButton(func(m *u.Menu) {
		if m.Item(i18n.T(l, i18n.PaneBuilder)).Chosen() {
			a.panel = panelBuilder
		}
		if m.Item(i18n.T(l, i18n.PaneRedundancy)).Chosen() {
			a.panel = panelRedundancy
		}
		if m.Item(i18n.T(l, i18n.PaneLogs)).Chosen() {
			a.panel = panelLogs
			a.loadAudit()
		}
	})
}

func (a *App) strip(c *u.Context, p palette) {
	l := a.language()
	params := a.Sess.Params()
	state, _ := a.Sess.State()
	u.Row(c).Height(stripHeight).Shrink(0).FillWidth().Background(p.Sunken).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Gap(14).
		AlignItems(u.Center).Children(func() {
		u.Text(c, params.Addr).FontSize(typeCaption).Bold().TextColor(p.Text)
		separator(c)
		a.kv(c, p, "CA", fmt.Sprint(params.CA))
		a.kv(c, p, "K", fmt.Sprint(params.Profile.K))
		a.kv(c, p, "W", fmt.Sprint(params.Profile.W))
		a.kv(c, p, "T0", duration(params.Profile.T0))
		a.kv(c, p, "T1", duration(params.Profile.T1))
		tls := i18n.T(l, i18n.MCPOff)
		if params.Carrier.Kind == session.CarrierTLS {
			tls = i18n.T(l, i18n.MCPOn)
		}
		a.kv(c, p, "TLS", tls)
		u.Row(c).Grow(1).Basis(0)
		a.action(c, p, i18n.T(l, i18n.ActionInterrogate), a.interrogate)
		a.action(c, p, i18n.T(l, i18n.ActionClockSync), a.clockSync)
		a.recordAction(c, p, l)
		if state == session.Idle || state == session.Closed {
			a.action(c, p, i18n.T(l, i18n.ActionConnect), a.connect)
		} else {
			a.dangerAction(c, p, i18n.T(l, i18n.ActionDisconnect), a.disconnect)
		}
	})
}

// recordAction is the strip's record toggle. A recording belongs to the whole
// window, so it lives here rather than in a pane.
func (a *App) recordAction(c *u.Context, p palette, l i18n.Lang) {
	label := i18n.T(l, i18n.ActionRecord)
	if a.rec != nil {
		label = i18n.Tf(l, i18n.ActionStopRecord, a.rec.Frames())
	}
	if b := u.Button(c, label).Shrink(0); b.Clicked() {
		a.toggleRecord()
	}
}

func (a *App) kv(c *u.Context, p palette, k, v string) {
	readout(c, p, k, v, readoutStyle{
		LabelSize: typeLabel, ValueSize: typeData, BoldLabel: true,
	})
}

// separator is the canvas's 18px rule; the framework's Divider already draws
// the 1px line from the theme's border.
func separator(c *u.Context) {
	u.Divider(c).Height(18)
}

func (a *App) action(c *u.Context, p palette, label string, fn func()) {
	if b := u.Button(c, label).Shrink(0); b.Clicked() && !a.busy {
		a.busy = true
		go fn()
	}
}

// dangerAction is the disconnect button: the canvas outlines it in the error
// colour instead of filling it.
func (a *App) dangerAction(c *u.Context, p palette, label string, fn func()) {
	b := u.Button(c, label).Shrink(0).Border(1, p.Danger).TextColor(p.Danger)
	if b.Clicked() && !a.busy {
		a.busy = true
		go fn()
	}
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

func (a *App) telegrams(c *u.Context, p palette, rows []ledger.Row) {
	if len(rows) > visibleRows {
		rows = rows[len(rows)-visibleRows:]
	}
	u.Column(c).Role(u.RoleTable).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).
		ObserveInput(func(ev u.InputEvent) { a.ledgerKey(ev, rows) }).Children(func() {
		a.header(c, p)
		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for i, r := range rows {
					a.row(c, p, r, i)
				}
				// The selected row asked for the focus while it was built;
				// the next key goes there.
				a.focusRow = false
			})
		})
	})
}

func (a *App) header(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 8).Children(func() {
		a.cell(c, p, i18n.T(l, i18n.ColTime), colTime, true)
		a.cell(c, p, i18n.T(l, i18n.ColDir), colDir, true)
		a.cell(c, p, i18n.T(l, i18n.ColPath), colPath, true)
		a.cell(c, p, i18n.T(l, i18n.ColType), colType, true)
		a.cell(c, p, i18n.T(l, i18n.ColCause), colCause, true)
		a.cell(c, p, i18n.T(l, i18n.ColCA), colCA, true)
		a.cell(c, p, i18n.T(l, i18n.ColIOA), colIOA, true)
		a.cell(c, p, i18n.T(l, i18n.ColLength), colLen, true)
		u.Text(c, i18n.T(l, i18n.ColSummary)).FontSize(typeLabel).Bold().TextColor(p.TextMuted).Grow(1)
	})
}

// dataCell is the monospace twin of cell. The canvas sets addresses, type names,
// offsets, lengths and hex in the system monospaced face and keeps prose in the
// UI face, so a column that is machine-read is drawn with this one.
func (a *App) dataCell(c *u.Context, p palette, s string, width float32) {
	u.Text(c, s).Width(width).Shrink(0).SingleLine().Ellipsis("…").
		Font("monospace").FontSize(typeData).TextColor(p.Text)
}

func (a *App) cell(c *u.Context, p palette, s string, width float32, header bool) {
	t := u.Text(c, s).Width(width).Shrink(0).SingleLine().Ellipsis("…")
	if header {
		t.FontSize(typeLabel).Bold().TextColor(p.TextMuted)
		return
	}
	t.FontSize(typeData).TextColor(p.Text)
}

// ledgerKey moves the selection with the keyboard. It observes the input of the
// ledger, so it works while any row has the focus; Focus() on the new selected
// row carries the ring and scrolls it into view.
func (a *App) ledgerKey(ev u.InputEvent, rows []ledger.Row) {
	if ev.Kind != u.InputKeyDown || ev.Mods != 0 || len(rows) == 0 {
		return
	}
	at := -1
	for i, r := range rows {
		if r.Seq == a.selSeq {
			at = i
			break
		}
	}
	switch ev.Key {
	case u.KeyDown:
		if at < 0 {
			at = len(rows) - 1
		} else if at < len(rows)-1 {
			at++
		}
		a.selectRow(rows[at].Seq)
	case u.KeyUp:
		if at < 0 {
			at = len(rows) - 1
		} else if at > 0 {
			at--
		}
		a.selectRow(rows[at].Seq)
	case u.KeyHome:
		a.selectRow(rows[0].Seq)
	case u.KeyEnd:
		a.selectRow(rows[len(rows)-1].Seq)
	case u.KeyEnter:
		if at >= 0 {
			a.panel = panelDetail
		}
	}
}

func (a *App) selectRow(seq uint64) {
	a.selSeq = seq
	a.focusRow = true
}

func (a *App) row(c *u.Context, p palette, r ledger.Row, index int) {
	ink := p.Rx
	if r.Dir == ledger.Tx {
		ink = p.Tx
	}
	// A row is a button so it can be selected: the inspector opens on the frame
	// the operator clicked, and the detail page from its button.
	selected := a.selSeq == r.Seq
	pad := float32(8)
	if selected {
		// The bar takes the room the padding gives back, so the cells do not
		// move when the selection changes.
		pad = 8 - rowBar
	}
	btn := u.ButtonBase(c).Key(r.Seq).Role(u.RoleRow).AccessSelected(selected).
		Height(rowHeight).Shrink(0).FillWidth().Padding(0, 0).
		BorderWidth(0, 0, 1, 0).BorderColor(p.Hairline)
	// Zebra follows the displayed row, not the sequence: a filter can leave
	// only odd or only even sequences, and the canvas still alternates.
	if index%2 == 1 {
		btn = btn.Background(p.Sunken.Alpha(0.45))
	}
	if selected {
		btn = btn.Background(p.Selection)
		if a.focusRow {
			btn = btn.Focus()
		}
	}
	btn.Children(func() {
		if selected {
			u.Column(c).Width(rowBar).Height(rowHeight).Shrink(0).Background(p.Accent)
		}
		u.Row(c).Grow(1).Basis(0).Height(rowHeight).Padding(0, pad).Children(func() {
			a.dataCell(c, p, r.At.Format("15:04:05.000"), colTime)
			u.Text(c, r.Dir.String()).Width(colDir).Shrink(0).FontSize(typeLabel).Bold().TextColor(ink)
			a.dataCell(c, p, pathLabel(r.Path), colPath)
			a.typeBadge(c, p, r.Type)
			a.dataCell(c, p, r.Cause, colCause)
			a.dataCell(c, p, r.CA, colCA)
			a.dataCell(c, p, r.IOA, colIOA)
			a.dataCell(c, p, fmt.Sprint(r.Length), colLen)
			u.Text(c, r.Summary).FontSize(typeData).TextColor(p.TextMuted).Grow(1).SingleLine().Ellipsis("…")
		})
	})
	if btn.Clicked() {
		a.selSeq = r.Seq
	}
}

// typeBadge is the canvas's pill around the ASDU type. ui.Badge draws its own
// fill from the theme's text alpha and ignores Background/TextColor, so the
// shared pill is what keeps this one on surface-3.
func (a *App) typeBadge(c *u.Context, p palette, name string) {
	u.Row(c).Width(colType).Shrink(0).AlignItems(u.Center).Children(func() {
		pill(c, name, pillStyle{
			Ink: p.Text, BG: p.Pressed, Height: 18, PadX: 5, Radius: 4,
			Font: typeHint, Bold: true, Mono: true,
		})
	})
}

func (a *App) status(c *u.Context, p palette) {
	l := a.language()
	state, _ := a.Sess.State()
	errors, timeouts := a.resultCounts()
	params := a.Sess.Params()
	u.Row(c).Height(statusHeight).Shrink(0).FillWidth().Background(p.Panel).
		BorderWidth(1, 0, 0, 0).BorderColor(p.Hairline).Padding(0, 12).Gap(14).
		AlignItems(u.Center).Children(func() {
		if a.paused {
			a.statusChip(c, p, p.WarnInk, p.WarnBG, i18n.T(l, i18n.StatePaused))
		} else {
			a.statusChip(c, p, stateInk(state, p), p.Sunken, stateLabel(l, state))
		}
		separator(c)
		a.pair(c, p, i18n.T(l, i18n.StatusTxRx), fmt.Sprintf("%d / %d", a.Rows.Tx(), a.Rows.Rx()))
		a.pair(c, p, i18n.T(l, i18n.StatusErrors), fmt.Sprint(errors))
		a.pair(c, p, i18n.T(l, i18n.StatusTimeouts), fmt.Sprint(timeouts))
		separator(c)
		// The total is the list's own count, filtered or not, so a filter can
		// never make the window claim it holds fewer frames than it does.
		u.Text(c, i18n.Tf(l, i18n.StatusLedger, a.Rows.Len(), ledger.DefaultCapacity)).
			FontSize(typeLabel).TextColor(p.TextMuted)
		u.Text(c, i18n.Tf(l, i18n.StatusDropped, a.Rows.Dropped())).FontSize(typeLabel).TextColor(p.TextMuted)
		u.Row(c).Grow(1).Basis(0)
		// One line for whatever the operator needs told: a field that does not
		// parse, how a replay ended, the last connection error.
		if msg, bad := a.filterSummary(); msg != "" {
			ink := p.Warning
			if bad {
				ink = p.Danger
			}
			u.Text(c, msg).FontSize(typeLabel).TextColor(ink).SingleLine().Ellipsis("…")
		}
		u.Text(c, i18n.T(l, i18n.StatusUTC)).FontSize(typeLabel).TextColor(p.TextMuted)
		separator(c)
		u.Text(c, fmt.Sprintf("K %d · W %d", params.Profile.K, params.Profile.W)).
			FontSize(typeLabel).TextColor(p.TextMuted)
	})
}

// statusChip is the pill the status bar starts with. It takes a label and a
// pair rather than a state so the paused case can reuse it.
func (a *App) statusChip(c *u.Context, p palette, ink, bg u.Color, label string) {
	pill(c, label, pillStyle{
		Ink: ink, BG: bg, Height: 18, PadX: 7, Radius: 999,
		Font: typeLabel, Dot: true, Bold: true,
	})
}

// pair is one "label value" group in the status bar: the label muted, the value
// in the body colour.
func (a *App) pair(c *u.Context, p palette, label, value string) {
	readout(c, p, label, value, readoutStyle{
		LabelSize: typeLabel, ValueSize: typeLabel, BoldValue: true,
	})
}

// resultCounts reads the session's lifetime counters. The history is bounded;
// the status bar must not fall back to zero when it rolls.
func (a *App) resultCounts() (errors, timeouts uint64) {
	return a.Sess.ResultCounts()
}

// pathLabel renders the connection a frame came through. A single-plane session
// has no planes to tell apart, so the column says so once rather than pretending
// every frame came through an unnamed one.
func pathLabel(path string) string {
	if path == "" {
		return "—"
	}
	return path
}

func stateInk(s session.State, p palette) u.Color {
	switch s {
	case session.Ready:
		return p.Success
	case session.Degraded:
		return p.Warning
	case session.Closed:
		return p.Danger
	default:
		return p.TextMuted
	}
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
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err := a.Sess.Connect(ctx, a.Sess.Params())

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	} else {
		a.notice = ""
		a.connectedWith = a.setName
		// The session now decodes with this profile's field widths, so the filter
		// has to read frames the same way or its columns would drift.
		a.applyFilter()
	}
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}

func (a *App) disconnect() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a.mu.Lock()
	a.connectedWith = ""
	a.mu.Unlock()

	err := a.Sess.Disconnect(ctx)

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	}
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}

func (a *App) interrogate() {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	took, err := a.Sess.Interrogate(ctx)

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	} else {
		a.notice = i18n.Tf(a.language(), i18n.NoticeInterrogated, took.Milliseconds())
	}
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}

func (a *App) clockSync() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := a.Sess.ClockSync(ctx)

	a.mu.Lock()
	if err != nil {
		a.notice = err.Error()
	} else {
		a.notice = i18n.T(a.language(), i18n.NoticeClockSync)
	}
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}
