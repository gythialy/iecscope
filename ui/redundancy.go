package ui

// F7.1: two connections, one session, and the switchover on display — the
// active plane, the criterion that fired and how long the switch took, plus what
// the anti-flap interval suppressed.
//
// The switching is g60870's redundancy group; this pane opens it, watches it on
// a poll grain, and hands the master to the session so the command panel and the
// ledger keep working across planes. The two planes are TCP: TLS and the 101
// carrier are not part of this layer.

import (
	"context"
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	gored "github.com/gythialy/g60870/redundancy"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/redundancy"
)

// redrawGrain is how often the pane re-reads the group while a redundant
// session is open. The group reports transitions through a callback that runs on
// its own goroutine; a poll keeps the paint off that goroutine instead of making
// it call into the window.
const redrawGrain = 250 * time.Millisecond

// redundancyForm is the pane's state: the two endpoints, the policy fields, and
// the wording of the last refusal.
type redundancyForm struct {
	primary   string
	secondary string
	ca        string
	mode      int // 0 cold standby, 1 warm standby
	window    string
	antiFlap  string

	msg  string
	busy bool
}

func newRedundancyForm() redundancyForm {
	return redundancyForm{
		primary:   "127.0.0.1:2404",
		secondary: "127.0.0.1:2405",
		ca:        "1",
		window:    strconv.Itoa(int(redundancy.DefaultWindow.Seconds())),
		antiFlap:  strconv.Itoa(int(gored.DefaultTminGap.Seconds())),
	}
}

// redundancyPanel is the pane: the two connections and their policy above, the
// live status and the switchover log below.
func (a *App) redundancyPanel(p palette) {
	l := a.language()
	u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100)), s.Padding(16, 18)).Children(func() {
		u.Column().Style(
			s.Width(420), s.NoShrink(true), s.Height(s.Percent(100)),
			s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Padding(14, 14), s.Gap(6),
		).Children(func() {
			u.Text(i18n.T(l, i18n.RedTitle)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.RedHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))

			redField(p, i18n.T(l, i18n.FieldPrimary), a.textCell(&a.red.primary, "red.primary"))
			redField(p, i18n.T(l, i18n.FieldSecondary), a.textCell(&a.red.secondary, "red.secondary"))
			redField(p, i18n.T(l, i18n.FieldCA), a.textCell(&a.red.ca, "red.ca"))

			segmentedIndex(a, p, "red.mode", i18n.T(l, i18n.FieldStandbyMode), &a.red.mode,
				[]string{i18n.T(l, i18n.StandbyCold), i18n.T(l, i18n.StandbyWarm)})
			redField(p, i18n.T(l, i18n.FieldWindow), a.textCell(&a.red.window, "red.window"))
			redField(p, i18n.T(l, i18n.FieldAntiFlap), a.textCell(&a.red.antiFlap, "red.antiFlap"))

			// The refusal is a cell: it is written when the form is judged, which
			// is after this pane was made.
			cell := a.redMsgCell()
			u.Show(func() bool { return cell.Get() != "" }, func() {
				u.Text(func() string { return cell.Get() }).Style(
					s.FontSize(typeLabel), s.TextColor(p.Danger),
					s.SingleLine(true), s.Ellipsis("…"))
			})

			u.Row().Style(s.Height(30), s.NoShrink(true),
				s.Width(s.Percent(100))).Children(func() {
				if a.dual == nil {
					open := btn(i18n.T(l, i18n.ActionOpenDual)).Style(s.NoShrink(true))
					open.OnClick(func() {
						if a.red.busy {
							return
						}
						a.red.busy = true
						go a.openDual()
					})
					return
				}
				force := btn(i18n.T(l, i18n.ActionForceSwitch)).Style(s.NoShrink(true))
				force.OnClick(func() {
					if a.red.busy {
						return
					}
					a.red.busy = true
					go a.forceDual()
				})
				inter := btn(i18n.T(l, i18n.ActionInterrogate)).Style(s.NoShrink(true))
				inter.OnClick(func() {
					if a.busy {
						return
					}
					a.setBusy(true)
					// Captured on the frame thread before the goroutine
					// exists, as in interrogateAction.
					win := u.Current()
					go a.interrogateOn(win)
				})
				closeDual := btn(i18n.T(l, i18n.ActionDisconnect)).Style(s.NoShrink(true))
				closeDual.OnClick(func() {
					if a.red.busy {
						return
					}
					a.red.busy = true
					go a.closeDual()
				})
			})
			u.Text(i18n.T(l, i18n.RedWarmNote)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
		})

		u.Row().Style(s.Width(16), s.NoShrink(true))
		a.redundancyStatus(p)
	})
}

