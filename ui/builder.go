package ui

// F4.9–F4.11: the frame builder pane. It is self-contained on purpose — one
// exported entry point, its own state, no field on App — so wiring it costs one
// line in the rail:
//
//	case panelBuilder:
//		a.BuilderPane(c, p)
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
type builderForm struct {
	hex  string
	desc string
	// descName is the element list the registered line lists, kept as text so the
	// pane never renders a descriptor it just registered from a table lookup.
	monType  string
	monCA    string
	monIOA   string
	monValue string

	listenAddr string
	listener   *session.ReverseListener

	err  string
	note string
}

// builderForms maps a window to its builder state. See the file comment: this is
// the one field the pane would otherwise want on App.
var builderForms sync.Map // map[*App]*builderForm

// BuilderPane draws the frame builder and is the only entry point of this file.
// It draws under the lock of the frame that calls it, like every other pane.
func (a *App) BuilderPane(c *u.Context, p palette) {
	l := a.language()
	f := a.builder()

	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Surface).Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Panel).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, i18n.T(l, i18n.BuilderTitle)).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			u.Text(c, i18n.Tf(l, i18n.BuilderCount, len(session.Descriptors()))).
				FontSize(typeLabel).TextColor(p.TextMuted)
			u.Row(c).Grow(1).Basis(0)
			// One line for the pane's own outcome: a refusal first, because it is
			// the one the operator has to act on.
			switch {
			case f.err != "":
				u.Text(c, f.err).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
			case f.note != "":
				u.Text(c, f.note).FontSize(typeLabel).TextColor(p.Success).SingleLine().Ellipsis("…")
			default:
				u.Text(c, i18n.T(l, i18n.BuilderHint)).FontSize(typeLabel).TextColor(p.TextMuted)
			}
		})

		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Row(c).FillWidth().Padding(16, 0).Children(func() {
				u.Column(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
					a.hexSection(c, p, f)
					a.descriptorSection(c, p, f)
				})
				u.Row(c).Width(16).Shrink(0)
				u.Column(c).Width(inspectorWide).Shrink(0).MinHeight(0).Children(func() {
					a.monitorSection(c, p, f)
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
		hex: "01 01 03 00 01 00 64 00 00 01", // M_SP_NA_1 · spontaneous · CA 1 · IOA 100 · 合
		desc: `{
  "type": 200,
  "elements": [
    {"name": "kind", "kind": "u8"},
    {"name": "reading", "kind": "u16"}
  ]
}`,
		monType:    session.MonitoringTypeName(iec.MSPTB1),
		monCA:      "1",
		monIOA:     "700",
		monValue:   i18n.T(l, i18n.ValueOn),
		listenAddr: ":2404",
	})
	return f.(*builderForm)
}

// section draws the heading every block of the pane shares. Both arguments are
// keys rather than text: the heading and its hint are drawn from the catalogue
// like every other label.
func (a *App) builderHeading(c *u.Context, p palette, title, hint i18n.Key) {
	l := a.language()
	u.Row(c).Height(6).Shrink(0)
	u.Row(c).Height(22).Shrink(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, title)).FontSize(typeLabel).Bold().TextColor(p.Text)
		u.Text(c, "  "+i18n.T(l, hint)).FontSize(typeLabel).TextColor(p.TextMuted).Grow(1).SingleLine().Ellipsis("…")
	})
}

// hexSection is F4.11: the pasted frame, its preview, and the send that puts
// exactly those bytes on the wire.
func (a *App) hexSection(c *u.Context, p palette, f *builderForm) {
	l := a.language()
	a.builderHeading(c, p, i18n.BuilderHex, i18n.BuilderHexHint)

	u.Row(c).Shrink(0).FillWidth().Children(func() {
		u.TextArea(c, &f.hex).Height(96).FillWidth().Font("monospace")
	})

	// The preview is computed from the text on every frame: parsing a frame is
	// cheaper than the text layout around it, and a stale preview would be worse
	// than a slow one.
	frame, frameErr := a.Sess.ComposeHex(f.hex)
	if frameErr != nil {
		u.Text(c, frameErr.Error()).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
	} else {
		u.Text(c, i18n.Tf(l, i18n.BuilderPreview,
			frame.Type, frame.CA, frame.Cause, len(frame.Bytes), frame.Objects)).
			FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
		u.Text(c, frame.Hex()).Font("monospace").FontSize(typeData).TextColor(p.Text).
			SingleLine().Ellipsis("…").FillWidth()
		u.Text(c, frame.Summary).FontSize(typeData).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
		for _, n := range frame.Notes {
			u.Text(c, n).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
		}
	}

	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		send := func() {
			// A refusal is kept in place; nothing is sent, so the operator can fix
			// the hex in the same pane.
			if frameErr != nil {
				f.err = frameErr.Error()
				a.redraw()
				return
			}
			a.busy = true
			go a.sendHex(f.hex)
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionSendBytes)).Shrink(0); b.Clicked() && !a.busy {
			send()
		}
		u.Text(c, i18n.T(l, i18n.BuilderSendHint)).FontSize(typeLabel).TextColor(p.TextMuted)
	})
}

