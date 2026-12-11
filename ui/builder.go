package ui

// F4.9–F4.11: the frame builder pane. It is self-contained on purpose — one
// exported entry point, its own state, no field on App — so wiring it costs one
// line in the rail:
//
//	case panelBuilder:
//		a.BuilderPane(p)
//
// The pane keeps its state in a table keyed by the window state instead of on App
// because App's fields are declared in view.go, which this change does not own;
// a window has exactly one builder, so the table never holds more than one entry.
//
// Three sections, in the order an operator uses them:
//
//	十六进制  — paste an ASDU or a whole 104 frame, read the bytes that will be
//	            sent, send them. Invalid hex is refused in place and nothing goes
//	            out.
//	自定义类型 — a user-defined type as descriptor JSON, registered through
//	            iec.RegisterDescriptor so the ledger and the detail panel decode it.
//	反向监视  — the monitoring direction backwards: compose an M_* telegram and
//	            send it, or listen so a station can dial in and deliver its own.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// builderTimeout bounds one send from this pane. It is longer than T1 so a slow
// station still produces a result line rather than a bare deadline.
const builderTimeout = 40 * time.Second

// builderForm is the pane's state: what the three text areas hold, and the
// wording of the last refusal of each section. Its fields are written by the
// frame that draws them and by the send a button starts, so both go through
// App.mu.
//
// hex, desc and the three monitor fields are signals because v1 binds its
// TextArea, Select and TextInput to one: the control reads and writes the same
// cell, so the form and the control cannot drift apart.
type builderForm struct {
	hex  *u.Signal[string]
	desc *u.Signal[string]

	monType  *u.Signal[string]
	monCA    *u.Signal[string]
	monIOA   *u.Signal[string]
	monValue *u.Signal[string]

	listenAddr *u.Signal[string]
	listener   *session.ReverseListener

	// monDetail is the last monitoring telegram sent, field by field, as the
	// pane draws it. It is the contract's ReverseSend.Detail: the frame's type,
	// the address, the cause of transmission and the value that went out.
	monDetail string

	err  string
	note string
}

// builderForms maps a window to its builder state. See the file comment: this is
// the one field the pane would otherwise want on App.
var builderForms sync.Map // map[*App]*builderForm

func (a *App) BuilderPane(p palette) {
	l := a.language()
	f := a.builder()

	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		s.Background(p.Surface),
	).Children(func() {
		u.Row().Style(
			s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Panel),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline), s.Padding(0, 14),
		).Children(func() {
			u.Text(i18n.T(l, i18n.BuilderTitle)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.Tf(l, i18n.BuilderCount, len(session.Descriptors()))).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Row().Style(s.Grow(1), s.Basis(0))
			// One line for the pane's own outcome: a refusal first, because it is
			// the one the operator has to act on.
			switch {
			case f.err != "":
				u.Text(f.err).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
					s.SingleLine(true), s.Ellipsis("…"))
			case f.note != "":
				u.Text(f.note).Style(s.FontSize(typeLabel), s.TextColor(p.Success),
					s.SingleLine(true), s.Ellipsis("…"))
			default:
				u.Text(i18n.T(l, i18n.BuilderHint)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			}
		})

		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Row().Style(s.Width(s.Percent(100)), s.Padding(16, 0)).Children(func() {
				u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
					a.hexSection(p, f)
					a.descriptorSection(p, f)
				})
				u.Row().Style(s.Width(16), s.NoShrink(true))
				u.Column().Style(s.Width(inspectorWide), s.NoShrink(true),
					s.MinHeight(0)).Children(func() {
					a.monitorSection(p, f)
				})
			})
		})
	})
}

// builder returns the pane state of this window, creating it on first use.
func (a *App) builder() *builderForm {
	if f, ok := builderForms.Load(a); ok {
		return f.(*builderForm)
	}
	l := a.language()
	f, _ := builderForms.LoadOrStore(a, &builderForm{
		hex:        u.NewSignal("01 01 03 00 01 00 64 00 00 01"), // M_SP_NA_1 · spontaneous · CA 1 · IOA 100 · 合
		desc:       u.NewSignal("{\n  \"type\": 200,\n  \"elements\": [\n    {\"name\": \"kind\", \"kind\": \"u8\"},\n    {\"name\": \"reading\", \"kind\": \"u16\"}\n  ]\n}"),
		monType:    u.NewSignal(session.MonitoringTypeName(iec.MSPTB1)),
		monCA:      u.NewSignal("1"),
		monIOA:     u.NewSignal("700"),
		monValue:   u.NewSignal(i18n.T(l, i18n.ValueOn)),
		listenAddr: u.NewSignal(":2404"),
	})
	return f.(*builderForm)
}

