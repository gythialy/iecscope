package ui

// F10.1 and F10.2: an outstation in this process with a point table the
// operator edits, and the same process acting as a headless patrol master.
//
// The station is internal/sim's: g60870's outstation behind a listener, with the
// authored table applied to every session it serves. The patrol writes to a log
// file and reports three outcomes — clean, link never came up, points missing —
// which are the exit codes the command line uses for the same run.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/sim"
)

// simKinds is the palette of point kinds the editor offers, in the order the
// button cycles through them.
var simKinds = []station.ValueKind{
	station.KindSingle,
	station.KindDouble,
	station.KindStep,
	station.KindFloat,
	station.KindScaled,
	station.KindCounter,
	station.KindNormalized,
	station.KindBits,
}

// simKindName names one kind as the editor button shows it.
func simKindName(l i18n.Lang, k station.ValueKind) string {
	switch k {
	case station.KindSingle:
		return i18n.T(l, i18n.SimSingle)
	case station.KindDouble:
		return i18n.T(l, i18n.SimDouble)
	case station.KindStep:
		return i18n.T(l, i18n.SimStep)
	case station.KindFloat:
		return i18n.T(l, i18n.SimFloat)
	case station.KindScaled:
		return i18n.T(l, i18n.SimScaled)
	case station.KindCounter:
		return i18n.T(l, i18n.SimCounter)
	case station.KindNormalized:
		return i18n.T(l, i18n.SimNormalized)
	case station.KindBits:
		return i18n.T(l, i18n.SimBits)
	default:
		return k.String()
	}
}

// simForm is the outstation half of the pane.
type simForm struct {
	addr string
	ca   string

	ioa   string
	kind  int
	value string
	group string

	msg  string
	busy bool
}

// newSimForm starts the editor on the value an operator sets most, named in the
// language the window opens in. The text is form state from then on: a language
// switch does not rewrite what the operator typed.
func newSimForm() simForm {
	return simForm{
		addr: "127.0.0.1:2404", ca: "1",
		ioa: "100", value: i18n.T(i18n.Default, i18n.ValueOn), group: "1",
	}
}

// patrolForm is the patrol half of the pane.
type patrolForm struct {
	addr   string
	ca     string
	period string
	rounds string
	expect string
	log    string

	running bool
	cancel  context.CancelFunc
	report  sim.Report
	cycle   int
	done    bool
	msg     string
}

func newPatrolForm() patrolForm {
	return patrolForm{
		addr: "127.0.0.1:2404", ca: "1",
		period: "5", rounds: "0",
	}
}

// simulationPanel is the pane: the simulated station above, the patrol below.
func (a *App) simulationPanel(p palette) {
	l := a.language()
	u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100)), s.Padding(16, 18)).Children(func() {
		u.Column().Style(
			s.Width(520), s.NoShrink(true), s.Height(s.Percent(100)), s.MinHeight(0),
			s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Padding(14, 14), s.Gap(6),
		).Children(func() {
			u.Text(i18n.T(l, i18n.SimTitle)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.SimHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))

			redField(p, i18n.T(l, i18n.FieldListenAddr), a.textCell(&a.simF.addr, "sim.addr"))
			redField(p, i18n.T(l, i18n.FieldCA), a.textCell(&a.simF.ca, "sim.ca"))
			u.Row().Style(s.Height(30), s.NoShrink(true),
				s.Width(s.Percent(100))).Children(func() {
				if a.sim == nil {
					start := btn(i18n.T(l, i18n.ActionStartSim)).Style(s.NoShrink(true))
					start.OnClick(func() {
						if a.simF.busy {
							return
						}
						a.simF.busy = true
						go a.startSim()
					})
					return
				}
				stop := btn(i18n.T(l, i18n.ActionStopSim)).Style(s.NoShrink(true))
				stop.OnClick(func() {
					if a.simF.busy {
						return
					}
					a.simF.busy = true
					go a.stopSim()
				})
				u.Text(i18n.Tf(l, i18n.NoticeListening, a.sim.Addr())).Style(
					s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Success),
					s.SingleLine(true), s.Ellipsis("…"))
			})
			if msg := a.simMsg(); msg != "" {
				u.Text(msg).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
					s.SingleLine(true), s.Ellipsis("…"))
			}
			if a.sim != nil {
				st := a.sim.Stats()
				u.Text(i18n.Tf(l, i18n.SimStats,
					a.sim.Sessions(), a.sim.Served(), st.Recv, st.Sent, st.Changes)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted),
					s.SingleLine(true), s.Ellipsis("…"))
			}

			a.simEditor(p)
			a.simTable(p)
		})

		u.Row().Style(s.Width(16), s.NoShrink(true))
		a.patrolPanel(p)
	})
}

