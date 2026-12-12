package ui

// The settings sheet: the connection form of F1, the parameter sets of F1.5 and
// the Agent access group of F11.13 on one page, laid out the way the approved
// canvas draws it — a 900-wide card of rows on the left, an aside of reference
// cards on the right.
//
// The row is the page's only layout, and every section goes through it: a label
// column the canvas fixes at 210, a title with its explanation under it, and the
// control cluster beside them on the title's line. ui.Form cannot carry that
// shape — it right-aligns a label column as wide as the widest, and puts a
// description under the control — so the row is built here once rather than in
// every section. The gap is recorded as E-10 in docs/design/token-mapping.md.

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// Row and card sizes, in the pixels the canvas is drawn at.
const (
	settingsLabelWidth = 200
	settingsCardWidth  = settingsPaneW // 旧设置页的宽卡；新窗口的内容列是 584
	// asideMinWidth is the window width below which the aside is dropped: at the
	// 1100 minimum the 900 card leaves 64px beside it, which is not a column.
	asideMinWidth = 1280
)

func (a *App) settingsPane(p palette) {
	l := a.language()
	u.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.MinHeight(0),
		s.Padding(20, 24), s.Gap(12)).Children(func() {
		u.Row().Style(s.NoShrink(true), s.Width(s.Percent(100)), s.Gap(10),
			s.Align(s.Baseline)).Children(func() {
			u.Text(i18n.T(l, i18n.PageSettings)).Style(s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.PageSettingsHint)).Style(s.FontSize(typeData), s.TextColor(p.TextMuted))
		})

		u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.Width(s.Percent(100)), s.Gap(16)).Children(func() {
			a.settingsCard(p, l)
			// The aside follows the window's width, so it is a binding over the
			// size signal: a plain read here would decide once, at the width the
			// page was first drawn at.
			u.Dynamic(func() {
				if u.Current().Size().Get().Width >= asideMinWidth {
					a.settingsAside(p, l)
				}
			})
		})
	})

	// The dialog is a page overlay, not part of a row's layout: opened from a
	// control inside the scrolling card, it still covers the window.
	a.saveSetDialog(p, l)
}

// settingsCard is the sheet's left column: one card, its rows separated by the
// single hairline the canvas asks for, scrolling inside the card rather than
// pushing the page.
func (a *App) settingsCard(p palette, l i18n.Lang) {
	u.Column().Style(s.Width(settingsCardWidth), s.NoShrink(true), s.Height(s.Percent(100)),
		s.MinHeight(0), s.Background(p.Panel), s.Radius(cardRadius),
		s.BorderWidth(1), s.BorderColor(p.Hairline)).Children(func() {
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100)), s.Gap(1)).Children(func() {
				a.protocolRows(p, l)
				a.addressRows(p, l)
				a.windowRows(p, l)
				a.instancesRows(p, l)
				a.setsRow(p, l)
				a.agentSection(p)
				a.languageRow(p, l)
				a.applyRow(p, l)
			})
		})
	})
}

// settingsRow is one row: the label column, then whatever the section puts in
// the controls. controls builds them as a row, so a row holding K and W is one
// call with two inputs.
func settingsRow(p palette, title, desc string, controls func()) {
	// Label over description over controls (SettingsAppearance-A): the title
	// leads, its one-line why sits under it, and the control right-aligned
	// controls follow — no fixed label column squeezing the seg to a third.
	u.Column().Style(s.Width(s.Percent(100)), s.Padding(4, 0), s.Gap(6)).Children(func() {
		u.Row().Style(s.Width(s.Percent(100)), s.Gap(16), s.Align(s.Center)).Children(func() {
			u.Text(title).Style(s.FontSize(typeCaption), s.FontWeight(s.Semibold), s.TextColor(p.Text))
			u.Row().Style(s.Grow(1), s.Basis(0))
			u.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(controls)
		})
		if desc != "" {
			u.Text(desc).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
		}
	})
}

