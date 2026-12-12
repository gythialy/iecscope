package ui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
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

// commandKinds is the picker's list, ordered by the ASDU type each family travels
// as — C_SC_NA_1 (45) first, then 46, 47, 48, and the two type-100s last. The
// order is the standard's numbering, not a preference: an operator reading IEC
// 60870-5-101/104 down the page finds 单点 before 双点, and the first entry is what
// the form opens on (Workspace-A draws 单点命令 · C_SC_NA_1 (45)).
//
// `typ` is what the ordering and the preview both read: one place knows which type
// a family is, so the list cannot drift from the frames the panel shows.
var commandKinds = []struct {
	id   commandKind
	typ  iec.TypeID
	name i18n.Key
	// needsValue is false for the two commands that carry an address only.
	needsValue bool
	// allowSBE is true for the control objects: a read or an interrogation has
	// nothing to select.
	allowSBE bool
}{
	{cmdSingle, iec.CSCNA1, i18n.CmdSingle, true, true},
	{cmdDouble, iec.CDCNA1, i18n.CmdDouble, true, true},
	{cmdStep, iec.CRCNA1, i18n.CmdStep, true, true},
	{cmdSetpoint, iec.CSENA1, i18n.CmdSetpoint, true, true},
	{cmdInterrogate, iec.CICNA1, i18n.ActionInterrogate, false, false},
	{cmdRead, iec.CRDNA1, i18n.CmdRead, false, false},
}

// defaultCommandKind is the family the form opens on: the first in the list,
// which is the lowest type code.
func defaultCommandKind() commandKind { return commandKinds[0].id }

// typeOf is the ASDU type a family travels as.
func (k commandKind) typeOf() iec.TypeID {
	for _, c := range commandKinds {
		if c.id == k {
			return c.typ
		}
	}
	return iec.CICNA1
}

// kindSegIndex is the segment index for a kind, clamped to the list.
func kindSegIndex(k commandKind) int {
	for i, c := range commandKinds {
		if c.id == k {
			return i
		}
	}
	return 0
}

