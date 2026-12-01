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
func (a *App) simulationPanel(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(16, 18).Children(func() {
		u.Column(c).Width(520).Shrink(0).FillHeight().MinHeight(0).Background(p.Panel).
			BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Padding(14, 14).Gap(6).Children(func() {
			u.Text(c, i18n.T(l, i18n.SimTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Text(c, i18n.T(l, i18n.SimHint)).
				FontSize(typeLabel).TextColor(p.TextMuted)

			redField(c, p, i18n.T(l, i18n.FieldListenAddr), &a.simF.addr)
			redField(c, p, i18n.T(l, i18n.FieldCA), &a.simF.ca)
			u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
				if a.sim == nil {
					if b := u.Button(c, i18n.T(l, i18n.ActionStartSim)).Shrink(0); b.Clicked() && !a.simF.busy {
						a.simF.busy = true
						go a.startSim()
					}
					return
				}
				if b := u.Button(c, i18n.T(l, i18n.ActionStopSim)).Shrink(0); b.Clicked() && !a.simF.busy {
					a.simF.busy = true
					go a.stopSim()
				}
				u.Text(c, i18n.Tf(l, i18n.NoticeListening, a.sim.Addr())).Font("monospace").FontSize(typeData).
					TextColor(p.Success).SingleLine().Ellipsis("…")
			})
			if msg := a.simF.msg; msg != "" {
				u.Text(c, msg).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			}
			if a.sim != nil {
				st := a.sim.Stats()
				u.Text(c, i18n.Tf(l, i18n.SimStats,
					a.sim.Sessions(), a.sim.Served(), st.Recv, st.Sent, st.Changes)).
					FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
			}

			a.simEditor(c, p)
			a.simTable(c, p)
		})

		u.Row(c).Width(16).Shrink(0)
		a.patrolPanel(c, p)
	})
}

// simEditor is the row editor: an address, a kind, a value and a group. Editing
// a row that exists updates it, so the same four fields add and change.
func (a *App) simEditor(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Height(24).Shrink(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, i18n.SimEditor)).FontSize(typeLabel).Bold().TextColor(p.Text)
		u.Text(c, "  "+i18n.T(l, i18n.SimEditorHint)).FontSize(typeLabel).TextColor(p.TextMuted)
	})
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "IOA").Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.simF.ioa).Width(96).Height(28)
		u.Text(c, i18n.T(l, i18n.ColValue)).Width(24).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.simF.value).Width(96).Height(28)
		u.Text(c, i18n.T(l, i18n.FieldGroup)).Width(24).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.simF.group).Width(48).Height(28)
	})
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		kind := simKinds[a.simF.kind%len(simKinds)]
		if b := u.Button(c, simKindName(l, kind)).Shrink(0); b.Clicked() {
			a.simF.kind = (a.simF.kind + 1) % len(simKinds)
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionAddPoint)).Shrink(0); b.Clicked() && !a.simF.busy {
			a.simF.busy = true
			go a.applyPoint()
		}
	})
}

// simTable lists the authored table; choosing a row loads it into the editor.
func (a *App) simTable(c *u.Context, p palette) {
	points := []sim.Point(nil)
	if a.sim != nil {
		points = a.sim.Points()
	}
	l := a.language()
	u.Text(c, i18n.Tf(l, i18n.SimCount, len(points))).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
	if len(points) == 0 {
		u.Text(c, i18n.T(l, i18n.SimEmpty)).
			FontSize(typeLabel).TextColor(p.TextMuted)
		return
	}
	u.Scroll(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		u.Column(c).FillWidth().Children(func() {
			for _, point := range points {
				row := point
				btn := u.ButtonBase(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 6).
					BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Children(func() {
					a.dataCell(c, p, fmt.Sprint(row.IOA), colIOA)
					u.Text(c, simKindName(l, row.Kind)).FontSize(typeLabel).TextColor(p.TextMuted).
						Width(140).Shrink(0).SingleLine().Ellipsis("…")
					u.Text(c, sim.ValueString(row.Value)).Font("monospace").FontSize(typeData).
						TextColor(p.Text).Grow(1).SingleLine().Ellipsis("…")
					a.dataCell(c, p, i18n.Tf(l, i18n.CounterGroup, row.Group), 56)
				})
				if btn.Clicked() {
					a.simF.ioa = strconv.FormatUint(uint64(row.IOA), 10)
					a.simF.value = sim.ValueString(row.Value)
					a.simF.group = strconv.Itoa(row.Group)
					for i, k := range simKinds {
						if k == row.Kind {
							a.simF.kind = i
						}
					}
				}
			}
		})
	})
}

