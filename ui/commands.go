package ui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// commandKind is which command the form will send. One form covers them all
// because the fields are the same: an address and a value.
type commandKind uint8

// The commands the panel offers.
const (
	cmdInterrogate commandKind = iota
	cmdRead
	cmdSingle
	cmdDouble
	cmdStep
	cmdSetpoint
)

var commandKinds = []struct {
	id   commandKind
	name i18n.Key
	// needsValue is false for the two commands that carry an address only.
	needsValue bool
	// allowSBE is true for the control objects: a read or an interrogation has
	// nothing to select.
	allowSBE bool
}{
	{cmdInterrogate, i18n.ActionInterrogate, false, false},
	{cmdRead, i18n.CmdRead, false, false},
	{cmdSingle, i18n.CmdSingle, true, true},
	{cmdDouble, i18n.CmdDouble, true, true},
	{cmdStep, i18n.CmdStep, true, true},
	{cmdSetpoint, i18n.CmdSetpoint, true, true},
}

// label names the command in the window's language. The name is what the result
// list reports back, so it is drawn as text rather than kept as a key.
func (k commandKind) label(l i18n.Lang) string {
	for _, c := range commandKinds {
		if c.id == k {
			return i18n.T(l, c.name)
		}
	}
	return "?"
}

func (k commandKind) allowSBE() bool {
	for _, c := range commandKinds {
		if c.id == k && c.allowSBE {
			return true
		}
	}
	return false
}

// commandForm is the panel's state. It holds three intents that share the panel
// but not the wire: the process commands above, the counter interrogation of F4.7
// and the parameter operations of F4.8.
type commandForm struct {
	kind  commandKind
	ioa   string
	value string
	sbe   bool
	on    bool
	err   string

	// Counter interrogation: the group and the two treatment bits of the request
	// qualifier. The qualifier is shown as it will be sent, because it is the one
	// field of C_CI_NA_1 an operator has to get right.
	counterGroup  int
	counterFreeze bool
	counterReset  bool

	// Parameters: the operation, the encoding the write carries, and its value as
	// typed text.
	paramOp   session.ParameterOp
	paramKind iec.ValueKind
	paramIOA  string
	paramText string
}

// newCommandForm starts the form on the value an operator sends most: a single
// point closed, named in the language the window opens in.
func newCommandForm() commandForm {
	return commandForm{
		kind: cmdInterrogate, ioa: "5001", value: i18n.T(i18n.Default, i18n.ValueOn), on: true,
		counterGroup: 1,
		paramOp:      session.ParameterRead, paramKind: iec.KindNormalized,
		paramIOA: "1000", paramText: "0.5",
	}
}

// commandsPanel is F4: the form on the left, the result history on the right.
func (a *App) commandsPanel(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(16, 18).Children(func() {
		u.Column(c).Width(520).Shrink(0).FillHeight().Background(p.Panel).
			BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Padding(14, 14).Children(func() {
			u.Text(c, i18n.T(l, i18n.CommandsTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Row(c).Height(6).Shrink(0)

			u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
				for _, k := range commandKinds {
					label := i18n.T(l, k.name)
					if a.cmd.kind == k.id {
						label = "· " + label
					}
					if b := u.Button(c, label).Shrink(0); b.Clicked() {
						a.cmd.kind = k.id
						a.cmd.err = ""
					}
				}
			})

			u.Row(c).Height(10).Shrink(0)
			u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
				u.Text(c, "IOA").Width(52).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
				u.TextInput(c, &a.cmd.ioa).Width(140).Height(28)
				if a.cmd.kind != cmdInterrogate && a.cmd.kind != cmdRead {
					u.Text(c, i18n.T(l, i18n.ColValue)).Width(28).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
					u.TextInput(c, &a.cmd.value).Width(120).Height(28)
				}
			})

			u.Row(c).Height(10).Shrink(0)
			if a.cmd.kind.allowSBE() {
				u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
					u.Text(c, i18n.T(l, i18n.CmdSBE)).Width(78).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
					if b := u.Button(c, sbeLabel(l, a.cmd.sbe)).Shrink(0); b.Clicked() {
						a.cmd.sbe = !a.cmd.sbe
					}
					u.Text(c, i18n.T(l, i18n.CmdSBEHint)).FontSize(typeLabel).TextColor(p.TextMuted)
				})
			}

			if a.cmd.err != "" {
				u.Text(c, a.cmd.err).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			}

			u.Row(c).Height(10).Shrink(0)
			if b := u.Button(c, i18n.T(l, i18n.ActionSend)).Shrink(0); b.Clicked() && !a.busy {
				a.busy = true
				go a.send()
			}

			a.counterSection(c, p)
			a.parameterSection(c, p)
		})

		u.Row(c).Width(16).Shrink(0)
		a.resultsTable(c, p)
	})
}