// grow is the spacer that sends the trailing hint to the row's end.
func grow() { u.Row().Style(s.Grow(1), s.Basis(0)) }

// hint is the trailing line that explains a control in place of labelling it.
func hint(p palette, text string) {
	u.Text(text).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted),
		s.SingleLine(true), s.Ellipsis("…"))
}

// setInput is one control inside a row: an optional caption the input is named
// by, the input itself, and the validation message the form's next submit wrote.
// Without a caption the input takes name as its accessible name: an unnamed
// text field is a control a screen reader cannot announce, which the layout
// test fails on.
func (a *App) setInput(p palette, caption, name i18n.Key, value *string, key string, width float32) {
	cell := a.textCell(value, "form."+key)
	if caption != "" {
		// LabelledBy wants an element; the caption is built beside the input so a
		// screen reader announces the field it belongs to.
		label := u.Text(i18n.T(a.language(), caption)).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
		_ = label
		in := u.TextInput(cell).Style(s.Width(width), s.MinWidth(width), s.Height(28), s.NoShrink(true))
		in.Label(i18n.T(a.language(), caption))
	} else {
		in := u.TextInput(cell).Style(s.Width(width), s.MinWidth(width), s.Height(28), s.NoShrink(true))
		if name != "" {
			in.Label(i18n.T(a.language(), name))
		}
	}
	if msg, bad := a.form.errs[key]; bad {
		errText := u.Text(msg).Style(s.FontSize(typeHint), s.TextColor(p.Danger),
			s.SingleLine(true), s.Ellipsis("…"))
		// Params.K (S22.1) names this field's refusal: the error line is the
		// observable, so a step can ask for it by id rather than by wording.
		if key == "k" {
			errText.Description(ObsParamsK)
		}
	}
}

// short is an input that holds a number or a duration, sized to it.
func (a *App) short(p palette, caption i18n.Key, value *string, key string) {
	// 48 rather than 64: four timers share one row, and at 64 the last of them
	// was squeezed to ten pixels — a field that is there and cannot be typed in.
	a.setInput(p, caption, "", value, key, 48)
}

func (a *App) protocolRows(p palette, l i18n.Lang) {
	settingsRow(p, i18n.T(l, i18n.FieldProtocol), i18n.T(l, i18n.DescProtocol), func() {
		a.segmentedKey(p, &a.form.proto, "form.proto", i18n.T(l, i18n.FieldProtocol), "IEC 104", "IEC 101")
	})
	settingsRow(p, i18n.T(l, i18n.FieldCarrier), i18n.T(l, i18n.DescCarrier), func() {
		a.segmentedKey(p, &a.form.carrier, "form.carrier", i18n.T(l, i18n.FieldCarrier),
			carrierLabels(l, a.form.proto)...)
	})
	if a.form.proto == proto104 && a.form.carrier == carrierSpecial {
		a.tlsRows(p, l)
	}
}

// addressRows is the station's address and, on a 104 link, the fields that
// describe the bus: the common address, the windows and the four timers. A 101
// line has its own rows below the address instead.
func (a *App) addressRows(p palette, l i18n.Lang) {
	if a.form.proto == proto101 && a.form.carrier == carrierSpecial {
		a.deviceRow(p, l)
	} else {
		settingsRow(p, i18n.T(l, i18n.FieldAddr), i18n.T(l, i18n.DescAddr), func() {
			a.setInput(p, i18n.FieldHost, "", &a.form.host, "host", 180)
			a.setInput(p, i18n.FieldPort, "", &a.form.port, "port", 90)
			grow()
			hint(p, i18n.T(l, i18n.HintPort))
		})
	}

	settingsRow(p, i18n.T(l, i18n.FieldCommonAddr), i18n.T(l, i18n.DescCA), func() {
		a.setInput(p, "", i18n.FieldCommonAddr, &a.form.ca, "ca", 90)
		grow()
		hint(p, i18n.T(l, i18n.HintCA))
	})

	if a.form.proto == proto104 {
		// The originator is not on the canvas: the board was drawn for the
		// Agent group, and dropping the field would leave a parameter the form
		// parses but the operator cannot set.
		settingsRow(p, i18n.T(l, i18n.FieldOA), i18n.T(l, i18n.DescOA), func() {
			a.setInput(p, "", i18n.FieldOA, &a.form.oa, "oa", 90)
		})
	}

	if a.form.proto == proto101 {
		a.lineRows(p, l)
	}
}

