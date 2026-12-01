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

	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/ledger"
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

	// Sets is the parameter set store; nil when the config directory could not
	// be opened, in which case the section says so instead of pretending.
	Sets     *configStore
	setName  string
	setItems []configItem
	setMsg   string
	armed    string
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
		Rows: rows, Sess: s, Sets: sets,
		form: newConnectForm(), cmd: newCommandForm(), replay: newReplayState(),
		files: filetransfer.New(nil), file: newFileForm(),
		red: newRedundancyForm(), simF: newSimForm(), patrol: newPatrolForm(),
	}
	a.refreshSets()
	return a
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
					a.connectPanel(c, p)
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
				default:
					a.filterbar(c, p)
					a.telegrams(c, p)
				}
			})
		})
		a.status(c, p)
	})
}

func (a *App) topbar(c *u.Context, p palette) {
	state, reason := a.Sess.State()
	u.Row(c).Height(topbarHeight).Shrink(0).FillWidth().Background(p.Panel).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
		u.Text(c, "iecscope").FontSize(typeTitle).Bold().TextColor(p.Text)
		u.Text(c, " · IEC 60870-5-104 测试器").FontSize(typeLabel).TextColor(p.TextMuted)
		u.Row(c).Grow(1).Basis(0)
		u.Text(c, state.String()).FontSize(typeLabel).Bold().TextColor(stateInk(state, p))
		if reason != "" {
			u.Text(c, reason).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
		}
		// The record toggle lives here because a recording belongs to the whole
		// window, not to one panel: it keeps running while the operator is in the
		// object table or the command centre.
		recordLabel := "录制"
		if a.rec != nil {
			recordLabel = fmt.Sprintf("停止 · %d", a.rec.Frames())
		}
		if b := u.Button(c, recordLabel).Shrink(0); b.Clicked() {
			a.toggleRecord()
		}
		if b := u.Button(c, themeLabel(a.Dark)).Shrink(0); b.Clicked() {
			a.Dark = !a.Dark
		}
	})
}

func (a *App) strip(c *u.Context, p palette) {
	params := a.Sess.Params()
	u.Row(c).Height(stripHeight).Shrink(0).FillWidth().Background(p.Sunken).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
		u.Text(c, params.Addr).FontSize(typeData).Bold().TextColor(p.Text)
		a.kv(c, p, "CA", fmt.Sprint(params.CA))
		a.kv(c, p, "K", fmt.Sprint(params.Profile.K))
		a.kv(c, p, "W", fmt.Sprint(params.Profile.W))
		a.kv(c, p, "T0", duration(params.Profile.T0))
		a.kv(c, p, "T1", duration(params.Profile.T1))
		u.Row(c).Grow(1).Basis(0)
		a.action(c, p, "总召", a.interrogate)
		a.action(c, p, "时钟同步", a.clockSync)
		if state, _ := a.Sess.State(); state == session.Idle || state == session.Closed {
			a.action(c, p, "连接", a.connect)
		} else {
			a.action(c, p, "断开", a.disconnect)
		}
	})
}

func (a *App) kv(c *u.Context, p palette, k, v string) {
	// Sibling text runs sit flush and a trailing space is trimmed, so the gap
	// between two pairs has to be drawn ink inside the run.
	u.Row(c).Shrink(0).Children(func() {
		u.Text(c, " "+k+" ").FontSize(typeLabel).Bold().TextColor(p.TextMuted)
		u.Text(c, v+"  ·").FontSize(typeData).TextColor(p.Text)
	})
}

func (a *App) action(c *u.Context, p palette, label string, fn func()) {
	if b := u.Button(c, label).Shrink(0); b.Clicked() && !a.busy {
		a.busy = true
		go fn()
	}
}

func (a *App) telegrams(c *u.Context, p palette) {
	rows := a.Rows.Snapshot()
	if len(rows) > visibleRows {
		rows = rows[len(rows)-visibleRows:]
	}
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).Children(func() {
		a.header(c, p)
		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for _, r := range rows {
					a.row(c, p, r)
				}
			})
		})
	})
}

func (a *App) header(c *u.Context, p palette) {
	u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 8).Children(func() {
		a.cell(c, p, "时间", colTime, true)
		a.cell(c, p, "向", colDir, true)
		a.cell(c, p, "链路", colPath, true)
		a.cell(c, p, "类型", colType, true)
		a.cell(c, p, "COT", colCause, true)
		a.cell(c, p, "CA", colCA, true)
		a.cell(c, p, "IOA", colIOA, true)
		a.cell(c, p, "长度", colLen, true)
		u.Text(c, "摘要").FontSize(typeLabel).Bold().TextColor(p.TextMuted).Grow(1)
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

func (a *App) row(c *u.Context, p palette, r ledger.Row) {
	ink := p.Rx
	if r.Dir == ledger.Tx {
		ink = p.Tx
	}
	// A row is a button so it can be selected: the detail panel opens on the
	// frame the operator clicked, not only on the newest one.
	btn := u.ButtonBase(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 8).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline)
	if a.selSeq == r.Seq {
		btn = btn.Background(p.Selection)
	}
	btn.Children(func() {
		a.dataCell(c, p, r.At.Format("15:04:05.000"), colTime)
		u.Text(c, r.Dir.String()).Width(colDir).Shrink(0).FontSize(typeLabel).Bold().TextColor(ink)
		a.dataCell(c, p, pathLabel(r.Path), colPath)
		a.dataCell(c, p, r.Type, colType)
		a.dataCell(c, p, r.Cause, colCause)
		a.dataCell(c, p, r.CA, colCA)
		a.dataCell(c, p, r.IOA, colIOA)
		a.dataCell(c, p, fmt.Sprint(r.Length), colLen)
		u.Text(c, r.Summary).FontSize(typeData).TextColor(p.TextMuted).Grow(1).SingleLine().Ellipsis("…")
	})
	if btn.Clicked() {
		a.selSeq = r.Seq
		a.panel = panelDetail
	}
}

func (a *App) status(c *u.Context, p palette) {
	state, _ := a.Sess.State()
	u.Row(c).Height(statusHeight).Shrink(0).FillWidth().Background(p.Panel).
		BorderWidth(1, 0, 0, 0).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
		u.Text(c, state.String()).FontSize(typeLabel).TextColor(stateInk(state, p))
		// The total is the list's own count, filtered or not, so a filter can
		// never make the window claim it holds fewer frames than it does.
		u.Text(c, fmt.Sprintf("账本 %d / %d", a.Rows.Len(), ledger.DefaultCapacity)).
			FontSize(typeLabel).TextColor(p.TextMuted)
		u.Text(c, fmt.Sprintf("丢弃 %d", a.Rows.Dropped())).FontSize(typeLabel).TextColor(p.TextMuted)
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
		u.Text(c, "时标 UTC").FontSize(typeLabel).TextColor(p.TextMuted)
	})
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

func themeLabel(dark bool) string {
	if dark {
		return "浅色"
	}
	return "深色"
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
		a.notice = fmt.Sprintf("总召完成 · %d ms", took.Milliseconds())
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
		a.notice = "时钟同步完成"
	}
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}