// simEditor is the row editor: an address, a kind, a value and a group. Editing
// a row that exists updates it, so the same four fields add and change.
func (a *App) simEditor(p palette) {
	l := a.language()
	u.Row().Style(s.Height(24), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(i18n.T(l, i18n.SimEditor)).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text("  "+i18n.T(l, i18n.SimEditorHint)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
	})
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text("IOA").Style(s.Width(40), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(a.textCell(&a.simF.ioa, "sim.ioa")).Style(s.Width(96), s.Height(28), s.NoShrink(true))
		u.Text(i18n.T(l, i18n.ColValue)).Style(s.Width(24), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(a.textCell(&a.simF.value, "sim.value")).Style(s.Width(96), s.Height(28), s.NoShrink(true))
		u.Text(i18n.T(l, i18n.FieldGroup)).Style(s.Width(24), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(a.textCell(&a.simF.group, "sim.group")).Style(s.Width(48), s.Height(28), s.NoShrink(true))
	})
	u.Row().Style(s.Height(30), s.NoShrink(true), s.MinHeight(30),
		s.Width(s.Percent(100))).Children(func() {
		kind := simKinds[a.simF.kind%len(simKinds)]
		cycle := btn(simKindName(l, kind)).Style(s.NoShrink(true))
		cycle.OnClick(func() { a.simF.kind = (a.simF.kind + 1) % len(simKinds) })
		add := btn(i18n.T(l, i18n.ActionAddPoint)).Style(s.NoShrink(true))
		add.OnClick(func() {
			if a.simF.busy {
				return
			}
			a.simF.busy = true
			go a.applyPoint()
		})
	})
}

// simTable lists the authored table; choosing a row loads it into the editor.
func (a *App) simTable(p palette) {
	points := []sim.Point(nil)
	if a.sim != nil {
		points = a.sim.Points()
	}
	l := a.language()
	u.Text(i18n.Tf(l, i18n.SimCount, len(points))).Style(
		s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
	if len(points) == 0 {
		u.Text(i18n.T(l, i18n.SimEmpty)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		return
	}
	u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		u.Column().Style(s.Width(s.Percent(100))).Children(func() {
			for _, point := range points {
				row := point
				btn := u.ButtonBase().Style(
					s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
					s.Padding(0, 6),
					s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline))
				btn.Children(func() {
					a.dataCell(p, fmt.Sprint(row.IOA), colIOA)
					u.Text(simKindName(l, row.Kind)).Style(
						s.FontSize(typeLabel), s.TextColor(p.TextMuted),
						s.Width(140), s.NoShrink(true), s.SingleLine(true),
						s.Ellipsis("…"))
					u.Text(sim.ValueString(row.Value)).Style(
						s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
						s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
					a.dataCell(p, i18n.Tf(l, i18n.CounterGroup, row.Group), 56)
				})
				btn.OnClick(func() {
					a.simF.ioa = strconv.FormatUint(uint64(row.IOA), 10)
					a.simF.value = sim.ValueString(row.Value)
					a.simF.group = strconv.Itoa(row.Group)
					for i, k := range simKinds {
						if k == row.Kind {
							a.simF.kind = i
						}
					}
					a.textCell(&a.simF.ioa, "sim.ioa").Set(a.simF.ioa)
					a.textCell(&a.simF.value, "sim.value").Set(a.simF.value)
					a.textCell(&a.simF.group, "sim.group").Set(a.simF.group)
				})
			}
		})
	})
}

// patrolPanel is F10.2's half: the target, the plan, and what the last run did.
func (a *App) patrolPanel(p palette) {
	l := a.language()
	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Padding(14, 14), s.Gap(6),
	).Children(func() {
		u.Text(i18n.T(l, i18n.PatrolTitle)).Style(
			s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text(i18n.T(l, i18n.PatrolHint)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))

		redField(p, i18n.T(l, i18n.FieldPatrolAddr), a.textCell(&a.patrol.addr, "patrol.addr"))
		redField(p, i18n.T(l, i18n.FieldCA), a.textCell(&a.patrol.ca, "patrol.ca"))
		redField(p, i18n.T(l, i18n.FieldPeriod), a.textCell(&a.patrol.period, "patrol.period"))
		redField(p, i18n.T(l, i18n.FieldRounds), a.textCell(&a.patrol.rounds, "patrol.rounds"))
		redField(p, i18n.T(l, i18n.FieldExpect), a.textCell(&a.patrol.expect, "patrol.expect"))
		redField(p, i18n.T(l, i18n.FieldLogPath), a.textCell(&a.patrol.log, "patrol.log"))

		u.Row().Style(s.Height(30), s.NoShrink(true),
			s.Width(s.Percent(100))).Children(func() {
			if !a.patrol.running {
				start := btn(i18n.T(l, i18n.ActionStartPatrol)).Style(s.NoShrink(true))
				start.OnClick(func() { a.startPatrol() })
				return
			}
			stop := btn(i18n.T(l, i18n.ActionStopPatrol)).Style(s.NoShrink(true))
			stop.OnClick(func() {
				if a.patrol.cancel != nil {
					a.patrol.cancel()
				}
			})
			u.Text(observableText(l, ObsPatrolState, a.patrol.cycle)).Description(ObsPatrolState).Style(
				s.FontSize(typeLabel), s.TextColor(p.Warning))
		})
		u.Text(i18n.T(l, i18n.PatrolExpect)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))

		if msg := a.patrol.msg; msg != "" {
			u.Text(msg).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
		}
		if a.patrol.done {
			ink := p.Success
			if a.patrol.report.Code != sim.ExitClean {
				ink = p.Danger
			}
			u.Text(a.patrol.report.String()).Style(
				s.FontSize(typeData), s.FontWeight(s.Bold), s.TextColor(ink))
			u.Text(observableText(l, ObsPatrolFailureLog, a.patrol.report.Deviations)).Description(ObsPatrolFailureLog).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
			u.Text(i18n.Tf(l, i18n.PatrolExitCode, a.patrol.report.Code)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
			if missing := a.patrol.report.Missing; len(missing) > 0 {
				u.Text(i18n.Tf(l, i18n.PatrolMissing, simIOAList(missing))).Style(
					s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Warning),
					s.SingleLine(true), s.Ellipsis("…"))
			}
		}
	})
}

