package ui

// What a station heard from its masters, and how the workspace draws it (S4.2,
// S4.3).
//
// The manager runs the station and reports each event; the window is the only
// party that can turn an event into a line an operator reads. Keeping the last
// event here rather than in the manager is what lets the pane stay a pure
// function of the window's state, the way every other pane is.

import (
	"errors"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"
	gstation "github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/objects"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// stationState is what one station said last.
type stationState struct {
	// answered is how many objects the newest interrogation answer carried, and
	// master is who asked. Zero means it has not answered one.
	answered int
	master   string
	// writes is the point a master last set, and who set it. Zero means none.
	write     uint32
	writeFrom string
	// ruleIOA is every point a rule has moved since this instance was opened
	// (S5.2). A set rather than one address: two rules on one period both fire
	// in a wake, and a single field would keep only the last one's address —
	// leaving the other point reading 规则 nowhere while it was in fact being
	// moved by a rule every period.
	ruleIOA map[uint32]bool
}

// heardFromStation records one event. It runs on the station's goroutine, so it
// takes the window's lock and asks for a frame rather than drawing.
func (a *App) heardFromStation(e instance.OutstationEvent) {
	a.stationMu.Lock()
	if a.station == nil {
		a.station = make(map[string]stationState)
	}
	st := a.station[e.InstanceID]
	if e.Interrogated > 0 {
		st.answered, st.master = e.Interrogated, e.Master
	}
	if e.Written != 0 {
		st.write, st.writeFrom = e.Written, e.Master
	}
	if e.Rule && e.RuleIOA != 0 {
		if st.ruleIOA == nil {
			st.ruleIOA = make(map[uint32]bool)
		}
		st.ruleIOA[e.RuleIOA] = true
	}
	a.station[e.InstanceID] = st
	a.stationMu.Unlock()
	a.redraw()
}

// stationAnswerLine is the workspace line S4.2 reads: what the newest answer
// carried and who asked for it. An instance that has not answered says so
// instead of drawing a zero.
func (a *App) stationAnswerLine(l i18n.Lang, id string) string {
	st := a.stationState(id)
	if st.answered == 0 {
		return i18n.T(l, i18n.OutstationNoAnswer)
	}
	return i18n.Tf(l, i18n.OutstationAnswered, st.master, st.answered)
}

// writeLabel names the master a point's value came from, for the points table's
// source column (S4.3). Empty when the station has not been written to.
func (a *App) writeLabel(l i18n.Lang, id string, ioa uint32) string {
	// A force is the station's own state, not an event, so it is read from the
	// running station rather than remembered here: a force outlives the frame
	// that set it.
	if a.instances.Forced(id, ioa) {
		return i18n.T(l, i18n.SourceForced)
	}
	st := a.stationState(id)
	// A rule outranks a master's write on the same point: the newer of the two
	// is what the value is now, and a rule fires on every period.
	if st.ruleIOA[ioa] {
		return i18n.T(l, i18n.SourceRule)
	}
	if st.write == 0 || st.write != ioa {
		return ""
	}
	return i18n.Tf(l, i18n.SourceMasterWrite, st.writeFrom)
}

// pointRows is the table the points pane draws: a station's own table when the
// open instance is one, and the session's objects otherwise.
//
// The two are not the same thing. A station has no session — answering a master
// is the station's work — so its values live in the simulator's table, which is
// what its masters read and write.
func (a *App) pointRows(sess *session.Session) []objects.Entry {
	if a.isStation(a.openID.Peek()) {
		if points := a.instances.StationPoints(a.openID.Peek()); points != nil {
			out := make([]objects.Entry, 0, len(points))
			for _, p := range points {
				out = append(out, objects.Entry{
					IOA:   p.IOA,
					Type:  monitorType(p.Kind),
					Value: sim.ValueString(p.Value),
				})
			}
			return out
		}
	}
	return sess.Objects().Snapshot()
}

// monitorType is the monitored type a station answers a point as. The mapping is
// the protocol's: a point's kind is what the wire calls its type.
func monitorType(kind gstation.ValueKind) iec.TypeID {
	switch kind {
	case gstation.KindSingle:
		return iec.MSPNA1
	case gstation.KindDouble:
		return iec.MDPNA1
	case gstation.KindStep:
		return iec.MSTNA1
	case gstation.KindBits:
		return iec.MBONA1
	case gstation.KindNormalized:
		return iec.MMENA1
	case gstation.KindScaled:
		return iec.MMENB1
	case gstation.KindFloat:
		return iec.MMENC1
	case gstation.KindCounter:
		return iec.MITNA1
	case gstation.KindPacked:
		return iec.MSPNA1
	}
	return iec.MSPNA1
}

// isStation reports whether id is a slave row: the only kind that answers
// masters, and so the only kind whose workspace shows the answer line.
func (a *App) isStation(id string) bool {
	if id == "" {
		return false
	}
	inst, err := a.instances.Get(id)
	if err != nil {
		return false
	}
	return inst.Spec.Role == instance.Slave
}

// stationLine draws the answer line above the points table. It is only drawn on
// a station's workspace: a master has no answers of its own to report.
func (a *App) stationLine(p palette, l i18n.Lang, id string, isStation bool) {
	if !isStation {
		return
	}
	u.Row().Style(s.Height(filterHeight), s.NoShrink(true),
		s.Width(s.Percent(100)), s.Padding(0, 14), s.Align(s.Center),
	).Children(func() {
		u.Text(a.stationAnswerLine(l, id)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true)).
			Tooltip(observableText(l, ObsOutstationAnswer))
	})
}