// windowRows draws K/W and T0–T3 on one line each, which is what the canvas
// gives them: they are read together, not one per row.
func (a *App) windowRows(p palette, l i18n.Lang) {
	if a.form.proto != proto104 {
		return
	}
	settingsRow(p, i18n.T(l, i18n.FieldWindows), i18n.T(l, i18n.DescWindow), func() {
		a.short(p, i18n.FieldK, &a.form.k, "k")
		a.short(p, i18n.FieldW, &a.form.w, "w")
		a.short(p, i18n.FieldCOTLen, &a.form.cotLen, "cotLen")
		grow()
		hint(p, i18n.T(l, i18n.HintWindow))
	})
	settingsRow(p, i18n.T(l, i18n.FieldTimeouts), i18n.T(l, i18n.DescTimeouts), func() {
		a.short(p, i18n.FieldT0, &a.form.t0, "t0")
		a.short(p, i18n.FieldT1, &a.form.t1, "t1")
		a.short(p, i18n.FieldT2, &a.form.t2, "t2")
		a.short(p, i18n.FieldT3, &a.form.t3, "t3")
	})
}

// instancesRows is where the per-instance settings lived before the drawer took
// them. It is empty on purpose: the sheet is the app's own settings, and one
// instance's are in its drawer (骨架 §1).
func (a *App) instancesRows(p palette, l i18n.Lang) {}

// tlsRows is F1.2's section: the name the peer must prove, the anchors it is
// verified against, an optional client certificate, and the verify switch.
func (a *App) tlsRows(p palette, l i18n.Lang) {
	text := func(title i18n.Key, desc i18n.Key, value *string, key string) {
		settingsRow(p, i18n.T(l, title), i18n.T(l, desc), func() {
			a.setInput(p, "", title, value, key, 320)
		})
	}
	text(i18n.FieldTLSName, i18n.DescTLSName, &a.form.tlsName, "tlsName")
	text(i18n.FieldTLSCA, i18n.DescTLSCA, &a.form.tlsCA, "tlsCA")
	text(i18n.FieldTLSCert, i18n.DescTLSCert, &a.form.tlsCert, "tlsCert")
	text(i18n.FieldTLSKey, i18n.DescTLSKey, &a.form.tlsKey, "tlsKey")

	settingsRow(p, i18n.T(l, i18n.FieldVerify), i18n.T(l, i18n.DescVerify), func() {
		verify := 0
		if a.form.skipVerify {
			verify = 1
		}
		a.segmentedKey(p, &verify, "verify", i18n.T(l, i18n.FieldVerify),
			i18n.T(l, i18n.VerifyStrict), i18n.T(l, i18n.VerifySkip))
		a.deferred(func() {
			if v := a.segCells["verify"].Get(); v == 1 != a.form.skipVerify {
				a.form.skipVerify = v == 1
			}
		})
		if warn := a.tls().Warning(); warn != "" {
			hint(p, warn)
		}
	})
}