// counterSection is F4.7: the request qualifier of C_CI_NA_1 and the counters the
// answer folded, one row per address.
func (a *App) counterSection(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Height(14).Shrink(0)
	u.Row(c).Height(20).Shrink(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, i18n.CounterTitle)).FontSize(typeLabel).Bold().TextColor(p.Text)
		u.Text(c, "  C_CI_NA_1").Font("monospace").FontSize(typeLabel).TextColor(p.TextMuted)
	})

	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		for g := 1; g <= session.CounterGroupGeneral; g++ {
			label := i18n.Tf(l, i18n.CounterGroup, g)
			if g == session.CounterGroupGeneral {
				label = i18n.T(l, i18n.CounterGeneral)
			}
			if a.cmd.counterGroup == g {
				label = "· " + label
			}
			if b := u.Button(c, label).Shrink(0); b.Clicked() {
				a.cmd.counterGroup, a.cmd.err = g, ""
			}
		}
	})
	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		u.Toggle(c, &a.cmd.counterFreeze, i18n.T(l, i18n.CounterFreeze)).Shrink(0)
		u.Toggle(c, &a.cmd.counterReset, i18n.T(l, i18n.CounterReset)).Shrink(0)
		u.Text(c, "  QCC 0x"+strings.ToUpper(fmt.Sprintf("%02x", uint8(a.counterQCC())))).
			Font("monospace").FontSize(typeData).TextColor(p.TextMuted)
	})
	u.Row(c).Height(26).Shrink(0).FillWidth().Children(func() {
		if b := u.Button(c, i18n.T(l, i18n.ActionSendCounter)).Shrink(0); b.Clicked() && !a.busy {
			a.busy = true
			go a.sendCounter()
		}
		u.Text(c, i18n.T(l, i18n.CounterFreezeNote)).FontSize(typeLabel).TextColor(p.TextMuted)
	})

	// The fold, newest value per address: the result list holds the line of each
	// answer, this holds what the session knows now.
	counters := a.Sess.Counters()
	if len(counters) == 0 {
		return
	}
	const shown = 4
	for i, r := range counters {
		if i == shown {
			u.Text(c, i18n.Tf(l, i18n.CounterMore, len(counters))).FontSize(typeLabel).TextColor(p.TextMuted)
			break
		}
		u.Row(c).Height(18).Shrink(0).FillWidth().Children(func() {
			a.dataCell(c, p, fmt.Sprint(r.IOA), colIOA)
			a.dataCell(c, p, fmt.Sprint(r.Count), 80)
			u.Text(c, r.String()[len(fmt.Sprint(r.Count)):]).FontSize(typeLabel).
				TextColor(p.TextMuted).Grow(1).SingleLine().Ellipsis("…")
		})
	}
}

// counterQCC is the qualifier the form currently describes.
func (a *App) counterQCC() session.CounterQCC {
	q, err := session.NewCounterQCC(a.cmd.counterGroup, a.cmd.counterFreeze, a.cmd.counterReset)
	if err != nil {
		return 0
	}
	return q
}

// endCommand clears the in-flight flag and asks for the frame that shows what the
// command answered. Every send in this pane ends here.
func (a *App) endCommand() {
	a.mu.Lock()
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}

// commandError puts one refusal on the command form, under the lock.
func (a *App) commandError(msg string) {
	a.mu.Lock()
	a.cmd.err = msg
	a.mu.Unlock()
}

// sendCounter runs the counter interrogation off the UI thread.
func (a *App) sendCounter() {
	defer a.endCommand()

	a.mu.Lock()
	qcc := a.counterQCC()
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	if err := a.Sess.CounterInterrogateCommand(ctx, uint8(qcc)); err != nil {
		a.commandError(err.Error())
		return
	}
	counters := len(a.Sess.Counters())

	a.mu.Lock()
	a.cmd.err, a.notice = "", i18n.Tf(a.language(), i18n.NoticeCounters, qcc.String(), counters)
	a.mu.Unlock()
}