// simIOAList renders the missing addresses of a patrol report.
func simIOAList(ioas []uint32) string {
	parts := make([]string, len(ioas))
	for i, ioa := range ioas {
		parts[i] = strconv.FormatUint(uint64(ioa), 10)
	}
	return strings.Join(parts, ",")
}

// endSim clears the pane's busy flag and asks for the frame that shows what the
// operation found. Every station operation ends here.
func (a *App) endSim() {
	// The flag is the goroutine's own: it is what waitIdle watches, and it has to
	// go false whether or not a frame has been drawn yet. Only the frame is
	// queued, because only a signal write has to be on the UI thread.
	a.mu.Lock()
	a.simF.busy = false
	a.mu.Unlock()
	a.redraw()
}

// simMsg reads the pane's one line under pendMu, the lock its writer takes.
func (a *App) simMsg() string {
	a.pendMu.Lock()
	defer a.pendMu.Unlock()
	return a.simF.msg
}

// simNotice puts one line of wording on the pane. pendMu is the lock the pane's
// fields are copied under; the window's own is not taken here, because the frame
// that draws the pane may hold it already.
func (a *App) simNotice(msg string) {
	a.pendMu.Lock()
	a.simF.msg = msg
	a.pendMu.Unlock()
}

// simNoticef is simNotice for a catalogue message: the language is read under
// the same lock that stores the line, so a switch mid-run cannot race it.
func (a *App) simNoticef(k i18n.Key, args ...any) {
	// The language is a signal: read on the caller's thread, before the goroutine
	// that will store the line.
	line := i18n.Tf(a.language(), k, args...)
	a.pendMu.Lock()
	a.simF.msg = line
	a.mu.Unlock()
}