// builderHeading draws the heading every block of the pane shares. Both arguments
// are keys rather than text: the heading and its hint are drawn from the catalogue
// like every other label.
func (a *App) builderHeading(p palette, title, hint i18n.Key) {
	l := a.language()
	u.Row().Style(s.Height(6), s.NoShrink(true))
	u.Row().Style(s.Height(22), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(i18n.T(l, title)).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text("  "+i18n.T(l, hint)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
	})
}

// hexSection is F4.11: the pasted frame, its preview, and the send that puts
// exactly those bytes on the wire.
func (a *App) hexSection(p palette, f *builderForm) {
	l := a.language()
	a.builderHeading(p, i18n.BuilderHex, i18n.BuilderHexHint)

	u.Row().Style(s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.TextArea(f.hex).Style(s.Height(96), s.Width(s.Percent(100)), s.Font("monospace"))
	})

	// The preview is computed from the text on every frame: parsing a frame is
	// cheaper than the text layout around it, and a stale preview would be worse
	// than a slow one.
	frame, frameErr := a.link().ComposeHex(f.hex.Peek())
	if frameErr != nil {
		u.Text(frameErr.Error()).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
			s.SingleLine(true), s.Ellipsis("…"))
	} else {
		u.Text(i18n.Tf(l, i18n.BuilderPreview,
			frame.Type, frame.CA, frame.Cause, len(frame.Bytes), frame.Objects)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		u.Text(frame.Hex()).Style(
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
			s.SingleLine(true), s.Ellipsis("…"), s.Width(s.Percent(100)))
		u.Text(frame.Summary).Style(
			s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		for _, n := range frame.Notes {
			u.Text(n).Style(s.FontSize(typeLabel), s.TextColor(p.Warning),
				s.SingleLine(true), s.Ellipsis("…"))
		}
	}

	u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		sendBytes := btn(i18n.T(l, i18n.ActionSendBytes)).Style(s.NoShrink(true))
		sendBytes.OnClick(func() {
			// A refusal is kept in place; nothing is sent, so the operator can
			// fix the hex in the same pane.
			if frameErr != nil {
				f.err = frameErr.Error()
				a.redraw()
				return
			}
			if a.busy {
				return
			}
			a.setBusy(true)
			go a.sendHex(f.hex.Get())
		})
		u.Text(i18n.T(l, i18n.BuilderSendHint)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
	})
}

// descriptorSection is F4.10: a type the standard does not define, described as
// JSON and registered for the whole process.
func (a *App) descriptorSection(p palette, f *builderForm) {
	l := a.language()
	a.builderHeading(p, i18n.BuilderDescriptor, i18n.BuilderDescHint)

	u.Row().Style(s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.TextArea(f.desc).Style(s.Height(120), s.Width(s.Percent(100)), s.Font("monospace"))
	})
	u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		reg := btn(i18n.T(l, i18n.ActionRegisterType)).Style(s.NoShrink(true))
		reg.OnClick(func() { a.registerDescriptor(f) })
		fmtBtn := btn(i18n.T(l, i18n.ActionFormatJSON)).Style(s.NoShrink(true))
		fmtBtn.OnClick(func() { a.formatDescriptor(f) })
	})

	if list := session.Descriptors(); len(list) > 0 {
		for _, d := range list {
			u.Row().Style(s.Height(20), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
				u.Text(i18n.Tf(l, i18n.BuilderTypeRow, uint8(d.Type))).Style(
					s.Width(72), s.NoShrink(true), s.Font("monospace"),
					s.FontSize(typeData), s.TextColor(p.Text))
				names := make([]string, 0, len(d.Elements))
				for _, e := range d.Elements {
					if e.Kind == iec.ElementBytes {
						names = append(names, fmt.Sprintf("%s:%s(%d)", e.Name, e.Kind, e.Size))
						continue
					}
					names = append(names, fmt.Sprintf("%s:%s", e.Name, e.Kind))
				}
				u.Text(strings.Join(names, " ")).Style(
					s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted),
					s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
			})
		}
	} else {
		u.Text(i18n.T(l, i18n.BuilderNoTypes)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
	}
}