// parameterSection is F4.8: read, write and activate the parameter set of the
// station, one result line each.
func (a *App) parameterSection(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Height(14).Shrink(0)
	u.Row(c).Height(20).Shrink(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, i18n.ParamTitle)).FontSize(typeLabel).Bold().TextColor(p.Text)
		u.Text(c, "  P_ME_NA/NB/NC · P_AC_NA_1").Font("monospace").FontSize(typeLabel).TextColor(p.TextMuted)
	})

	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		for _, op := range []session.ParameterOp{
			session.ParameterRead, session.ParameterSet, session.ParameterActivate,
		} {
			label := op.String()
			if a.cmd.paramOp == op {
				label = "· " + label
			}
			if b := u.Button(c, label).Shrink(0); b.Clicked() {
				a.cmd.paramOp, a.cmd.err = op, ""
			}
		}
	})

	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		if a.cmd.paramOp != session.ParameterSet {
			u.Text(c, i18n.T(l, i18n.ParamReadHint)).FontSize(typeLabel).TextColor(p.TextMuted)
			return
		}
		for _, kind := range session.ParameterKinds {
			label := session.ParameterKindName(kind)
			if before, _, ok := strings.Cut(label, " · "); ok && before != "" {
				label = before
			}
			if a.cmd.paramKind == kind {
				label = "· " + label
			}
			if b := u.Button(c, label).Shrink(0); b.Clicked() {
				a.cmd.paramKind, a.cmd.err = kind, ""
			}
		}
	})

	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "IOA").Width(52).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &a.cmd.paramIOA).Width(140).Height(28)
		if a.cmd.paramOp == session.ParameterSet {
			u.Text(c, i18n.T(l, i18n.ColValue)).Width(28).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.cmd.paramText).Width(120).Height(28)
			u.Text(c, " "+paramHint(l, a.cmd.paramKind)).FontSize(typeLabel).TextColor(p.TextMuted)
		}
	})

	u.Row(c).Height(26).Shrink(0).FillWidth().Children(func() {
		if b := u.Button(c, i18n.T(l, i18n.ActionSendParam)).Shrink(0); b.Clicked() && !a.busy {
			a.busy = true
			go a.sendParameter()
		}
	})
}

// paramHint says what the chosen encoding accepts, so a refusal is not the first
// time an operator hears about the range. The ranges themselves are digits: they
// are the same in both languages.
func paramHint(l i18n.Lang, kind iec.ValueKind) string {
	switch kind {
	case iec.KindNormalized:
		return i18n.T(l, i18n.ParamNormalized)
	case iec.KindScaled:
		return "-32768..32767"
	case iec.KindFloat:
		return i18n.T(l, i18n.ParamFloat)
	default:
		return ""
	}
}

// sendParameter runs one parameter operation off the UI thread.
func (a *App) sendParameter() {
	defer a.endCommand()

	a.mu.Lock()
	ioa, err := strconv.ParseUint(a.cmd.paramIOA, 10, 32)
	if err != nil {
		a.cmd.err = i18n.T(a.language(), i18n.ErrParamIOA)
		a.mu.Unlock()
		return
	}
	spec := session.ParameterSpec{
		Op: a.cmd.paramOp, IOA: uint32(ioa), Kind: a.cmd.paramKind, Text: a.cmd.paramText,
	}
	target := a.cmd.paramIOA
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	value, err := a.Sess.ParameterCommand(ctx, spec)

	a.mu.Lock()
	if err != nil {
		a.cmd.err = err.Error()
	} else {
		a.cmd.err = ""
		if value != "" {
			a.notice = i18n.Tf(a.language(), i18n.NoticeParam, target, value)
		}
	}
	a.mu.Unlock()
}

func sbeLabel(l i18n.Lang, sbe bool) string {
	if sbe {
		return i18n.T(l, i18n.CmdSBEOn)
	}
	return i18n.T(l, i18n.CmdSBEOff)
}

// resultsTable draws the command history, newest last.
func (a *App) resultsTable(c *u.Context, p palette) {
	l := a.language()
	rows := a.Sess.Results()
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).
		BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, i18n.T(l, i18n.ResultsTitle)).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			u.Text(c, i18n.Tf(l, i18n.ResultsCount, len(rows))).FontSize(typeLabel).TextColor(p.TextMuted)
			u.Row(c).Grow(1).Basis(0)
			u.Text(c, i18n.T(l, i18n.ResultsNote)).FontSize(typeLabel).TextColor(p.TextMuted)
		})

		u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).Padding(0, 8).Children(func() {
			a.cell(c, p, i18n.T(l, i18n.ColTime), colTime, true)
			a.cell(c, p, i18n.T(l, i18n.ColCommand), 90, true)
			a.cell(c, p, i18n.T(l, i18n.ColTarget), 76, true)
			a.cell(c, p, i18n.T(l, i18n.ColResult), 64, true)
			u.Text(c, i18n.T(l, i18n.ColDetail)).FontSize(typeLabel).Bold().TextColor(p.TextMuted).Grow(1)
			a.cell(c, p, i18n.T(l, i18n.ColTook), 70, true)
		})

		if len(rows) == 0 {
			u.Column(c).Grow(1).Basis(0).Padding(20, 14).Children(func() {
				u.Text(c, i18n.T(l, i18n.EmptyResults)).FontSize(typeBody).Bold().TextColor(p.Text)
				u.Text(c, i18n.T(l, i18n.EmptyResultsHint)).FontSize(typeLabel).TextColor(p.TextMuted)
			})
			return
		}

		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for _, r := range rows {
					a.resultRow(c, p, r)
				}
			})
		})
	})
}