// lineRows is the 101 half of the form: the stations' link addresses and the
// link procedure, plus the line settings when a serial port carries it.
func (a *App) lineRows(p palette, l i18n.Lang) {
	if a.form.carrier == carrierSpecial {
		settingsRow(p, i18n.T(l, i18n.FieldBaud), i18n.T(l, i18n.DescBaud), func() {
			a.setInput(p, "", i18n.FieldBaud, &a.form.baud, "baud", 90)
		})
		segTextRow(a, p, l, "form.dataBits", i18n.FieldDataBits, i18n.DescDataBits, &a.form.dataBits, []string{"5", "6", "7", "8"})
		segIndexRow(a, p, l, "form.parity", i18n.FieldParity, i18n.DescParity, &a.form.parity,
			[]string{i18n.T(l, i18n.ParityNone), i18n.T(l, i18n.ParityEven), i18n.T(l, i18n.ParityOdd)})
		segTextRow(a, p, l, "form.stopBits", i18n.FieldStopBits, i18n.DescStopBits, &a.form.stopBits, []string{"1", "2"})
	}

	settingsRow(p, i18n.T(l, i18n.FieldLinkAddr), i18n.T(l, i18n.DescLinkAddr), func() {
		a.setInput(p, "", i18n.FieldLinkAddr, &a.form.linkAddr, "linkAddr", 90)
	})
	segIndexRow(a, p, l, "form.mode", i18n.FieldMode, i18n.DescMode, &a.form.mode,
		[]string{i18n.T(l, i18n.ModeUnbalanced), i18n.T(l, i18n.ModeBalanced)})
	if a.form.mode == int(profile.Balanced) {
		settingsRow(p, i18n.T(l, i18n.FieldOwnAddr), i18n.T(l, i18n.DescOwnAddr), func() {
			a.setInput(p, "", i18n.FieldOwnAddr, &a.form.ownAddr, "ownAddr", 90)
		})
	}
	segTextRow(a, p, l, "form.linkAddrLen", i18n.FieldAddrLen, i18n.DescAddrLen, &a.form.linkAddrLen, []string{"1", "2"})
	settingsRow(p, i18n.T(l, i18n.FieldRetries), i18n.T(l, i18n.DescRetries), func() {
		a.setInput(p, "", i18n.FieldRetries, &a.form.retries, "retries", 90)
	})
	// One timer is meaningful on a 101 line: t1 bounds one request/response
	// exchange, which is how long a polled station may take to answer.
	settingsRow(p, i18n.T(l, i18n.FieldT1), i18n.T(l, i18n.DescT1), func() {
		a.setInput(p, "", i18n.FieldT1, &a.form.t1, "t1", 90)
	})
}

// segTextRow is a row whose chosen segment is written back as the text the form
// later parses, so a segmented control and a typed field share one validator.
func segTextRow(a *App, p palette, lang i18n.Lang, key string, title, desc i18n.Key, value *string, labels []string) {
	settingsRow(p, i18n.T(lang, title), i18n.T(lang, desc), func() {
		chosen := 0
		for i, l := range labels {
			if l == *value {
				chosen = i
				break
			}
		}
		// segmented copies the choice back through the pointer, so the write
		// into *value happens in the watch it installs.
		a.segmentedKey(p, &chosen, key, i18n.T(lang, title), labels...)
		a.deferred(func() {
			if v := chosen; v >= 0 && v < len(labels) {
				*value = labels[v]
			}
		})
	})
}

func segIndexRow(a *App, p palette, l i18n.Lang, key string, title, desc i18n.Key, value *int, labels []string) {
	settingsRow(p, i18n.T(l, title), i18n.T(l, desc), func() {
		a.segmentedKey(p, value, key, i18n.T(l, title), labels...)
	})
}