// startSim starts the simulated outstation from the pane's fields.
func (a *App) startSim() {
	defer a.endSim()

	a.mu.Lock()
	ca, err := strconv.Atoi(a.simF.ca)
	if err != nil || ca < 1 || ca > 65535 {
		a.simF.msg = i18n.T(a.language(), i18n.ErrCA16)
		a.mu.Unlock()
		return
	}
	// The flow always starts with the row the editor describes: a station with
	// no points is refused by sim.Listen rather than served empty, which is
	// F10.1's "an explicit empty answer, not silence".
	point, perr := a.pointFromForm()
	addr := strings.TrimSpace(a.simF.addr)
	// The ceiling the settings page configured: a station serves at most that
	// many masters and refuses the next one by name.
	masters := a.global.MasterCeiling
	a.mu.Unlock()
	if perr != nil {
		a.simNotice(perr.Error())
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	o, err := sim.Listen(ctx, sim.Options{
		Addr:       addr,
		CA:         uint16(ca),
		Points:     []sim.Point{point},
		MaxMasters: masters,
	})
	if err != nil {
		cancel()
		a.simNotice(err.Error())
		return
	}

	a.mu.Lock()
	a.sim, a.simCancel = o, cancel
	a.simF.msg = ""
	// A patrol started from this pane defaults to the station this pane just
	// started, which is the self-loop F10.1 describes. The field and its cell
	// both move: the cell is what the input shows, and a field written alone
	// would be overwritten by the cell on the next flush.
	a.patrol.addr = o.Addr()
	patrolAddr := a.patrol.addr
	a.mu.Unlock()
	// The cell is written on the UI thread: this runs from the start's goroutine,
	// and a signal belongs to the main thread.
	if c := a.ctx; c != nil {
		c.Post(func() {
			if cell, ok := a.textCells["patrol.addr"]; ok {
				cell.Set(patrolAddr)
			}
		})
	}
}

// stopSim stops the simulated outstation. Closing it is the call that waits, so
// it runs with the station taken out of the state first and the lock released.
func (a *App) stopSim() {
	defer a.endSim()

	a.mu.Lock()
	o, cancel := a.sim, a.simCancel
	a.mu.Unlock()
	if o == nil {
		return
	}
	err := o.Close()
	if cancel != nil {
		cancel()
	}

	a.mu.Lock()
	a.sim, a.simCancel = nil, nil
	if err != nil {
		a.simF.msg = err.Error()
	} else {
		a.simF.msg = i18n.T(a.language(), i18n.NoticeSimStopped)
	}
	a.mu.Unlock()
}

// pointFromForm parses the editor into one row of the point table. Its callers
// hold the lock: it reads the text the frame draws.
func (a *App) pointFromForm() (sim.Point, error) {
	// The fields it reads are the ones flushCells copies under pendMu.
	a.pendMu.Lock()
	defer a.pendMu.Unlock()
	l := a.language()
	ioa, err := strconv.ParseUint(strings.TrimSpace(a.simF.ioa), 10, 32)
	if err != nil {
		return sim.Point{}, errors.New(i18n.T(l, i18n.ErrIOA))
	}
	group, err := strconv.Atoi(strings.TrimSpace(a.simF.group))
	if err != nil || group < 1 || group > station.GroupCount {
		return sim.Point{}, errors.New(i18n.Tf(l, i18n.ErrGroup, station.GroupCount))
	}
	kind := simKinds[a.simF.kind%len(simKinds)]
	value, err := sim.Value(kind, uint32(ioa), a.simF.value)
	if err != nil {
		return sim.Point{}, err
	}
	return sim.Point{IOA: uint32(ioa), Kind: kind, Value: value, Group: group}, nil
}

// applyPoint adds or updates the row the editor describes. The edit reaches the
// station without the lock — SetPoint pushes it into every live session — and the
// pane's line is written under it.
func (a *App) applyPoint() {
	defer a.endSim()

	a.mu.Lock()
	point, err := a.pointFromForm()
	out := a.sim
	a.mu.Unlock()
	switch {
	case err != nil:
		a.simNotice(err.Error())
		return
	case out == nil:
		a.simNoticef(i18n.ErrStartSimFirst)
		return
	}
	if err := out.SetPoint(point); err != nil {
		a.simNotice(err.Error())
		return
	}
	a.simNotice("")
}

// startPatrol starts a patrol run on its own goroutine and its own log file.
func (a *App) startPatrol() {
	if a.patrol.running {
		return
	}
	l := a.language()
	ca, err := strconv.Atoi(a.patrol.ca)
	if err != nil || ca < 1 || ca > 65535 {
		a.patrol.msg = i18n.T(l, i18n.ErrCA16)
		return
	}
	period, err := strconv.Atoi(a.patrol.period)
	if err != nil || period < 0 {
		a.patrol.msg = i18n.T(l, i18n.ErrPeriod)
		return
	}
	rounds, err := strconv.Atoi(a.patrol.rounds)
	if err != nil || rounds < 0 {
		a.patrol.msg = i18n.T(l, i18n.ErrRounds)
		return
	}
	expect, err := parseIOAList(l, a.patrol.expect)
	if err != nil {
		a.patrol.msg = err.Error()
		return
	}
	path := strings.TrimSpace(a.patrol.log)
	if path == "" {
		path = filepath.Join(os.TempDir(), fmt.Sprintf("iecscope-patrol-%s.log", time.Now().Format("20060102-150405")))
	}
	f, err := createLogFile(path)
	if err != nil {
		a.patrol.msg = err.Error()
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.patrol.cancel = cancel
	a.patrol.running = true
	a.patrol.cycle = 0
	a.patrol.done = false
	a.patrol.msg = ""
	a.patrol.log = path

	opts := sim.PatrolOptions{
		Addr:       strings.TrimSpace(a.patrol.addr),
		CA:         uint16(ca),
		Period:     time.Duration(period) * time.Second,
		Iterations: rounds,
		Expect:     expect,
		Log:        f,
		OnCycle: func(n int) {
			a.mu.Lock()
			a.patrol.cycle = n
			a.mu.Unlock()
			a.redraw()
		},
	}
	go func() {
		report, perr := sim.Patrol(ctx, opts)
		_ = f.Close()
		// The run wrote a log and reached its exit code; the pane's fields are
		// the only thing left, and they are written under the lock the frame
		// reads them with.
		a.mu.Lock()
		a.patrol.running = false
		a.patrol.done = true
		a.patrol.report = report
		if perr != nil {
			a.patrol.msg = perr.Error()
		}
		a.mu.Unlock()
		a.redraw()
	}()
}

// createLogFile creates the patrol log, remembering that a patrol is often the
// only writer a directory gets: the parent has to exist first.
func createLogFile(path string) (*os.File, error) {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	return os.Create(path)
}

// parseIOAList reads the comma-separated address list of the patrol form.
func parseIOAList(l i18n.Lang, text string) ([]uint32, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}
	parts := strings.Split(text, ",")
	out := make([]uint32, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return nil, errors.New(i18n.Tf(l, i18n.ErrNotAddr, part))
		}
		out = append(out, uint32(n))
	}
	return out, nil
}
