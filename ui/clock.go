package ui

// The clock drawer of S20 (F4.3): one master link's C_CS_NA_1 exchange, written
// and read back.
//
// A clock exchange is a write and a read of the same message. The master sends
// C_CS_NA_1 with a CP56Time2a tag; the station compares it with its own clock,
// answers with a confirmation and, depending on its policy, either adjusts the
// clock or only records the deviation. The answer carries the tag, not the
// station's clock, so the deviation a window can show is the one the station
// computed: this drawer reads it back from the simulated station it runs. A
// station across the network fills the answer in with its own clock instead,
// and that reading is used when it differs from what was sent.
//
// Nothing here waits for time to pass: the station clock is whatever was
// injected into the simulator, so a three-minute offset is a value the test
// sets, and convergence is measured after one or two exchanges, not slept
// through.

import (
	"context"
	"errors"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
)

const (
	// clockRounds is how many C_CS_NA_1 exchanges a synchronisation may take:
	// one to write this machine's clock, one to read the deviation back. The
	// contract allows two.
	clockRounds = 2
	// clockSlack is the deviation a synchronisation accepts as converged: the
	// contract's 500 ms, which absorbs one echo round of CP56Time2a's
	// millisecond resolution.
	clockSlack = 500 * time.Millisecond
	// clockTimeout bounds one exchange the way the session's other commands
	// are bounded. T1 on the link is shorter; this is the outer guard.
	clockTimeout = 15 * time.Second
	// clockDrawerW is the drawer's width: the instance drawer's rail, so a
	// drawer in this window is one width.
	clockDrawerW = inspectorWide
	// clockStampLayout is how a station's time is written. The contract's
	// sample is 2026-12-10 18:30:00: seconds, no zone, local time.
	clockStampLayout = "2006-01-02 15:04:05"
)

// errNoClockLink is the drawer's answer when there is nothing to exchange with.
var errNoClockLink = errors.New("no link to the station")

// clockForm is the clock drawer's state.
type clockForm struct {
	// openCell mounts the drawer: it is opened from the toolbar, after the
	// workspace body ran, so the open flag alone could not redraw it. The
	// dialog writes it back to false when Escape or a press outside closes it.
	openCell *u.Signal[bool]

	// rounds is how many exchanges the last synchronisation took, syncDev the
	// deviation it settled at, and syncLine the line they draw.
	rounds   int
	syncDev  time.Duration
	syncLine string

	// station is the station's own reading from the last read, dev how far it
	// is from this machine's clock, and readLine the line they draw.
	station  time.Time
	dev      time.Duration
	readLine string

	// err is the last refusal, drawn in the danger colour. The result line
	// carries the same words: the contract watches the line.
	err string
}

// newClockForm makes the drawer's state with its cell, so the window that owns
// it has one from the first frame.
func newClockForm() clockForm {
	return clockForm{openCell: u.NewSignal(false)}
}

// openClock shows the drawer.
func (a *App) openClock() {
	if a.clock.openCell == nil {
		a.clock.openCell = u.NewSignal(false)
	}
	a.clock.openCell.Set(true)
	a.bump()
}

// closeClock hides it.
func (a *App) closeClock() {
	if a.clock.openCell != nil {
		a.clock.openCell.Set(false)
	}
}

// clockStamp writes a time the way the contract's sample does.
func clockStamp(t time.Time) string { return t.Format(clockStampLayout) }

// absDuration is the distance of d from zero, sign dropped.
func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

// clockSync writes this machine's clock to the station over the session's
// C_CS_NA_1 path, and keeps writing until the deviation the station reports is
// inside the contract's 500 ms or the two allowed rounds are spent.
//
// It runs off the UI thread: the exchange waits for an answer, and a window
// that waited with it would stop drawing.
func (a *App) clockSync() {
	defer a.setBusy(false)

	a.mu.Lock()
	sess := a.link()
	st := a.sim
	l := a.language()
	a.mu.Unlock()

	if sess == nil {
		a.clockFailed(true, errNoClockLink)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), clockTimeout)
	defer cancel()

	rounds, dev := 0, time.Duration(0)
	for rounds < clockRounds {
		sent := time.Now()
		if err := sess.ClockSync(ctx); err != nil {
			a.clockFailed(true, err)
			return
		}
		rounds++
		if st != nil {
			// What the station compared: its clock against what we sent.
			dev = st.LastClock().Deviation
		} else {
			// Nothing on this side can read the station's clock. After the
			// write, one round trip is the most the residual error can be.
			dev = time.Since(sent)
		}
		if absDuration(dev) <= clockSlack {
			break
		}
	}

	a.mu.Lock()
	a.clock.rounds, a.clock.syncDev = rounds, dev
	a.clock.syncLine = observableText(l, ObsClockSyncResult, dev.Milliseconds())
	a.clock.err = ""
	a.mu.Unlock()
	a.redraw()
}