// patrolPanel is F10.2's half: the target, the plan, and what the last run did.
func (a *App) patrolPanel(c *u.Context, p palette) {
	l := a.language()
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).
		BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Padding(14, 14).Gap(6).Children(func() {
		u.Text(c, i18n.T(l, i18n.PatrolTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
		u.Text(c, i18n.T(l, i18n.PatrolHint)).FontSize(typeLabel).TextColor(p.TextMuted)

		redField(c, p, i18n.T(l, i18n.FieldPatrolAddr), &a.patrol.addr)
		redField(c, p, i18n.T(l, i18n.FieldCA), &a.patrol.ca)
		redField(c, p, i18n.T(l, i18n.FieldPeriod), &a.patrol.period)
		redField(c, p, i18n.T(l, i18n.FieldRounds), &a.patrol.rounds)
		redField(c, p, i18n.T(l, i18n.FieldExpect), &a.patrol.expect)
		redField(c, p, i18n.T(l, i18n.FieldLogPath), &a.patrol.log)

		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			if !a.patrol.running {
				if b := u.Button(c, i18n.T(l, i18n.ActionStartPatrol)).Shrink(0); b.Clicked() {
					a.startPatrol()
				}
				return
			}
			if b := u.Button(c, i18n.T(l, i18n.ActionStopPatrol)).Shrink(0); b.Clicked() {
				if a.patrol.cancel != nil {
					a.patrol.cancel()
				}
			}
			u.Text(c, i18n.T(l, i18n.PatrolRunning)).FontSize(typeLabel).TextColor(p.Warning)
		})
		u.Text(c, i18n.T(l, i18n.PatrolExpect)).
			FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")

		if msg := a.patrol.msg; msg != "" {
			u.Text(c, msg).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
		}
		if a.patrol.done {
			ink := p.Success
			if a.patrol.report.Code != sim.ExitClean {
				ink = p.Danger
			}
			u.Text(c, a.patrol.report.String()).FontSize(typeData).Bold().TextColor(ink)
			u.Text(c, i18n.Tf(l, i18n.PatrolExitCode, a.patrol.report.Code)).
				FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
			if missing := a.patrol.report.Missing; len(missing) > 0 {
				u.Text(c, i18n.Tf(l, i18n.PatrolMissing, simIOAList(missing))).Font("monospace").FontSize(typeData).
					TextColor(p.Warning).SingleLine().Ellipsis("…")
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
	a.mu.Lock()
	a.simF.busy = false
	a.mu.Unlock()
	a.redraw()
}

// simNotice puts one line of wording on the pane, under the lock.
func (a *App) simNotice(msg string) {
	a.mu.Lock()
	a.simF.msg = msg
	a.mu.Unlock()
}

// simNoticef is simNotice for a catalogue message: the language is read under
// the same lock that stores the line, so a switch mid-run cannot race it.
func (a *App) simNoticef(k i18n.Key, args ...any) {
	a.mu.Lock()
	a.simF.msg = i18n.Tf(a.language(), k, args...)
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
	a.mu.Unlock()
	if perr != nil {
		a.simNotice(perr.Error())
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	o, err := sim.Listen(ctx, sim.Options{
		Addr:   addr,
		CA:     uint16(ca),
		Points: []sim.Point{point},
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
	// started, which is the self-loop F10.1 describes.
	a.patrol.addr = o.Addr()
	a.mu.Unlock()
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