// descriptorSection is F4.10: a type the standard does not define, described as
// JSON and registered for the whole process.
func (a *App) descriptorSection(c *u.Context, p palette, f *builderForm) {
	l := a.language()
	a.builderHeading(c, p, i18n.BuilderDescriptor, i18n.BuilderDescHint)

	u.Row(c).Shrink(0).FillWidth().Children(func() {
		u.TextArea(c, &f.desc).Height(120).FillWidth().Font("monospace")
	})
	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		if b := u.Button(c, i18n.T(l, i18n.ActionRegisterType)).Shrink(0); b.Clicked() {
			a.registerDescriptor(f)
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionFormatJSON)).Shrink(0); b.Clicked() {
			a.formatDescriptor(f)
		}
	})

	if list := session.Descriptors(); len(list) > 0 {
		for _, d := range list {
			u.Row(c).Height(20).Shrink(0).FillWidth().Children(func() {
				u.Text(c, i18n.Tf(l, i18n.BuilderTypeRow, uint8(d.Type))).Width(72).Shrink(0).
					Font("monospace").FontSize(typeData).TextColor(p.Text)
				names := make([]string, 0, len(d.Elements))
				for _, e := range d.Elements {
					if e.Kind == iec.ElementBytes {
						names = append(names, fmt.Sprintf("%s:%s(%d)", e.Name, e.Kind, e.Size))
						continue
					}
					names = append(names, fmt.Sprintf("%s:%s", e.Name, e.Kind))
				}
				u.Text(c, strings.Join(names, " ")).Font("monospace").FontSize(typeData).
					TextColor(p.TextMuted).Grow(1).SingleLine().Ellipsis("…")
			})
		}
	} else {
		u.Text(c, i18n.T(l, i18n.BuilderNoTypes)).FontSize(typeLabel).TextColor(p.TextMuted)
	}
}

// registerDescriptor validates and installs the typed definition, keeping the
// refusal in place when the registry says no.
func (a *App) registerDescriptor(f *builderForm) {
	d, err := session.ParseDescriptor(f.desc)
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
	d, err := session.ParseDescriptor(f.desc)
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
	f.desc, f.err, f.note = text, "", i18n.T(a.language(), i18n.NoticeJSONFormatted)
	a.redraw()
}