// redundancyStatus draws the active plane, the counts and the switchover log.
func (a *App) redundancyStatus(p palette) {
	l := a.language()
	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Row().Style(
			s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline), s.Padding(0, 14),
		).Children(func() {
			if a.dual == nil {
				u.Text(i18n.T(l, i18n.RedStatus)).Style(
					s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
				u.Text(i18n.T(l, i18n.RedNotOpen)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				return
			}
			st := a.dual.Status()
			// The overall verdict (S25.2): the catalogue's both-down sentence
			// while the group reports no live plane, its title otherwise.
			u.Text(redOverallLine(l, st)).Description(ObsRedundancyOverall).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			// The active-plane line (S25.1): which plane carries traffic, why
			// it took over, and how long the switch took. Before any switch
			// the reason is the first activation's own.
			u.Text(redActiveLine(l, st, a.dual.Switches())).Description(ObsRedundancyActive).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(planeInk(st, p)))
			u.Text(st.Phase.String()).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Row().Style(s.Grow(1), s.Basis(0))
			u.Text(i18n.Tf(l, i18n.RedCounters, st.Switches, st.Suppressed, st.Violations)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Text(i18n.Tf(l, i18n.RedWindow, st.Window)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})

		if a.dual == nil {
			u.Column().Style(s.Grow(1), s.Basis(0), s.Padding(20, 16)).Children(func() {
				u.Text(i18n.T(l, i18n.RedEmpty)).Style(
					s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
				u.Text(i18n.T(l, i18n.RedEmptyHint)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			})
			return
		}

		st := a.dual.Status()
		u.Row().Style(s.Height(26), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Padding(0, 14)).Children(func() {
			u.Text(i18n.Tf(l, i18n.RedLastSwitch, durationOf(st.LastSwitch), st.Initialisations)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			if st.Err != nil {
				u.Text(st.Err.Error()).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
					s.SingleLine(true), s.Ellipsis("…"))
			}
		})

		log := a.dual.Switches()
		if len(log) == 0 {
			u.Text(i18n.T(l, i18n.RedNoSwitches)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			return
		}
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100))).Children(func() {
				for i := len(log) - 1; i >= 0; i-- {
					entry := log[i]
					ink := p.TextMuted
					switch {
					case entry.Suppressed:
						ink = p.Warning
					case !entry.OK:
						ink = p.Danger
					default:
						ink = p.Text
					}
					u.Row().Style(
						s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
						s.Padding(0, 14),
						s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
					).Children(func() {
						u.Text(entry.String()).Style(
							s.Font("monospace"), s.FontSize(typeData), s.TextColor(ink),
							s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
					})
				}
			})
		})
	})
}

// redActiveLine renders the active-plane line (S25.1): the plane carrying
// traffic, the reason it took over, and how long that took. The newest
// completed switch is the reason; before any switch the first activation's
// own entry stands in. With no plane live the line is the both-down verdict
// (S25.2), which is also what Redundancy.Overall names.
func redActiveLine(l i18n.Lang, st redundancy.Status, log []redundancy.Switch) string {
	if st.Active == "" {
		return i18n.T(l, i18n.RedBothDown)
	}
	reason, took := "", "—"
	for i := len(log) - 1; i >= 0; i-- {
		if log[i].OK && !log[i].Suppressed {
			reason = log[i].Reason.String()
			if log[i].Duration > 0 {
				took = fmt.Sprintf("%.1f s", log[i].Duration.Seconds())
			}
			break
		}
	}
	if reason == "" {
		reason = "initial"
	}
	return i18n.Tf(l, i18n.RedActiveLine, st.Active, reason, took)
}

// redOverallLine is the both-down verdict the status header carries
// (S25.2): the catalogue's own sentence, so the observable and the screen
// agree.
func redOverallLine(l i18n.Lang, st redundancy.Status) string {
	if st.Phase == gored.PhaseDown && st.Active == "" {
		return i18n.T(l, i18n.RedBothDown)
	}
	return i18n.T(l, i18n.RedStatus)
}

// planeInk colours the active-plane badge.
func planeInk(st redundancy.Status, p palette) s.Color {
	switch st.Phase {
	case gored.PhaseActive:
		return p.Success
	case gored.PhaseDown:
		return p.Danger
	default:
		return p.Warning
	}
}

// durationOf renders a timestamp as an age; a zero time says nothing has
// switched yet instead of printing a date in 1970.
func durationOf(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("15:04:05.000")
}

// endRed clears the pane's busy flag and asks for the frame that shows what the
// operation found. Every redundant operation ends here.
// postSetRedMsg writes the redundancy line's cell from a goroutine's work, on
// the UI thread: the queue is the only place a signal may be written.
func (a *App) postSetRedMsg(line string) {
	if a.redMsg == nil {
		return
	}
	if c := a.ctx; c != nil {
		c.Post(func() { a.redMsg.Set(line) })
	}
}

func (a *App) endRed() {
	a.mu.Lock()
	a.red.busy = false
	a.mu.Unlock()
	a.redraw()
}

// redNotice puts one line of wording on the pane, under the lock.
func (a *App) redNotice(msg string) {
	// The cell is written on the UI thread: this runs from the dial's goroutine,
	// and a signal belongs to the main thread.
	a.mu.Lock()
	a.red.msg = msg
	a.mu.Unlock()
	a.postSetRedMsg(msg)
	a.redraw()
}