// forceCell is one row's force switch (F5.4, S11): a checkbox that pins the point
// when checked and lets its rule run again when cleared.
//
// A checkbox rather than two buttons: the state is the claim, and an operator
// reading a column of them sees which addresses are pinned without pressing
// anything. S11.2 watches exactly this checked state.
func (a *App) forceCell(p palette, l i18n.Lang, o objects.Entry) {
	// The pointer is the frame's storage for the box, so it has to outlive the
	// pass: a fresh local every frame loses the press before its notice, and a
	// checkbox that springs back is worse than no checkbox. It is keyed by
	// address and dropped with the instance, which is what keeps two rows from
	// sharing one value.
	// Key first, through the context: v0.11 refuses a Key chained after the
	// element's state has been read, and a Checkbox reads its own on build.
	// The box's accessible label is the reason S11.2 can find it at all:
	// Points.ForceLabel names "the force box of this row". The DI point's checked
	// state is separately watched by Points.DI1.Forced, which is the same box on
	// IOA 1 — the id goes on that one and only that one, because a per-row id
	// that every row shared would match five boxes at once.
	label := i18n.Tf(l, i18n.PointsForceLabel, o.IOA)
	cell := a.forceFlag(o.IOA)
	box := u.CheckboxBase(cell).Style(s.NoShrink(true)).
		Tooltip(observableText(l, ObsPointsForceLabel))
	box.Label(label)
	// S11.2 watches the DI point's checked state by name, not by position: the
	// id goes on the single-category point at IOA 1 so the step has one subject.
	if o.IOA == 1 && o.Type.Category() == iec.CatMonitor {
		box.Label(observableText(l, ObsPointsDI1Forced))
	}
	// The press reaches the station immediately, not through a queue: forceFlag
	// refreshes the box from the station every frame, so a deferred write would
	// run after that refresh and see nothing to do. The watch is made with the
	// cell, once, so it is not added again on every rebuild.
	a.forceWatch(cell, o)
}

// forceFlag is the persistent bool one point's checkbox is bound to. It is read
// from the station each frame so the box shows the station's answer, not a copy
// that drifts when a master or a rule changes the force.
//
// No lock: this runs inside a frame, and the frame already holds it (see the
// package comment in panels.go). Taking it again deadlocks the frame against
// itself.
// forceFix is one force box waiting to be brought in line with the station.
type forceFix struct {
	cell *u.Signal[bool]
	want bool
}

// stationSync writes the force boxes the station moved: called from the frame
// loop, where a signal may be written.
func (a *App) stationSync() {
	if len(a.forcePending) == 0 {
		return
	}
	fixes := a.forcePending
	a.forcePending = nil
	for _, f := range fixes {
		if f.cell.Peek() != f.want {
			f.cell.Set(f.want)
		}
	}
}