// readClock asks the station for its clock and puts its reading beside this
// machine's. The C_CS_NA_1 request is the same one the write sends; the station
// answers it and records the deviation. It runs off the UI thread for the same
// reason clockSync does.
func (a *App) readClock() {
	defer a.setBusy(false)

	a.mu.Lock()
	sess := a.link()
	st := a.sim
	l := a.language()
	a.mu.Unlock()

	if sess == nil {
		a.clockFailed(false, errNoClockLink)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), clockTimeout)
	defer cancel()

	sent := time.Now()
	ans, err := sess.ReadClock(ctx, sent)
	if err != nil {
		a.clockFailed(false, err)
		return
	}

	station, dev := time.Time{}, time.Duration(0)
	if st != nil {
		// The station we run knows its own clock even though its answer only
		// echoes ours.
		if res := st.LastClock(); !res.Now.IsZero() {
			station, dev = res.Now, res.Deviation
		}
	}
	if station.IsZero() {
		// A station that fills the answer in with its own clock: that reading
		// is the station's, unless it is exactly what was sent (an echo).
		if obj, ok := clockAnswer(ans); ok && !obj.T.At.Equal(sent) {
			station = obj.T.At
			dev = time.Until(station)
		}
	}

	a.mu.Lock()
	if station.IsZero() {
		a.clock.readLine = i18n.T(l, i18n.ClockNoRead)
		a.clock.err = ""
	} else {
		a.clock.station, a.clock.dev = station, dev
		a.clock.readLine = observableText(l, ObsClockReadResult, clockStamp(station), dev.Milliseconds())
		a.clock.err = ""
	}
	a.mu.Unlock()
	a.redraw()
}

// clockAnswer is the clock object an answer carries, if it carries one.
func clockAnswer(a *iec.ASDU) (*iec.ClockSync, bool) {
	if a == nil || len(a.Objects) != 1 {
		return nil, false
	}
	obj, ok := a.Objects[0].(*iec.ClockSync)
	return obj, ok
}

// clockFailed puts a refusal on the line the step watches, in the contract's
// own words: the COT cause the station answered with.
func (a *App) clockFailed(write bool, err error) {
	line := err.Error()
	a.mu.Lock()
	if write {
		a.clock.syncLine = line
	} else {
		a.clock.readLine = line
	}
	a.clock.err = line
	a.mu.Unlock()
	a.redraw()
}

// clockDrawer is the drawer itself: a right-edge sheet over the workspace,
// mounted as a DialogBase overlay (unlike the settings window, which is a
// real child window) from the workspace body, so a press on the toolbar can
// open it after the body ran.
func (a *App) clockDrawer(p palette) {
	if a.clock.openCell == nil {
		return
	}
	l := a.language()
	u.DialogBase(a.clock.openCell, func(back, panel u.Element) {
		// The dialog centres its panel; a drawer sits on the right edge and
		// runs the full height, so both are overridden here.
		back.Style(s.Justify(s.End), s.Padding(0))
		drawerPanel(p, panel,
			s.Width(clockDrawerW), s.MaxWidth(clockDrawerW),
			s.Padding(16, 18), s.Gap(10))

		u.Row().Style(s.Width(s.Percent(100)), s.NoShrink(true),
			s.Gap(8), s.Align(s.Center)).Children(func() {
			u.Text(i18n.T(l, i18n.ClockTitle)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Row().Style(s.Grow(1), s.Basis(0))
			close := closeButton("×")
			close.OnClick(func() { a.closeClock() })
		})

		// The station's own reading, once a read has brought one: the time it
		// holds, which is the half of S20.2's line the answer cannot carry.
		u.Text(func() string {
			a.mu.Lock()
			st := a.clock.station
			a.mu.Unlock()
			if st.IsZero() {
				return "—"
			}
			return clockStamp(st)
		}).Style(s.Font("monospace"), s.FontSize(typeData),
			s.TextColor(p.Text), s.SingleLine(true))

		formRow(s.Width(s.Percent(100)), s.Gap(8)).Children(func() {
			write := btn(i18n.T(l, i18n.ActionClockWrite)).Style(s.NoShrink(true))
			write.Disabled(func() bool { return a.busyNow() })
			write.OnClick(func() {
				if a.busyNow() {
					return
				}
				a.setBusy(true)
				go a.clockSync()
			})
			read := btn(i18n.T(l, i18n.ActionClockRead)).Style(s.NoShrink(true))
			read.Disabled(func() bool { return a.busyNow() })
			read.OnClick(func() {
				if a.busyNow() {
					return
				}
				a.setBusy(true)
				go a.readClock()
			})
		})

		// The two lines the contract watches. The id rides the description:
		// the visible words are the deviation, and a label would replace them.
		u.DynamicOn(func() int { return a.tick.Get() }, func(int) {
			// Snapshot under the lock: the sync/read goroutines write these
			// fields under mu, and a bare read here races them (race gate).
			a.mu.Lock()
			syncLine, readLine, clockErr := a.clock.syncLine, a.clock.readLine, a.clock.err
			a.mu.Unlock()
			for _, line := range []struct {
				id   string
				text string
			}{
				{ObsClockSyncResult, syncLine},
				{ObsClockReadResult, readLine},
			} {
				text := line.text
				if text == "" {
					text = "—"
				}
				ink := p.TextMuted
				if clockErr != "" && clockErr == line.text {
					ink = p.Danger
				}
				u.Text(text).Style(s.Font("monospace"), s.FontSize(typeData),
					s.TextColor(ink), s.SingleLine(true), s.Ellipsis("…")).
					Description(line.id)
			}
		})
	})
}