// registerDescriptor validates and installs the typed definition, keeping the
// refusal in place when the registry says no.
func (a *App) registerDescriptor(f *builderForm) {
	d, err := session.ParseDescriptor(f.desc.Get())
	if err != nil {
		f.err = err.Error()
		return
	}
	if err := session.RegisterDescriptor(d); err != nil {
		f.err = err.Error()
		return
	}
	f.err = ""
	f.note = i18n.Tf(a.language(), i18n.NoticeTypeRegistered, uint8(d.Type))
	a.redraw()
}

// formatDescriptor rewrites the text as the indented JSON the registry parses,
// which is also how a definition leaves the app.
func (a *App) formatDescriptor(f *builderForm) {
	d, err := session.ParseDescriptor(f.desc.Get())
	if err != nil {
		f.err = err.Error()
		a.redraw()
		return
	}
	text, err := session.DescriptorJSON(d)
	if err != nil {
		f.err = err.Error()
		a.redraw()
		return
	}
	f.desc.Set(text)
	f.err, f.note = "", i18n.T(a.language(), i18n.NoticeJSONFormatted)
	a.redraw()
}

// monitorSection is F4.9: one composed monitoring telegram, and the listener that
// makes this window the receiving end of a reverse session.
func (a *App) monitorSection(p palette, f *builderForm) {
	l := a.language()
	a.builderHeading(p, i18n.BuilderMonitor, i18n.BuilderMonitorHint)

	options := make([]string, 0, len(session.MonitoringTypes))
	for _, t := range session.MonitoringTypes {
		options = append(options, session.MonitoringTypeName(t))
	}
	u.Select(f.monType, options).Style(s.Width(s.Percent(100)))

	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text("CA").Style(s.Width(28), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(f.monCA).Style(s.Width(64), s.Height(28))
		u.Text(" IOA").Style(s.Width(38), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(f.monIOA).Style(s.Width(80), s.Height(28))
		u.Text(" "+i18n.T(l, i18n.ColValue)).Style(s.Width(26), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(f.monValue).Style(s.Grow(1), s.Basis(0), s.Height(28))
	})

	spec, specErr := f.monitoringSpec(l)
	preview := session.Frame{}
	if specErr == nil {
		preview, specErr = a.link().ComposeMonitoring(spec, time.Now())
	}
	if specErr != nil {
		u.Text(specErr.Error()).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
			s.SingleLine(true), s.Ellipsis("…"))
	} else {
		u.Text(preview.Hex()).Style(
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
			s.SingleLine(true), s.Ellipsis("…"), s.Width(s.Percent(100)))
		u.Text(preview.Summary).Style(
			s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
	}

	u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		sendMon := btn(i18n.T(l, i18n.ActionSendMonitor)).Style(s.NoShrink(true))
		sendMon.OnClick(func() {
			if specErr != nil {
				f.err = specErr.Error()
				a.redraw()
				return
			}
			if a.busy {
				return
			}
			a.setBusy(true)
			go a.sendMonitoring(spec)
		})
	})

	// What the last telegram carried. The id rides the description: the
	// visible words are the frame's own fields.
	if f.monDetail != "" {
		u.Text(f.monDetail).Description(ObsReverseSendDetail).Style(
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
	}

	// The listening end. It is a receiving end, not a simulation: the point table
	// stays empty and an incoming telegram is counted and shown, not answered.
	a.builderHeading(p, i18n.BuilderReceiver, i18n.BuilderReceiverHint)
	u.Row().Style(s.Height(30), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(i18n.T(l, i18n.FieldListen)).Style(s.Width(34), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.TextInput(f.listenAddr).Style(s.Grow(1), s.Basis(0), s.Height(28))
	})
	u.Row().Style(s.Height(28), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		if f.listener == nil {
			start := btn(i18n.T(l, i18n.ActionStartListen)).Style(s.NoShrink(true))
			start.OnClick(func() { a.startListening(f) })
		} else {
			stop := btn(i18n.T(l, i18n.ActionStopListen)).Style(s.NoShrink(true))
			stop.OnClick(func() {
				_ = f.listener.Close()
				f.listener = nil
				f.note = i18n.T(l, i18n.NoticeListenStopped)
			})
			stats := f.listener.Stats()
			u.Text(i18n.Tf(l, i18n.BuilderListenerStats,
				f.listener.Addr(), f.listener.Sessions(), stats.Recv, stats.Unhandled)).Style(
				s.FontSize(typeLabel), s.TextColor(p.Success),
				s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
		}
	})
	if f.listener == nil {
		u.Text(i18n.T(l, i18n.BuilderListenerLimit)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
	}
}

// monitoringSpec turns the pane's text fields into the intent the session sends.
func (f *builderForm) monitoringSpec(l i18n.Lang) (session.MonitoringSpec, error) {
	var typ iec.TypeID
	for _, t := range session.MonitoringTypes {
		if session.MonitoringTypeName(t) == f.monType.Peek() {
			typ = t
		}
	}
	if typ == 0 {
		return session.MonitoringSpec{}, errors.New(i18n.T(l, i18n.ErrNoMonitorType))
	}
	ca, err := strconv.ParseUint(strings.TrimSpace(f.monCA.Peek()), 10, 16)
	if err != nil || ca == 0 {
		return session.MonitoringSpec{}, errors.New(i18n.T(l, i18n.ErrCARange))
	}
	ioa, err := strconv.ParseUint(strings.TrimSpace(f.monIOA.Peek()), 10, 32)
	if err != nil {
		return session.MonitoringSpec{}, errors.New(i18n.T(l, i18n.ErrIOA))
	}
	return session.MonitoringSpec{
		Type: typ, CA: uint16(ca), IOA: uint32(ioa), Value: f.monValue.Peek(),
	}, nil
}

// sendHex and sendMonitoring run off the UI thread: both wait on the wire. The
// fields they report into are written under the window's lock, because the frame
// draws them.
func (a *App) sendHex(text string) {
	f := a.builder()
	defer a.endBuilder()
	ctx, cancel := context.WithTimeout(context.Background(), builderTimeout)
	defer cancel()

	frame, err := a.link().SendHex(ctx, text)

	a.mu.Lock()
	if err != nil {
		f.err = err.Error()
	} else {
		f.err = ""
		f.note = i18n.Tf(a.language(), i18n.NoticeSentBytes, frame.Type, len(frame.Bytes))
	}
	a.mu.Unlock()
}

func (a *App) sendMonitoring(spec session.MonitoringSpec) {
	f := a.builder()
	defer a.endBuilder()
	ctx, cancel := context.WithTimeout(context.Background(), builderTimeout)
	defer cancel()

	frame, err := a.link().SendMonitoring(ctx, spec)

	a.mu.Lock()
	if err != nil {
		f.err = err.Error()
		f.monDetail = ""
	} else {
		l := a.language()
		f.err = ""
		f.note = i18n.Tf(l, i18n.NoticeSentIOA, frame.Type, spec.IOA)
		// The four fields of the telegram that left: type, address, cause of
		// transmission and the value the operator typed.
		f.monDetail = f.note + " · " + frame.Cause.String() +
			" · " + i18n.T(l, i18n.ColValue) + " " + strings.TrimSpace(spec.Value)
	}
	a.mu.Unlock()
}

// endBuilder clears the in-flight flag and asks for the frame that shows what the
// send reported.
func (a *App) endBuilder() {
	a.mu.Lock()
	a.setBusy(false)
	a.mu.Unlock()
	a.redraw()
}

// startListening binds the address and hands the listener to the pane. A failure
// keeps its reason in place; a listener keeps running until it is stopped.
func (a *App) startListening(f *builderForm) {
	l, err := a.link().ListenReverse(context.Background(), session.ReverseOptions{
		Addr: strings.TrimSpace(f.listenAddr.Get()),
	})
	if err != nil {
		f.err = err.Error()
		a.redraw()
		return
	}
	f.listener = l
	f.err = ""
	f.note = i18n.Tf(a.language(), i18n.NoticeListening, l.Addr())
	a.redraw()
}
