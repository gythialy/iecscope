package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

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
	name string
	// needsValue is false for the two commands that carry an address only.
	needsValue bool
	// allowSBE is true for the control objects: a read or an interrogation has
	// nothing to select.
	allowSBE bool
}{
	{cmdInterrogate, "总召", false, false},
	{cmdRead, "读", false, false},
	{cmdSingle, "单点", true, true},
	{cmdDouble, "双点", true, true},
	{cmdStep, "调节步", true, true},
	{cmdSetpoint, "设定值", true, true},
}

func (k commandKind) label() string {
	for _, c := range commandKinds {
		if c.id == k {
			return c.name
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

func newCommandForm() commandForm {
	return commandForm{
		kind: cmdInterrogate, ioa: "5001", value: "合", on: true,
		counterGroup: 1,
		paramOp:      session.ParameterRead, paramKind: iec.KindNormalized,
		paramIOA: "1000", paramText: "0.5",
	}
}

// commandsPanel is F4: the form on the left, the result history on the right.
func (a *App) commandsPanel(c *u.Context, p palette) {
	u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(16, 18).Children(func() {
		u.Column(c).Width(520).Shrink(0).FillHeight().Background(p.Panel).
			BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Padding(14, 14).Children(func() {
			u.Text(c, "命令中心").FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Row(c).Height(6).Shrink(0)

			u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
				for _, k := range commandKinds {
					label := k.name
					if a.cmd.kind == k.id {
						label = "· " + k.name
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
					u.Text(c, "值").Width(28).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
					u.TextInput(c, &a.cmd.value).Width(120).Height(28)
				}
			})

			u.Row(c).Height(10).Shrink(0)
			if a.cmd.kind.allowSBE() {
				u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
					u.Text(c, "选中—执行").Width(78).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
					if b := u.Button(c, sbeLabel(a.cmd.sbe)).Shrink(0); b.Clicked() {
						a.cmd.sbe = !a.cmd.sbe
					}
					u.Text(c, "关掉即直接执行").FontSize(typeLabel).TextColor(p.TextMuted)
				})
			}

			if a.cmd.err != "" {
				u.Text(c, a.cmd.err).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			}

			u.Row(c).Height(10).Shrink(0)
			if b := u.Button(c, "发送").Shrink(0); b.Clicked() && !a.busy {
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
	u.Row(c).Height(14).Shrink(0)
	u.Row(c).Height(20).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "计数器").FontSize(typeLabel).Bold().TextColor(p.Text)
		u.Text(c, "  C_CI_NA_1").Font("monospace").FontSize(typeLabel).TextColor(p.TextMuted)
	})

	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		for g := 1; g <= session.CounterGroupGeneral; g++ {
			label := fmt.Sprintf("组 %d", g)
			if g == session.CounterGroupGeneral {
				label = "总请求"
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
		u.Toggle(c, &a.cmd.counterFreeze, "冻结").Shrink(0)
		u.Toggle(c, &a.cmd.counterReset, "复位").Shrink(0)
		u.Text(c, "  QCC 0x"+strings.ToUpper(fmt.Sprintf("%02x", uint8(a.counterQCC())))).
			Font("monospace").FontSize(typeData).TextColor(p.TextMuted)
	})
	u.Row(c).Height(26).Shrink(0).FillWidth().Children(func() {
		if b := u.Button(c, "发计数器").Shrink(0); b.Clicked() && !a.busy {
			a.busy = true
			go a.sendCounter()
		}
		u.Text(c, "冻结位会被 g60870 拒绝并写明原因").FontSize(typeLabel).TextColor(p.TextMuted)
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
			u.Text(c, fmt.Sprintf("…共 %d 个计数", len(counters))).FontSize(typeLabel).TextColor(p.TextMuted)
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
	notice := fmt.Sprintf("计数 %s：%d 个", qcc.String(), len(a.Sess.Counters()))

	a.mu.Lock()
	a.cmd.err, a.notice = "", notice
	a.mu.Unlock()
}

// parameterSection is F4.8: read, write and activate the parameter set of the
// station, one result line each.
func (a *App) parameterSection(c *u.Context, p palette) {
	u.Row(c).Height(14).Shrink(0)
	u.Row(c).Height(20).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "参数").FontSize(typeLabel).Bold().TextColor(p.Text)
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
			u.Text(c, "读回站端存的值，激活让站端生效").FontSize(typeLabel).TextColor(p.TextMuted)
			return
		}
		for _, kind := range session.ParameterKinds {
			label := session.ParameterKindName(kind)
			if i := strings.Index(label, " · "); i > 0 {
				label = label[:i]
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
			u.Text(c, "值").Width(28).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.cmd.paramText).Width(120).Height(28)
			u.Text(c, " "+paramHint(a.cmd.paramKind)).FontSize(typeLabel).TextColor(p.TextMuted)
		}
	})

	u.Row(c).Height(26).Shrink(0).FillWidth().Children(func() {
		if b := u.Button(c, "发参数").Shrink(0); b.Clicked() && !a.busy {
			a.busy = true
			go a.sendParameter()
		}
	})
}