// kindAtSeg is the kind at a segment index, clamped to the default family.
func kindAtSeg(i int) commandKind {
	if i < 0 || i >= len(commandKinds) {
		return defaultCommandKind()
	}
	return commandKinds[i].id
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

// carriesValue reports whether this family puts a value in its object: an
// interrogation and a read carry an address alone.
func (k commandKind) carriesValue() bool {
	for _, c := range commandKinds {
		if c.id == k && c.needsValue {
			return true
		}
	}
	return false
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
	kind commandKind
	// kindSeg is the kind picker's segment index into commandKinds. The
	// picker is a segmented control (Workspace-A revised board): kind is
	// derived from it, and the drawer's kindForType writes both.
	kindSeg int
	ioa     string
	value   string
	sbe     bool
	on      bool
	err     string

	// The drawer (S3.2–S3.5) is the one-command overlay a point row opens. open
	// says it is on screen; selected is the SBE gate — the station confirmed the
	// reservation and the execute button may be pressed; result is the last
	// answer's line.
	open     bool
	selected bool
	result   string

	// sendState is the send button's four states (S14.15–17): idle, sending,
	// done for a moment, failed. It is a separate field from result because the
	// button changes before an answer arrives and returns on a timer after it
	// does — result is what the line under the form says, this is what the
	// button says.
	sendState sendState
	// sendAt is when the state last changed, so done can go back to idle after
	// its 1.2s without a second timer to cancel.
	sendAt time.Time

	// Counter interrogation: the group and the two treatment bits of the request
	// qualifier. The qualifier is shown as it will be sent, because it is the one
	// field of C_CI_NA_1 an operator has to get right.
	counterGroup  int
	counterFreeze bool
	counterReset  bool

	// Parameters: the operation, the encoding the write carries, and its value as
	// typed text. The operation and the encoding are signals because the pane's
	// structure follows them — a read hides the encoding buttons a write shows —
	// and v1 builds structure from signals, not from a body that runs once.
	paramOpCell   *u.Signal[int]
	paramKindCell *u.Signal[int]
	paramIOA      string
	paramText     string
	// paramLine is the last parameter answer as the pane draws it, and
	// paramLineID names which observable it is: the read-back of a read or a
	// write, or the activation's confirmation. The id travels with the text
	// because the two are separate lines in the contract and the text alone
	// cannot say which one it is.
	paramLine   string
	paramLineID string
}

// newCommandForm starts the form on the value an operator sends most: a single
// point closed, named in the language the window opens in.
func newCommandForm() commandForm {
	return commandForm{
		// The lowest type code, which is 单点命令 C_SC_NA_1 (45): the family the
		// canvas draws, with IOA 5001 as its sample.
		// SBE on: the board draws 选中 and 执行, which only exist in that mode.
		kind: defaultCommandKind(), ioa: "5001", value: i18n.T(i18n.Default, i18n.ValueOn), on: true, sbe: true,
		counterGroup:  1,
		paramOpCell:   u.NewSignal(int(session.ParameterRead)),
		paramKindCell: u.NewSignal(int(iec.KindNormalized)),
		paramIOA:      "1000", paramText: "0.5",
	}
}

// counterSection is F4.7: the request qualifier of C_CI_NA_1 and the counters the
// answer folded, one row per address.
func (a *App) counterSection(p palette) {
	// A card of its own, like the command form above: the board draws each
	// request family on the panel surface, and one that sat straight on the page
	// ground read as a continuation of the form rather than a sibling.
	card := u.Column().Style(
		s.Width(s.Percent(100)), s.NoShrink(true),
		s.Background(p.Panel), s.Radius(cardRadius),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Padding(12, 14), s.Gap(8),
	)
	card.Children(func() {
		l := a.language()
		u.Row().Style(s.Height(14), s.NoShrink(true))
		u.Row().Style(s.Height(20), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			u.Text(i18n.T(l, i18n.CounterTitle)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text("  C_CI_NA_1").Style(
				s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})

		u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			for g := 1; g <= session.CounterGroupGeneral; g++ {
				label := i18n.Tf(l, i18n.CounterGroup, g)
				if g == session.CounterGroupGeneral {
					label = i18n.T(l, i18n.CounterGeneral)
				}
				if a.cmd.counterGroup == g {
					label = "· " + label
				}
				b := btn(label).Style(s.NoShrink(true))
				b.OnClick(func() {
					a.cmd.counterGroup = g
					a.setCmdErr("")
				})
			}
		})
		u.Row().Style(s.Height(fieldHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Gap(8), s.Align(s.Center)).Children(func() {
			// Switches, not Toggles: a Toggle stretches to its row's width
			// and reads as a long bar; a Switch is the compact on/off the
			// agent section already uses, with its word beside it.
			freezeCell := a.boolCell(&a.cmd.counterFreeze, "counter.freeze")
			resetCell := a.boolCell(&a.cmd.counterReset, "counter.reset")
			u.Switch(freezeCell, i18n.T(l, i18n.CounterFreeze)).Style(s.NoShrink(true))
			u.Text(i18n.T(l, i18n.CounterFreeze)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Row().Style(s.Width(10), s.NoShrink(true))
			u.Switch(resetCell, i18n.T(l, i18n.CounterReset)).Style(s.NoShrink(true))
			u.Text(i18n.T(l, i18n.CounterReset)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			// Dynamic: the qualifier is computed from the form's fields, and v1 does
			// not re-run the pane's body when one of them changes, so the text is
			// the thing that has to be remade.
			// The qualifier follows the three switches beside it, so the text is a
			// binding over their cells: a text built here would be frozen at what
			// the form held when the pane was first made.
			u.Text(func() string {
				q, err := session.NewCounterQCC(a.cmd.counterGroup, freezeCell.Get(), resetCell.Get())
				if err != nil {
					return i18n.T(l, i18n.CounterTitle)
				}
				return "  QCC 0x" + strings.ToUpper(fmt.Sprintf("%02x", uint8(q)))
			}).Style(s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted))
		})
		u.Row().Style(s.Height(26), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			send := btn(i18n.T(l, i18n.ActionSendCounter)).Style(s.NoShrink(true), s.TextColor(p.Text), s.Background(p.Sunken))
			send.Disabled(func() bool { return a.commandNotReady() })
			send.OnClick(func() {
				if a.busy {
					return
				}
				a.setBusy(true)
				go a.sendCounter()
			})
		})
		u.Text(i18n.T(l, i18n.CounterFreezeNote)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))

		// The fold, newest value per address: the result list holds the line of each
		// answer, this holds what the session knows now.
		counters := a.link().Counters()
		if len(counters) == 0 {
			return
		}
		// The fold's summary, and S21.1's observable: how many counters the
		// answer left, under the qualifier that asked for them. It is drawn from
		// the same table the rows below are, so the count and the rows cannot
		// disagree.
		u.Text(observableText(l, ObsCountersSummary, a.counterQCC().String(), len(counters))).
			Description(ObsCountersSummary).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		const shown = 4
		for i, r := range counters {
			if i == shown {
				u.Text(i18n.Tf(l, i18n.CounterMore, len(counters))).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				break
			}
			u.Row().Style(s.Height(18), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
				a.dataCell(p, fmt.Sprint(r.IOA), colIOA)
				a.dataCell(p, fmt.Sprint(r.Count), 80)
				u.Text(r.String()[len(fmt.Sprint(r.Count)):]).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted),
					s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
			})
		}
	})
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
	a.setBusy(false)
	// S14.16/17: a send that ended either confirmed or failed, and the button
	// says which. The form's error line carries the reason; the button carries
	// the state, so the operator sees a result without reading a sentence.
	switch {
	case a.cmd.sendState == sendBusy && a.cmd.err == "":
		a.cmd.sendState, a.cmd.sendAt = sendDone, time.Now()
	case a.cmd.sendState == sendBusy:
		a.cmd.sendState, a.cmd.sendAt = sendFailed, time.Now()
	}
	a.mu.Unlock()
	a.redraw()
}

