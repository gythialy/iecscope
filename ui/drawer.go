package ui

// The command drawer of S3.2–S3.5: one point row's 下发 opens it, the operator
// fills the value, selects (SBE), executes, and closes. It is a drawer rather
// than the command panel because the panel is for the command centre of F4; the
// drawer exists so an operator can act on the row they are looking at without
// leaving the points table.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// openDrawer opens the drawer on one point: the kind comes from the point's type,
// the address from the row, and the value starts at ON because a single command
// is the one an operator sends most.
func (a *App) openDrawer(entry pointRow) {
	if a.cmd.open {
		return
	}
	a.cmd.kind = kindForType(entry.Type)
	a.cmd.kindSeg = kindSegIndex(a.cmd.kind)
	// The kind segment's cell follows in this handler (never in a body).
	if c, ok := a.segCells["cmd.kind"]; ok {
		c.Set(a.cmd.kindSeg)
	}
	a.cmd.ioa = fmt.Sprint(entry.IOA)
	a.cmd.value = entry.Value
	a.cmd.sbe = true
	a.setChosen(false)
	a.cmd.result = ""
	a.setCmdErr("")
	a.cmd.open = true
	// The form's cells follow its fields: the drawer was opened from a row, and
	// what it was opened with is what the inputs have to show. The cells are made
	// here when the drawer opens, before the frame that draws them.
	a.textCell(&a.cmd.ioa, "cmd.ioa").Set(a.cmd.ioa)
	a.textCell(&a.cmd.value, "cmd.value").Set(a.cmd.value)
	a.bump()
}

// closeDrawer closes it, keeping the point's value and the last result. S3.5 is
// about exactly that: the drawer goes, the value stays. The selection is cleared:
// a reservation confirmed for one point must not arm the next point's drawer.
func (a *App) closeDrawer() {
	a.setChosen(false)
	a.cmd.open = false
	a.bump()
}

// pointRow is what the drawer needs from a table row: the address, the type the
// command has to match, and the current value as text.
type pointRow struct {
	IOA   uint32
	Type  iec.TypeID
	Value string
}

// kindForType picks the command kind a point's monitoring type pairs with. A
// command carries a command object, never a monitoring one — the station refuses
// the latter by type — so the pairing is the contract, not a convenience.
func kindForType(t iec.TypeID) commandKind {
	switch t {
	case iec.MSPNA1:
		return cmdSingle
	case iec.MDPNA1:
		return cmdDouble
	default:
		return cmdSingle
	}
}

// commandBar is the drawer's controls, in the points pane's header. They are
// drawn every frame whether the drawer is open or not, which is what lets the
// framework bind their input state: a control that only appears after a click
// never receives the next one in a headless pass.
//
// The bar is the drawer in the sense S3 means: the row press selects the point
// (openDrawer), the bar says which point, and the buttons are the SBE halves.
func (a *App) commandBar(p palette, l i18n.Lang) {
	if !a.cmd.open {
		return
	}
	// The controls go into the caller's row directly: a Row nested in a Row has
	// its own hit area, and a click on the inner one lands in the gap between
	// the two.
	{
		u.Text(i18n.Tf(l, i18n.CommandDrawerTitle, a.cmd.ioa)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))

		sbe := btn(i18n.T(l, i18n.CmdSBE)).Style(s.NoShrink(true))
		sbe.OnClick(func() {
			a.cmd.sbe = !a.cmd.sbe
			a.setChosen(false)
		})

		// The gate: until the station confirmed the selection, execute is dead.
		// Disabled is set on the element before it is asked whether it was
		// pressed, so the frame that draws a dead button is also the frame that
		// refuses the press.
		selectBtn := btn(i18n.T(l, i18n.CommandSelect)).Style(s.NoShrink(true))
		selectBtn.Disabled(func() bool { return !a.cmd.sbe || a.commandNotReady() })
		selectBtn.OnClick(func() {
			if a.busyNow() {
				return
			}
			a.setBusy(true)
			a.doSelect()
		})

		execBtn := btn(i18n.T(l, i18n.CommandExecute)).Style(s.NoShrink(true))
		execBtn.Disabled(func() bool { return !a.commandChosen() || a.commandNotReady() })
		execBtn.OnClick(func() {
			if a.busyNow() {
				return
			}
			a.setBusy(true)
			a.doExecute(false)
		})

		closeBtn := btn(i18n.T(l, i18n.CommandClose)).Style(s.NoShrink(true))
		closeBtn.OnClick(func() { a.closeDrawer() })

		// The drawer's two lines: what it is waiting for (S3.3) and what came
		// back (S3.4).
		if a.cmd.selected {
			u.Text(observableText(l, ObsCommandDrawerState)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))
		}
		if res := a.lastCommandLine(l); res != "" {
			u.Text(res).Description(ObsCommandDrawerResult).Style(
				s.FontSize(typeLabel), s.TextColor(p.Text), s.SingleLine(true))
		}
		if a.cmd.err != "" {
			u.Text(a.cmd.err).Style(
				s.FontSize(typeLabel), s.TextColor(p.Danger), s.SingleLine(true))
		}
	}
}