// paramHint says what the chosen encoding accepts, so a refusal is not the first
// time an operator hears about the range.
func paramHint(kind iec.ValueKind) string {
	switch kind {
	case iec.KindNormalized:
		return "-1..1，或整数 N"
	case iec.KindScaled:
		return "-32768..32767"
	case iec.KindFloat:
		return "短浮点"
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
		a.cmd.err = "参数 IOA 需要整数"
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
			a.notice = fmt.Sprintf("参数 %s = %s", target, value)
		}
	}
	a.mu.Unlock()
}

func sbeLabel(sbe bool) string {
	if sbe {
		return "开（先选后执）"
	}
	return "关（直接执行）"
}

// resultsTable draws the command history, newest last.
func (a *App) resultsTable(c *u.Context, p palette) {
	rows := a.Sess.Results()
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).
		BorderWidth(1, 1, 1, 1).BorderColor(p.Hairline).Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, "命令结果").FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			u.Text(c, fmt.Sprintf("%d 条", len(rows))).FontSize(typeLabel).TextColor(p.TextMuted)
			u.Row(c).Grow(1).Basis(0)
			u.Text(c, "否定原因来自帧里的 COT").FontSize(typeLabel).TextColor(p.TextMuted)
		})

		u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).Padding(0, 8).Children(func() {
			a.cell(c, p, "时间", colTime, true)
			a.cell(c, p, "命令", 90, true)
			a.cell(c, p, "目标", 76, true)
			a.cell(c, p, "结果", 64, true)
			u.Text(c, "说明").FontSize(typeLabel).Bold().TextColor(p.TextMuted).Grow(1)
			a.cell(c, p, "耗时", 70, true)
		})

		if len(rows) == 0 {
			u.Column(c).Grow(1).Basis(0).Padding(20, 14).Children(func() {
				u.Text(c, "还没有命令").FontSize(typeBody).Bold().TextColor(p.Text)
				u.Text(c, "总召一次就会有一条结果，可直接跳到账本里那帧。").FontSize(typeLabel).TextColor(p.TextMuted)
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
		a.cell(c, p, r.Kind, 90, false)
		a.dataCell(c, p, r.Target, 76)
		u.Text(c, r.Out.String()).Width(64).Shrink(0).FontSize(typeLabel).Bold().TextColor(ink)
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
		a.cmd.err = "IOA 需要整数"
		a.mu.Unlock()
		return
	}
	kind, label, target, sbe := a.cmd.kind, a.cmd.kind.label(), a.cmd.ioa, a.cmd.sbe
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
			a.cmd.err, a.notice = "", "读 "+target+" = "+v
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
	on := a.cmd.on
	switch a.cmd.value {
	case "合", "1", "true", "on":
		on = true
	case "分", "0", "false", "off":
		on = false
	}

	switch a.cmd.kind {
	case cmdSingle:
		return &iec.SingleCommand{IOA: ioa, On: on}, nil
	case cmdDouble:
		state := uint8(2)
		if on {
			state = 1
		}
		return &iec.DoubleCommand{IOA: ioa, State: state}, nil
	case cmdStep:
		step, err := strconv.ParseUint(a.cmd.value, 10, 8)
		if err != nil {
			return nil, fmt.Errorf("调节步的值需要 0–255 的整数")
		}
		return &iec.RegulatingStep{IOA: ioa, Step: uint8(step)}, nil
	case cmdSetpoint:
		f, err := strconv.ParseFloat(a.cmd.value, 32)
		if err != nil {
			return nil, fmt.Errorf("设定值需要数字")
		}
		return &iec.Setpoint{IOA: ioa, Kind: iec.KindFloat, F: float32(f)}, nil
	default:
		return nil, fmt.Errorf("这个命令不需要对象")
	}
}