// commandError puts one refusal on the command form, under the lock.
func (a *App) commandError(msg string) {
	a.mu.Lock()
	a.setCmdErr(msg)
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

	if err := a.link().CounterInterrogateCommand(ctx, uint8(qcc)); err != nil {
		a.commandError(err.Error())
		return
	}
	counters := len(a.link().Counters())

	a.mu.Lock()
	a.cmd.err, a.notice = "", i18n.Tf(a.language(), i18n.NoticeCounters, qcc.String(), counters)
	a.mu.Unlock()
}

// parameterSection is F4.8: read, write and activate the parameter set of the
// station, one result line each.
func (a *App) parameterSection(p palette) {
	// A card of its own, like the command form above: the board draws each
	// request family on the panel surface, and one that sat straight on the page
	// ground read as a continuation of the form rather than a sibling.
	card := u.Column().Style(
		s.Width(s.Percent(100)), s.NoShrink(true),
		s.Background(p.Panel), s.Radius(cardRadius),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Padding(12, 14), s.Gap(8),
	)
	card.Children(func() {
		l := a.language()
		u.Row().Style(s.Height(14), s.NoShrink(true))
		u.Row().Style(s.Height(20), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			u.Text(i18n.T(l, i18n.ParamTitle)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text("  P_ME_NA/NB/NC · P_AC_NA_1").Style(
				s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})

		// The operations. The chosen one is marked, and the mark is a binding: the
		// body runs once, so a label built from the field here would keep the mark
		// it had when the pane was first made.
		u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			for _, op := range []session.ParameterOp{
				session.ParameterRead, session.ParameterSet, session.ParameterActivate,
			} {
				b := btn(func() string {
					label := resultKind(l, op.String())
					if session.ParameterOp(a.cmd.paramOpCell.Get()) == op {
						return "· " + label
					}
					return label
				}).Style(s.NoShrink(true))
				b.OnClick(func() {
					a.cmd.paramOpCell.Set(int(op))
					a.setCmdErr("")
				})
			}
		})

		// The encoding, only for a write: a read carries none, and a pane that
		// showed the buttons anyway would be offering a choice the frame ignores.
		u.Show(func() bool {
			return session.ParameterOp(a.cmd.paramOpCell.Get()) == session.ParameterSet
		}, func() {
			u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
				for _, kind := range session.ParameterKinds {
					label := session.ParameterKindName(kind)
					if before, _, ok := strings.Cut(label, " · "); ok && before != "" {
						label = before
					}
					b := btn(func() string {
						if iec.ValueKind(a.cmd.paramKindCell.Get()) == kind {
							return "· " + label
						}
						return label
					}).Style(s.NoShrink(true))
					b.OnClick(func() {
						a.cmd.paramKindCell.Set(int(kind))
						a.setCmdErr("")
					})
				}
			})
		}, func() {
			u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
				u.Text(i18n.T(l, i18n.ParamReadHint)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			})
		})

		u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			u.Text("IOA").Style(s.Width(52), s.NoShrink(true),
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			paramIOA := u.TextInput(a.textCell(&a.cmd.paramIOA, "param.ioa"))
			paramIOA.Label(i18n.T(l, i18n.ColIOA))
			paramIOA.Style(s.Width(140), s.Height(fieldHeight))
			u.Show(func() bool {
				return session.ParameterOp(a.cmd.paramOpCell.Get()) == session.ParameterSet
			}, func() {
				u.Text(i18n.T(l, i18n.ColValue)).Style(s.Width(28), s.NoShrink(true),
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				u.TextInput(a.textCell(&a.cmd.paramText, "param.text")).
					Style(s.Width(120), s.Height(fieldHeight))
				u.Text(func() string {
					return " " + paramHint(l, iec.ValueKind(a.cmd.paramKindCell.Get()))
				}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			})
		})

		u.Row().Style(s.Height(26), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
			send := btn(i18n.T(l, i18n.ActionSendParam)).Style(s.NoShrink(true), s.TextColor(p.Text), s.Background(p.Sunken))
			send.Disabled(func() bool { return a.commandNotReady() })
			send.OnClick(func() {
				if a.busy {
					return
				}
				a.setBusy(true)
				go a.sendParameter()
			})
		})

		// The last answer. A read or a write leaves the value the station now
		// holds; an activation leaves the confirmation it gave. The id rides the
		// description, because the visible words are the answer itself.
		if a.cmd.paramLine != "" {
			u.Text(a.cmd.paramLine).Description(a.cmd.paramLineID).Style(
				s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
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
		a.setCmdErr(i18n.T(a.language(), i18n.ErrParamIOA))
		a.mu.Unlock()
		return
	}
	spec := session.ParameterSpec{
		Op:   session.ParameterOp(a.cmd.paramOpCell.Peek()),
		IOA:  uint32(ioa),
		Kind: iec.ValueKind(a.cmd.paramKindCell.Peek()),
		Text: a.cmd.paramText,
	}
	target := a.cmd.paramIOA
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	value, err := a.link().ParameterCommand(ctx, spec)

	a.mu.Lock()
	if err != nil {
		a.setCmdErr(err.Error())
	} else {
		a.setCmdErr("")
		l := a.language()
		switch {
		case spec.Op == session.ParameterActivate:
			// The station confirmed P_AC_NA_1: the line says which parameter
			// set is active, and the observable is the confirmation word.
			a.cmd.paramLine = i18n.Tf(l, i18n.NoticeParam, target, observableText(l, ObsParamsActivateResult))
			a.cmd.paramLineID = ObsParamsActivateResult
			a.notice = a.cmd.paramLine
		case value != "":
			a.cmd.paramLine = observableText(l, ObsParamsReadback, target, value)
			a.cmd.paramLineID = ObsParamsReadback
			a.notice = a.cmd.paramLine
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

// resultsTable draws the command view's resident half: the telegram ledger.
//
// It used to be the command history — 时间/命令/目标/结果/说明/耗时. That was the
// 2026-12-02 design and the board has not drawn it since the 12-08 redraw: what
// sits beside the command form is the frames themselves, 时间/向/类型/COT/CA/IOA/
// 摘要. The two are not the same table read differently — one lists what the
// operator pressed, the other what went over the wire — and the view is about the
// wire, so the wire is what it shows.
//
// The command's own outcome still has a home: the form's result line above, and
// the notice in the status bar. A press with no answer is visible where it
// happened rather than one pane over.
func (a *App) resultsTable(p palette) {
	a.resultsTableSized(p, residentWide)
}

// resultsTableSized is resultsTable at a caller-chosen width: the narrow
// commands strip reuses the same table full-width below the form.
func (a *App) resultsTableSized(p palette, width float32) {
	l := a.language()
	rows := a.Rows.Snapshot()
	u.Column().Style(
		s.Width(width), s.NoShrink(true), s.Height(s.Percent(100)),
		s.MinHeight(0),
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Row().Style(
			s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline), s.Padding(0, 14),
		).Children(func() {
			u.Text(i18n.T(l, i18n.PaneTelegrams)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Row().Style(s.Grow(1), s.Basis(0))
			u.Text(i18n.Tf(l, i18n.StatusLedger, len(rows), a.Rows.Cap())).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})

		// The board's seven columns in 388px: 时间 keeps its width because it is a
		// timestamp, 摘要 takes the remainder, and the rest are as narrow as their
		// content allows.
		u.Row().Style(s.Height(headerHeight), s.NoShrink(true),
			s.Width(s.Percent(100)), s.Background(p.Sunken), s.Padding(0, 8)).Children(func() {
			a.cell(p, i18n.T(l, i18n.ColTime), 74, true)
			a.cell(p, i18n.T(l, i18n.ColDir), 26, true)
			a.cell(p, i18n.T(l, i18n.ColType), 84, true)
			a.cell(p, i18n.T(l, i18n.ColCause), 54, true)
			a.cell(p, i18n.T(l, i18n.ColCA), 26, true)
			a.cell(p, i18n.T(l, i18n.ColIOA), 44, true)
			u.Text(i18n.T(l, i18n.ColSummary)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold),
				s.TextColor(p.TextMuted), s.Grow(1), s.Basis(0), s.MinWidth(0))
		})

		if len(rows) == 0 {
			u.Column().Style(s.Grow(1), s.Basis(0), s.Padding(20, 14)).Children(func() {
				u.Text(i18n.T(l, i18n.EmptyLedger)).Style(
					s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
				u.Text(i18n.T(l, i18n.EmptyLedgerHint)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			})
			return
		}

		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100))).Children(func() {
				for _, r := range rows {
					a.residentRow(p, r)
				}
			})
		})
	})
}