// redNoticef is redNotice for a catalogue message: the language is read under
// the same lock that stores the line, so a switch mid-dial cannot race it.
func (a *App) redNoticef(k i18n.Key, args ...any) {
	line := i18n.Tf(a.language(), k, args...)
	a.mu.Lock()
	a.red.msg = line
	a.mu.Unlock()
	a.postSetRedMsg(line)
	a.postRedraw()
}

// dualOptions turns the pane's fields into the group's options, or leaves the
// reason it cannot in the pane. Its caller holds the lock.
func (a *App) dualOptions() (redundancy.Options, bool) {
	l := a.language()
	ca, err := strconv.Atoi(a.red.ca)
	if err != nil || ca < 1 || ca > 65535 {
		a.red.msg = i18n.T(l, i18n.ErrCA16)
		return redundancy.Options{}, false
	}
	window, err := strconv.Atoi(a.red.window)
	if err != nil || window <= 0 {
		a.red.msg = i18n.T(l, i18n.ErrWindow)
		return redundancy.Options{}, false
	}
	antiFlap, err := strconv.Atoi(a.red.antiFlap)
	if err != nil || antiFlap < 0 {
		a.red.msg = i18n.T(l, i18n.ErrAntiFlap)
		return redundancy.Options{}, false
	}
	mode := gored.StandbyCold
	if a.red.mode == 1 {
		mode = gored.StandbyWarm
	}
	return redundancy.Options{
		Primary:   a.red.primary,
		Secondary: a.red.secondary,
		CA:        uint16(ca),
		Mode:      mode,
		Window:    time.Duration(window) * time.Second,
		AntiFlap:  time.Duration(antiFlap) * time.Second,
		Tap:       a.Sess.TapOn,
	}, true
}

// openDual dials both planes and hands the master to the session, so the
// command panel and the strip keep working across the switch. The dial itself
// runs without the lock; only the fields it reads and the session it publishes
// take it.
func (a *App) openDual() {
	defer a.endRed()

	a.mu.Lock()
	opts, ok := a.dualOptions()
	caLine := a.red.msg
	a.mu.Unlock()
	if !ok {
		// dualOptions leaves its reason in the pane's field; the line on screen
		// follows a cell, so the cell is told as well.
		a.postSetRedMsg(caLine)
		return
	}

	// The session decodes and displays what the dual master carries, so its
	// parameters have to describe the new link before Attach makes it live.
	params := a.Sess.Params()
	params.Addr, params.CA = opts.Primary, opts.CA
	a.Sess.SetParams(params)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	dual, err := redundancy.Open(ctx, opts)
	if err != nil {
		a.redNotice(err.Error())
		return
	}
	if err := a.Sess.Attach(dual.Master(), dual.Close); err != nil {
		_ = dual.Close(context.Background())
		a.redNotice(err.Error())
		return
	}

	a.mu.Lock()
	a.dual, a.red.msg = dual, i18n.T(a.language(), i18n.NoticeDualOpen)
	a.mu.Unlock()
	a.pollDual()
}

// forceDual asks for a switchover. Inside the anti-flap interval it is refused,
// and the refusal is what the pane reports: that is F7.1's flapping rule, not a
// failure of the button.
func (a *App) forceDual() {
	defer a.endRed()

	a.mu.Lock()
	dual := a.dual
	a.mu.Unlock()
	if dual == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := dual.Force(ctx); err != nil {
		a.redNotice(err.Error())
		return
	}
	a.redNoticef(i18n.NoticeForced)
}

// closeDual tears the redundant session down. The session is disconnected first,
// because Disconnect calls the dual's own Close through the attached stopper.
func (a *App) closeDual() {
	defer a.endRed()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := a.Sess.Disconnect(ctx)

	a.mu.Lock()
	a.dual = nil
	if err != nil {
		a.red.msg = err.Error()
	} else {
		a.red.msg = i18n.T(a.language(), i18n.NoticeDualClosed)
	}
	a.mu.Unlock()
}

// pollDual asks for a frame on a grain while a redundant session is open: the
// group reports transitions on its own goroutine, and a poll keeps the paint
// there instead.
func (a *App) pollDual() {
	go func() {
		t := time.NewTicker(redrawGrain)
		defer t.Stop()
		for range t.C {
			a.mu.Lock()
			open := a.dual != nil
			a.mu.Unlock()
			if !open {
				return
			}
			a.redraw()
		}
	}()
}

// redField is one labelled input of this pane. It carries no per-field error
// line: the pane's numbers are checked on submit and reported in one place,
// because a half-typed switch window is not a protocol field.
func redField(p palette, label string, value *u.Signal[string]) {
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(label).Style(s.Width(120), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(value).Style(s.Grow(1), s.Basis(0), s.Height(28))
	})
}

// segmentedIndex is a labelled segmented control whose value is its index, in
// the 30px rows this pane uses. The settings sheet has its own row shape; this
// one stays with the pane that still draws a flat form.
func segmentedIndex(a *App, p palette, key, label string, value *int, labels []string) {
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(label).Style(s.Width(120), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		a.segmentedKey(p, value, key, label, labels...)
	})
}