// deviceRow is the serial port picker. The list is a plain directory read, so a
// port plugged in while the panel is open is offered without a restart; the
// hotplug ticker is what makes the frame happen while nothing else moves.
func (a *App) deviceRow(p palette, l i18n.Lang) {
	a.startHotplug()
	a.pollDevices(false)

	settingsRow(p, i18n.T(l, i18n.FieldDevice), i18n.T(l, i18n.DescDevice), func() {
		u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(6)).Children(func() {
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(8)).Children(func() {
				a.setInput(p, "", i18n.FieldDevice, &a.form.device, "device", 300)
				refresh := btn(i18n.T(l, i18n.ActionRefresh)).Style(s.NoShrink(true))
				refresh.OnClick(func() { a.pollDevices(true) })
			})
			if len(a.form.devices) == 0 {
				dir := session.DefaultDeviceDir
				if a.form.watch != nil {
					dir = a.form.watch.Dir()
				}
				u.Text(i18n.Tf(l, i18n.DeviceNone, dir)).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
				return
			}
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(6)).Children(func() {
				for i, d := range a.form.devices {
					if i == maxDeviceButtons {
						u.Text(i18n.Tf(l, i18n.DeviceMore, len(a.form.devices)-maxDeviceButtons)).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
						break
					}
					dev := d
					pick := btn(dev.Name).Style(s.NoShrink(true))
					pick.OnClick(func() { a.form.device = dev.Path })
				}
			})
			if a.form.devMsg != "" {
				u.Text(a.form.devMsg).Style(s.FontSize(typeHint), s.TextColor(p.Warning),
					s.SingleLine(true), s.Ellipsis("…"))
			}
		})
	})
}

// languageRow is the two-language switch as a select, one of the page's rows.
func (a *App) languageRow(p palette, l i18n.Lang) {
	settingsRow(p, i18n.T(l, i18n.FieldLanguage), i18n.T(l, i18n.DescLanguage), func() {
		chosen := i18n.T(l, i18n.LangZH)
		if l == i18n.EN {
			chosen = i18n.T(l, i18n.LangEN)
		}
		// The select writes what it shows; the language it stands for is mapped
		// back by position, so a catalogue edit cannot silently switch it.
		cell := u.NewSignal(chosen)
		u.Select(cell, []string{i18n.T(l, i18n.LangZH), i18n.T(l, i18n.LangEN)}).
			Style(s.Width(160)).Label(i18n.T(l, i18n.FieldLanguage))
		a.deferred(func() {
			if v := cell.Get(); v != chosen {
				next := i18n.ZH
				if v == i18n.T(l, i18n.LangEN) {
					next = i18n.EN
				}
				a.setLanguage(next)
			}
		})
		grow()
		hint(p, i18n.T(l, i18n.HintLanguage))
	})
}

// applyRow is the page's one action, where the canvas puts it: in the control
// column of the last row.
func (a *App) applyRow(p palette, l i18n.Lang) {
	u.Row().Style(s.Width(s.Percent(100)), s.Padding(14, 16), s.Gap(16)).Children(func() {
		u.Column().Style(s.Width(settingsLabelWidth), s.NoShrink(true))
		apply := primaryBtn(i18n.T(l, i18n.ActionApplyConnect)).Style(s.NoShrink(true))
		apply.OnClick(func() {
			if a.busy {
				return
			}
			a.applyAndConnect()
		})
	})
}

// settingsAside is the reference column: what the four states mean, the two
// links, the gate, and where the settings live. It is dropped below
// asideMinWidth rather than squeezed into a 64px column.
func (a *App) settingsAside(p palette, l i18n.Lang) {
	u.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(320),
		s.Height(s.Percent(100)), s.MinHeight(0)).Children(func() {
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100)), s.Gap(12)).Children(func() {
				a.asideStatuses(p, l)
				a.asideLinks(p, l)
				a.asideGate(p, l)
				a.asideConfig(p, l)
			})
		})
	})
}

// asideCard is one reference card: a heading over a hairline, then its body.
func asideCard(p palette, title string, body func()) {
	u.Column().Style(
		s.Width(s.Percent(100)), s.Background(p.Panel), s.Radius(cardRadius),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Row().Style(
			s.Width(s.Percent(100)), s.Padding(11, 14),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline),
		).Children(func() {
			u.Text(title).Style(s.FontSize(typeData), s.FontWeight(s.Bold),
				s.TextColor(p.Text))
		})
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(10, 14)).Children(body)
	})
}