// forceWatch carries a force box's press to the station, once per box.
func (a *App) forceWatch(cell *u.Signal[bool], o objects.Entry) {
	if a.forceWatchd == nil {
		a.forceWatchd = map[uint32]bool{}
	}
	if a.forceWatchd[o.IOA] {
		return
	}
	a.forceWatchd[o.IOA] = true
	u.Watch(func() bool { return cell.Get() }, func(v, prev bool) {
		if v != prev {
			a.setForce(o, v)
		}
	})
}

func (a *App) forceFlag(ioa uint32) *u.Signal[bool] {
	if a.forceBoxes == nil || a.forceBoxes.instance != a.openID.Peek() {
		a.forceBoxes = &forceBoxSet{instance: a.openID.Peek(), flags: map[uint32]*u.Signal[bool]{}}
	}
	forced := a.instances.Forced(a.openID.Peek(), ioa)
	if cell, ok := a.forceBoxes.flags[ioa]; ok {
		// The station is the truth, not the box: a master or a rule can move a
		// force between frames, and a copy that drifted would show the wrong
		// claim. The cell is brought in line by stationSync, on the frame, because
		// a write here would be a write in a view's body.
		if cell.Peek() != forced {
			a.forcePending = append(a.forcePending, forceFix{cell: cell, want: forced})
		}
		return cell
	}
	cell := u.NewSignal(forced)
	a.forceBoxes.flags[ioa] = cell
	return cell
}

// forceBoxSet is the per-instance storage for the force checkboxes. A value
// belongs to one address on one instance; the set is replaced when the window
// opens another instance, so nothing carries across.
type forceBoxSet struct {
	instance string
	flags    map[uint32]*u.Signal[bool]
}

// setForce applies one checkbox press.
func (a *App) setForce(o objects.Entry, on bool) {
	if on {
		if err := a.forceValue(o); err != nil {
			a.notice = err.Error()
		}
	} else {
		if err := a.instances.Release(a.openID.Get(), o.IOA); err != nil {
			a.notice = err.Error()
		}
	}
	a.redraw()
}

// forceValue pins one point to the value it already holds: the operator's next
// move is to type a new one, and a force that first changed the value would take
// the point away from them for the length of a keystroke.
func (a *App) forceValue(o objects.Entry) error {
	value, err := objectForEntry(o)
	if err != nil {
		return err
	}
	return a.instances.Force(a.openID.Get(), o.IOA, value)
}

// objectForEntry turns one row of the points table back into the object the
// station holds: a value is a string on screen and a typed object on the wire.
//
// The parsing is the simulator's own — the same function that renders a value
// renders it back — so a force cannot disagree with what the row showed. A value
// the type cannot hold is refused rather than guessed at: a force that silently
// wrote a zero would be a force that lied about what it pinned.
func objectForEntry(o objects.Entry) (iec.Object, error) {
	kind := kindOfType(o.Type)
	if kind == 0 {
		return nil, errors.New(i18n.T(i18n.Default, i18n.ErrForceValue))
	}
	v, err := sim.Value(kind, o.IOA, o.Value)
	if err != nil {
		return nil, errors.New(i18n.T(i18n.Default, i18n.ErrForceValue))
	}
	obj, ok := v.(iec.Object)
	if !ok {
		return nil, errors.New(i18n.T(i18n.Default, i18n.ErrForceValue))
	}
	return obj, nil
}

// kindOfType is the monitor kind a type answers as, which is what the
// simulator's parser wants.
func kindOfType(t iec.TypeID) gstation.ValueKind {
	switch t {
	case iec.MSPNA1:
		return gstation.KindSingle
	case iec.MDPNA1:
		return gstation.KindDouble
	case iec.MSTNA1:
		return gstation.KindStep
	case iec.MBONA1:
		return gstation.KindBits
	case iec.MMENA1:
		return gstation.KindNormalized
	case iec.MMENB1:
		return gstation.KindScaled
	case iec.MMENC1:
		return gstation.KindFloat
	case iec.MITNA1:
		return gstation.KindCounter
	}
	return 0
}