// monitorSection is F4.9: one composed monitoring telegram, and the listener that
// makes this window the receiving end of a reverse session.
func (a *App) monitorSection(c *u.Context, p palette, f *builderForm) {
	l := a.language()
	a.builderHeading(c, p, i18n.BuilderMonitor, i18n.BuilderMonitorHint)

	options := make([]string, 0, len(session.MonitoringTypes))
	for _, t := range session.MonitoringTypes {
		options = append(options, session.MonitoringTypeName(t))
	}
	u.Select(c, &f.monType, options).FillWidth()

	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, "CA").Width(28).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &f.monCA).Width(64).Height(28)
		u.Text(c, " IOA").Width(38).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &f.monIOA).Width(80).Height(28)
		u.Text(c, " "+i18n.T(l, i18n.ColValue)).Width(26).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &f.monValue).Grow(1).Basis(0).Height(28)
	})

	spec, specErr := f.monitoringSpec(l)
	preview := session.Frame{}
	if specErr == nil {
		preview, specErr = a.Sess.ComposeMonitoring(spec, time.Now())
	}
	if specErr != nil {
		u.Text(c, specErr.Error()).FontSize(typeLabel).TextColor(p.Danger).SingleLine().Ellipsis("…")
	} else {
		u.Text(c, preview.Hex()).Font("monospace").FontSize(typeData).TextColor(p.Text).
			SingleLine().Ellipsis("…").FillWidth()
		u.Text(c, preview.Summary).FontSize(typeData).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
	}

	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		send := func() {
			if specErr != nil {
				f.err = specErr.Error()
				a.redraw()
				return
			}
			a.busy = true
			go a.sendMonitoring(spec)
		}
		if b := u.Button(c, i18n.T(l, i18n.ActionSendMonitor)).Shrink(0); b.Clicked() && !a.busy {
			send()
		}
	})

	// The listening end. It is a receiving end, not a simulation: the point table
	// stays empty and an incoming telegram is counted and shown, not answered.
	a.builderHeading(c, p, i18n.BuilderReceiver, i18n.BuilderReceiverHint)
	u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, i18n.FieldListen)).Width(34).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
		u.TextInput(c, &f.listenAddr).Grow(1).Basis(0).Height(28)
	})
	u.Row(c).Height(28).Shrink(0).FillWidth().Children(func() {
		if f.listener == nil {
			if b := u.Button(c, i18n.T(l, i18n.ActionStartListen)).Shrink(0); b.Clicked() {
				a.startListening(f)
			}
		} else if b := u.Button(c, i18n.T(l, i18n.ActionStopListen)).Shrink(0); b.Clicked() {
			_ = f.listener.Close()
			f.listener = nil
			f.note = i18n.T(l, i18n.NoticeListenStopped)
		}
		if f.listener != nil {
			stats := f.listener.Stats()
			u.Text(c, i18n.Tf(l, i18n.BuilderListenerStats,
				f.listener.Addr(), f.listener.Sessions(), stats.Recv, stats.Unhandled)).
				FontSize(typeLabel).TextColor(p.Success).Grow(1).SingleLine().Ellipsis("…")
		}
	})
	if f.listener == nil {
		u.Text(c, i18n.T(l, i18n.BuilderListenerLimit)).
			FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
	}
}

// monitoringSpec turns the pane's text fields into the intent the session sends.
func (f *builderForm) monitoringSpec(l i18n.Lang) (session.MonitoringSpec, error) {
	var typ iec.TypeID
	for _, t := range session.MonitoringTypes {
		if session.MonitoringTypeName(t) == f.monType {
			typ = t
		}
	}
	if typ == 0 {
		return session.MonitoringSpec{}, errors.New(i18n.T(l, i18n.ErrNoMonitorType))
	}
	ca, err := strconv.ParseUint(strings.TrimSpace(f.monCA), 10, 16)
	if err != nil || ca == 0 {
		return session.MonitoringSpec{}, errors.New(i18n.T(l, i18n.ErrCARange))
	}
	ioa, err := strconv.ParseUint(strings.TrimSpace(f.monIOA), 10, 32)
	if err != nil {
		return session.MonitoringSpec{}, errors.New(i18n.T(l, i18n.ErrIOA))
	}
	return session.MonitoringSpec{Type: typ, CA: uint16(ca), IOA: uint32(ioa), Value: f.monValue}, nil
}

// sendHex and sendMonitoring run off the UI thread: both wait on the wire. The
// fields they report into are written under the window's lock, because the frame
// draws them.
func (a *App) sendHex(text string) {
	f := a.builder()
	defer a.endBuilder()
	ctx, cancel := context.WithTimeout(context.Background(), builderTimeout)
	defer cancel()

	frame, err := a.Sess.SendHex(ctx, text)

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

	frame, err := a.Sess.SendMonitoring(ctx, spec)

	a.mu.Lock()
	if err != nil {
		f.err = err.Error()
	} else {
		f.err = ""
		f.note = i18n.Tf(a.language(), i18n.NoticeSentIOA, frame.Type, spec.IOA)
	}
	a.mu.Unlock()
}

// endBuilder clears the in-flight flag and asks for the frame that shows what the
// send reported.
func (a *App) endBuilder() {
	a.mu.Lock()
	a.busy = false
	a.mu.Unlock()
	a.redraw()
}

// startListening binds the address and hands the listener to the pane. A failure
// keeps its reason in place; a listener keeps running until it is stopped.
func (a *App) startListening(f *builderForm) {
	l, err := a.Sess.ListenReverse(context.Background(), session.ReverseOptions{
		Addr: strings.TrimSpace(f.listenAddr),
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