func (a *App) resultRow(c *u.Context, p palette, r session.Result) {
	ink := p.Success
	switch r.Out {
	case session.Refused:
		ink = p.Danger
	case session.TimedOut:
		ink = p.Warning
	}
	u.Row(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 8).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Children(func() {
		a.dataCell(c, p, r.At.Format("15:04:05.000"), colTime)
		a.cell(c, p, resultKind(a.language(), r.Kind), 90, false)
		a.dataCell(c, p, r.Target, 76)
		u.Text(c, commandOutcome(a.language(), r.Out)).Width(64).Shrink(0).FontSize(typeLabel).Bold().TextColor(ink)
		u.Text(c, r.Detail).FontSize(typeData).TextColor(p.TextMuted).Grow(1).SingleLine().Ellipsis("…")
		a.dataCell(c, p, fmt.Sprintf("%d ms", r.Took.Milliseconds()), 70)
	})
}

// send builds the object the form describes and runs it off the UI thread. The
// intent is read under the lock, the command is sent without it, and the answer
// is stored under it: a station that never answers must not freeze the window.
func (a *App) send() {
	defer a.endCommand()

	a.mu.Lock()
	ioa, err := strconv.ParseUint(a.cmd.ioa, 10, 32)
	if err != nil {
		a.cmd.err = i18n.T(a.language(), i18n.ErrIOA)
		a.mu.Unlock()
		return
	}
	kind, target, sbe := a.cmd.kind, a.cmd.ioa, a.cmd.sbe
	label := a.cmd.kind.label(a.language())
	var obj iec.Object
	if kind != cmdInterrogate && kind != cmdRead {
		obj, err = a.controlObject(uint32(ioa))
		if err != nil {
			a.cmd.err = err.Error()
			a.mu.Unlock()
			return
		}
	}
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	switch kind {
	case cmdInterrogate:
		_ = a.Sess.InterrogateCommand(ctx, 20)
	case cmdRead:
		v, err := a.Sess.ReadCommand(ctx, uint32(ioa))

		a.mu.Lock()
		if err != nil {
			a.cmd.err = err.Error()
		} else {
			a.cmd.err, a.notice = "", i18n.Tf(a.language(), i18n.NoticeRead, target, v)
		}
		a.mu.Unlock()
	default:
		err := a.Sess.Command(ctx, label, target, obj, sbe)

		a.mu.Lock()
		if err != nil {
			a.cmd.err = err.Error()
		} else {
			a.cmd.err = ""
		}
		a.mu.Unlock()
	}
}

// controlObject turns the typed value into the object the chosen type wants. Its
// caller holds the lock: it reads the fields the frame draws.
func (a *App) controlObject(ioa uint32) (iec.Object, error) {
	l := a.language()
	on := a.cmd.on
	switch a.cmd.value {
	case i18n.T(l, i18n.ValueOn), "1", "true", "on":
		on = true
	case i18n.T(l, i18n.ValueOff), "0", "false", "off":
		on = false
	}

	switch a.cmd.kind {
	case cmdSingle:
		return &iec.SingleCommand{IOA: ioa, On: on}, nil
	case cmdDouble:
		state := uint8(1) // determined OFF
		if on {
			state = 2 // determined ON
		}
		return &iec.DoubleCommand{IOA: ioa, State: state}, nil
	case cmdStep:
		step, err := strconv.ParseUint(a.cmd.value, 10, 8)
		if err != nil {
			return nil, errors.New(i18n.T(l, i18n.ErrStepValue))
		}
		return &iec.RegulatingStep{IOA: ioa, Step: uint8(step)}, nil
	case cmdSetpoint:
		f, err := strconv.ParseFloat(a.cmd.value, 32)
		if err != nil {
			return nil, errors.New(i18n.T(l, i18n.ErrSetpointValue))
		}
		return &iec.Setpoint{IOA: ioa, Kind: iec.KindFloat, F: float32(f)}, nil
	default:
		return nil, errors.New(i18n.T(l, i18n.ErrNoObject))
	}
}