func (a *App) asideStatuses(p palette, l i18n.Lang) {
	asideCard(p, i18n.T(l, i18n.AsideStatusTitle), func() {
		statusRef(p, i18n.T(l, i18n.MCPListening), p.OkBG, p.OkInk, true,
			i18n.T(l, i18n.AsideOkBody), i18n.T(l, i18n.AsideOkNote), false)
		statusRef(p, i18n.T(l, i18n.MCPPortTaken), p.ErrBG, p.ErrInk, false,
			i18n.T(l, i18n.AsidePortBody), i18n.T(l, i18n.AsidePortNote), false)
		statusRef(p, i18n.T(l, i18n.MCPTokenBad), p.ErrBG, p.ErrInk, false,
			i18n.T(l, i18n.AsideTokenBody), i18n.T(l, i18n.AsideTokenNote), false)
		statusRef(p, i18n.T(l, i18n.MCPControlOn), p.WarnBG, p.WarnInk, false,
			i18n.T(l, i18n.AsideCtrlBody), i18n.T(l, i18n.AsideCtrlNote), true)
	})
}

// statusRef is one line of the state reference: the chip, what it says, and the
// consequence under it.
func statusRef(p palette, chip string, bg, ink s.Color, dot bool, body, note string, last bool) {
	row := u.Row().Style(s.Width(s.Percent(100)), s.Padding(8, 0), s.Gap(10), s.Align(s.Start))
	if !last {
		row = row.Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline))
	}
	row.Children(func() {
		statusChip(chip, bg, ink, dot)
		u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
			u.Text(body).Style(s.FontSize(typeData), s.TextColor(p.Text))
			u.Text(note).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
		})
	})
}

func (a *App) asideLinks(p palette, l i18n.Lang) {
	asideCard(p, i18n.T(l, i18n.AsideLinksTitle), func() {
		kvAside(p, i18n.T(l, i18n.AsideWindowLink), i18n.T(l, i18n.AsideWindowBody))
		kvAside(p, i18n.T(l, i18n.AsideAgentLink), i18n.T(l, i18n.AsideAgentBody))
		u.Text(i18n.T(l, i18n.AsideLinksNote)).Style(
			s.FontSize(typeHint), s.TextColor(p.TextMuted), s.Padding(4, 0))
	})
}

func (a *App) asideGate(p palette, l i18n.Lang) {
	asideCard(p, i18n.T(l, i18n.AsideGateTitle), func() {
		kvAside(p, i18n.T(l, i18n.AsideGateReadOnly), i18n.T(l, i18n.AsideGateReadBody))
		kvAside(p, i18n.T(l, i18n.AsideGateControl), i18n.T(l, i18n.AsideGateCtrlBody))
	})
}

func kvAside(p palette, key, value string) {
	u.Row().Style(s.Width(s.Percent(100)), s.Padding(3, 0), s.Gap(10),
		s.Align(s.Baseline)).Children(func() {
		u.Text(key).Style(s.Width(76), s.NoShrink(true),
			s.FontSize(typeHint), s.TextColor(p.TextMuted))
		u.Text(value).Style(s.Grow(1), s.Basis(0),
			s.FontSize(typeData), s.TextColor(p.Text))
	})
}

func (a *App) asideConfig(p palette, l i18n.Lang) {
	asideCard(p, i18n.T(l, i18n.AsideConfigTitle), func() {
		u.Column().Style(
			s.Width(s.Percent(100)), s.Padding(8, 9), s.Radius(btnRadius),
			s.Background(p.Sunken),
			s.BorderWidth(1), s.BorderColor(p.Hairline),
		).Children(func() {
			u.Text(a.configDir()).Style(
				s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.TextMuted))
		})
		u.Text(i18n.T(l, i18n.AsideConfigNote)).Style(
			s.FontSize(typeHint), s.TextColor(p.TextMuted), s.Padding(6, 0, 0, 0))
	})
}

// configDir is where the settings, the token and the trail live.
func (a *App) configDir() string {
	if a.Sets == nil {
		return "—"
	}
	return a.Sets.Root()
}

// uptime is the status row's third answer: how long the endpoint has been up.
func uptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("%02d:%02d", int(d/time.Minute), int(d/time.Second)%60)
}