// residentRow is one frame in the resident half, in the board's columns.
func (a *App) residentRow(p palette, r ledger.Row) {
	ink := p.Rx
	if r.Dir == ledger.Tx {
		ink = p.Tx
	}
	u.Row().Style(s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 8), s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline)).Children(func() {
		a.dataCell(p, r.At.Format("15:04:05.000"), 74)
		u.Text(r.Dir.String()).Style(s.Width(26), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(ink))
		a.dataCell(p, r.Type, 84)
		a.dataCell(p, r.Cause, 54)
		a.dataCell(p, r.CA, 26)
		a.dataCell(p, r.IOA, 44)
		u.Text(r.Summary).Style(s.FontSize(typeLabel), s.TextColor(p.Text),
			s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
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
		a.setCmdErr(i18n.T(a.language(), i18n.ErrIOA))
		a.mu.Unlock()
		return
	}
	kind, target, sbe := a.cmd.kind, a.cmd.ioa, a.cmd.sbe
	label := a.cmd.kind.label(a.language())
	var obj iec.Object
	if kind != cmdInterrogate && kind != cmdRead {
		obj, err = a.controlObject(uint32(ioa))
		if err != nil {
			a.setCmdErr(err.Error())
			a.mu.Unlock()
			return
		}
	}
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	// The open instance's session, not the window's own: with an instance
	// open (which is the only state the command view is reachable in), a.Sess
	// is a session nothing dialled, and every command went out on it.
	sess := a.link()
	switch kind {
	case cmdInterrogate:
		_ = sess.InterrogateCommand(ctx, 20)
	case cmdRead:
		v, err := sess.ReadCommand(ctx, uint32(ioa))

		a.mu.Lock()
		if err != nil {
			a.setCmdErr(err.Error())
		} else {
			a.cmd.err, a.notice = "", i18n.Tf(a.language(), i18n.NoticeRead, target, v)
		}
		a.mu.Unlock()
	default:
		err := sess.Command(ctx, label, target, obj, sbe)

		a.mu.Lock()
		if err != nil {
			a.setCmdErr(err.Error())
			a.setCmdResult("")
		} else {
			a.setCmdErr("")
			out, reason := lastCommand(sess)
			if out != "" {
				a.setCmdResult(i18n.Tf(a.language(), i18n.CommandResult, out, reason))
			}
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

// commandKindsAreOrdered pins the picker's order to the standard's numbering: the
// list reads low type code to high, and the first entry is what the form opens on.
// It is asserted rather than left to the reader, because a family inserted in the
// wrong place would silently change the default command an operator lands on.
func init() {
	for i := 1; i < len(commandKinds); i++ {
		if commandKinds[i].typ < commandKinds[i-1].typ {
			panic("ui: commandKinds is not ordered by ASDU type")
		}
	}
}