// drawerIntent is what a drawer action needs from the form, read once on the
// frame and carried to the goroutine: the drawer may be closed while the answer
// is still out, and reading the fields from the goroutine would then read
// whatever the next command left there.
type drawerIntent struct {
	kind   commandKind
	ioa    string
	ioaNum uint32
	obj    iec.Object
	label  string
	sbe    bool
}

// intent reads the form into an intent. It runs on the frame, where the form is
// the frame's to read.
func (a *App) intent() (drawerIntent, error) {
	l := a.language()
	ioaNum, err := parseIOA(a.cmd.ioa)
	if err != nil {
		return drawerIntent{}, err
	}
	obj, err := a.controlObject(ioaNum)
	if err != nil {
		return drawerIntent{}, err
	}
	return drawerIntent{
		kind:   a.cmd.kind,
		ioa:    a.cmd.ioa,
		ioaNum: ioaNum,
		obj:    obj,
		label:  a.cmd.kind.label(l),
		sbe:    a.cmd.sbe,
	}, nil
}

// doSelect sends only the reservation. It runs off the frame: the station's
// answer is a round trip.
func (a *App) doSelect() {
	in, err := a.intent()
	if err != nil {
		a.setCmdErr(err.Error())
		return
	}
	sess := a.link()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		selErr := sess.Select(ctx, in.label, in.ioa, in.obj)

		a.mu.Lock()
		a.setChosen(selErr == nil)
		a.setCmdErr("")
		if selErr != nil {
			a.setCmdErr(selErr.Error())
		}
		a.setBusy(false)
		a.mu.Unlock()
		a.redraw()
	}()
}

// doExecute sends the command. With SBE the selection already happened, so this
// is the execute half alone; without it this is a direct execute.
func (a *App) doExecute(direct bool) {
	in, err := a.intent()
	if err != nil {
		a.setCmdErr(err.Error())
		return
	}
	sess := a.link()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		execErr := sess.Execute(ctx, in.label, in.ioa, in.obj)

		// The answer's last line is the result the drawer shows: the outcome and
		// the station's cause of transmission, which is what S3.4 asks for. The
		// value the operator just sent becomes the point's source until the
		// station says otherwise — that is what "读回/下发值" in the panel means.
		out, reason := lastCommand(sess)
		if execErr == nil {
			sess.MarkSent(in.ioaNum)
		}

		a.mu.Lock()
		if execErr != nil {
			a.setCmdErr(execErr.Error())
			a.cmd.result = ""
		} else {
			a.setCmdErr("")
			a.cmd.result = i18n.Tf(a.language(), i18n.CommandResult, out, reason)
			a.setChosen(false)
		}
		a.setBusy(false)
		a.mu.Unlock()
		a.redraw()
	}()
}

// lastCommand reports the outcome and cause of the most recent result line.
func lastCommand(sess *session.Session) (string, string) {
	results := sess.Results()
	if len(results) == 0 {
		return "", ""
	}
	r := results[len(results)-1]
	return commandOutcome(i18n.Default, r.Out), r.Detail
}

// parseIOA reads the address field. It is the one field every drawer action
// needs, and a bad one is refused before anything goes on the wire.
func parseIOA(text string) (uint32, error) {
	v, err := strconv.ParseUint(text, 10, 32)
	if err != nil {
		return 0, errors.New(i18n.T(i18n.Default, i18n.ErrBadIOA))
	}
	return uint32(v), nil
}
