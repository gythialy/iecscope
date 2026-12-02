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

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// Row and card sizes, in the pixels the canvas is drawn at.
const (
	settingsLabelWidth = 210
	settingsCardWidth  = 900
	// asideMinWidth is the window width below which the aside is dropped: at the
	// 1100 minimum the 900 card leaves 64px beside it, which is not a column.
	asideMinWidth = 1280
)

func (a *App) settingsPane(c *u.Context, p palette) {
	l := a.language()
	u.Column(c).FillWidth().FillHeight().MinHeight(0).Padding(20, 24).Gap(12).Children(func() {
		u.Row(c).Shrink(0).FillWidth().Gap(10).AlignItems(u.Baseline).Children(func() {
			u.Text(c, i18n.T(l, i18n.PageSettings)).FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Text(c, i18n.T(l, i18n.PageSettingsHint)).FontSize(typeData).TextColor(p.TextMuted)
		})

		u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Gap(16).Children(func() {
			a.settingsCard(c, p, l)
			if width, _ := c.Size(); width >= asideMinWidth {
				a.settingsAside(c, p, l)
			}
		})
	})

	// The dialog is a page overlay, not part of a row's layout: opened from a
	// control inside the scrolling card, it still covers the window.
	a.saveSetDialog(c, p, l)
}

// settingsCard is the sheet's left column: one card, its rows separated by the
// single hairline the canvas asks for, scrolling inside the card rather than
// pushing the page.
func (a *App) settingsCard(c *u.Context, p palette, l i18n.Lang) {
	u.Column(c).Width(settingsCardWidth).Shrink(0).FillHeight().MinHeight(0).
		Background(p.Panel).Radius(cardRadius).Border(1, p.Hairline).Children(func() {
		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Gap(1).Dividers(1, p.Hairline).Children(func() {
				a.protocolRows(c, p, l)
				a.addressRows(c, p, l)
				a.windowRows(c, p, l)
				a.setsRow(c, p, l)
				a.agentSection(c, p)
				a.languageRow(c, p, l)
				a.applyRow(c, p, l)
			})
		})
	})
}

// settingsRow is one row: the label column, then whatever the section puts in
// the controls. controls builds them as a row, so a row holding K and W is one
// call with two inputs.
func settingsRow(c *u.Context, p palette, title, desc string, controls func()) {
	u.Row(c).FillWidth().Padding(12, 16).Gap(16).AlignItems(u.Start).Children(func() {
		u.Column(c).Width(settingsLabelWidth).Shrink(0).Gap(2).Children(func() {
			u.Text(c, title).FontSize(typeCaption).Bold().TextColor(p.Text)
			if desc != "" {
				u.Text(c, desc).FontSize(typeHint).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
			}
		})
		u.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(8).Children(controls)
	})
}

// grow is the spacer that sends the trailing hint to the row's end.
func grow(c *u.Context) { u.Row(c).Grow(1).Basis(0) }

// hint is the trailing line that explains a control in place of labelling it.
func hint(c *u.Context, p palette, text string) {
	u.Text(c, text).FontSize(typeHint).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
}

// setInput is one control inside a row: an optional caption the input is named
// by, the input itself, and the validation message the form's next submit wrote.
// Without a caption the input takes name as its accessible name: an unnamed
// text field is a control a screen reader cannot announce, which the layout
// test fails on.
func (a *App) setInput(c *u.Context, p palette, caption, name i18n.Key, value *string, key string, width float32) {
	if caption != "" {
		label := u.Text(c, i18n.T(a.language(), caption)).FontSize(typeHint).TextColor(p.TextMuted)
		u.TextInput(c, value).Width(width).Height(28).LabelledBy(label)
	} else {
		in := u.TextInput(c, value).Width(width).Height(28)
		if name != "" {
			in.Label(i18n.T(a.language(), name))
		}
	}
	if msg, bad := a.form.errs[key]; bad {
		u.Text(c, msg).FontSize(typeHint).TextColor(p.Danger).SingleLine().Ellipsis("…")
	}
}

// short is an input that holds a number or a duration, sized to it.
func (a *App) short(c *u.Context, p palette, caption i18n.Key, value *string, key string) {
	a.setInput(c, p, caption, "", value, key, 64)
}

func (a *App) protocolRows(c *u.Context, p palette, l i18n.Lang) {
	settingsRow(c, p, i18n.T(l, i18n.FieldProtocol), i18n.T(l, i18n.DescProtocol), func() {
		segmented(c, p, &a.form.proto, i18n.T(l, i18n.FieldProtocol), "IEC 104", "IEC 101").
			Shrink(0)
	})
	settingsRow(c, p, i18n.T(l, i18n.FieldCarrier), i18n.T(l, i18n.DescCarrier), func() {
		segmented(c, p, &a.form.carrier, i18n.T(l, i18n.FieldCarrier),
			carrierLabels(l, a.form.proto)...).Shrink(0)
	})
	if a.form.proto == proto104 && a.form.carrier == carrierSpecial {
		a.tlsRows(c, p, l)
	}
}

// addressRows is the station's address and, on a 104 link, the fields that
// describe the bus: the common address, the windows and the four timers. A 101
// line has its own rows below the address instead.
func (a *App) addressRows(c *u.Context, p palette, l i18n.Lang) {
	if a.form.proto == proto101 && a.form.carrier == carrierSpecial {
		a.deviceRow(c, p, l)
	} else {
		settingsRow(c, p, i18n.T(l, i18n.FieldAddr), i18n.T(l, i18n.DescAddr), func() {
			a.setInput(c, p, i18n.FieldHost, "", &a.form.host, "host", 180)
			a.setInput(c, p, i18n.FieldPort, "", &a.form.port, "port", 90)
			grow(c)
			hint(c, p, i18n.T(l, i18n.HintPort))
		})
	}

	settingsRow(c, p, i18n.T(l, i18n.FieldCommonAddr), i18n.T(l, i18n.DescCA), func() {
		a.setInput(c, p, "", i18n.FieldCommonAddr, &a.form.ca, "ca", 90)
		grow(c)
		hint(c, p, i18n.T(l, i18n.HintCA))
	})

	if a.form.proto == proto104 {
		// The originator is not on the canvas: the board was drawn for the
		// Agent group, and dropping the field would leave a parameter the form
		// parses but the operator cannot set.
		settingsRow(c, p, i18n.T(l, i18n.FieldOA), i18n.T(l, i18n.DescOA), func() {
			a.setInput(c, p, "", i18n.FieldOA, &a.form.oa, "oa", 90)
		})
	}

	if a.form.proto == proto101 {
		a.lineRows(c, p, l)
	}
}

// windowRows draws K/W and T0–T3 on one line each, which is what the canvas
// gives them: they are read together, not one per row.
func (a *App) windowRows(c *u.Context, p palette, l i18n.Lang) {
	if a.form.proto != proto104 {
		return
	}
	settingsRow(c, p, i18n.T(l, i18n.FieldWindows), i18n.T(l, i18n.DescWindow), func() {
		a.short(c, p, i18n.FieldK, &a.form.k, "k")
		a.short(c, p, i18n.FieldW, &a.form.w, "w")
		grow(c)
		hint(c, p, i18n.T(l, i18n.HintWindow))
	})
	settingsRow(c, p, i18n.T(l, i18n.FieldTimeouts), i18n.T(l, i18n.DescTimeouts), func() {
		a.short(c, p, i18n.FieldT0, &a.form.t0, "t0")
		a.short(c, p, i18n.FieldT1, &a.form.t1, "t1")
		a.short(c, p, i18n.FieldT2, &a.form.t2, "t2")
		a.short(c, p, i18n.FieldT3, &a.form.t3, "t3")
	})
}

// tlsRows is F1.2's section: the name the peer must prove, the anchors it is
// verified against, an optional client certificate, and the verify switch.
func (a *App) tlsRows(c *u.Context, p palette, l i18n.Lang) {
	text := func(title i18n.Key, desc i18n.Key, value *string, key string) {
		settingsRow(c, p, i18n.T(l, title), i18n.T(l, desc), func() {
			a.setInput(c, p, "", title, value, key, 320)
		})
	}
	text(i18n.FieldTLSName, i18n.DescTLSName, &a.form.tlsName, "tlsName")
	text(i18n.FieldTLSCA, i18n.DescTLSCA, &a.form.tlsCA, "tlsCA")
	text(i18n.FieldTLSCert, i18n.DescTLSCert, &a.form.tlsCert, "tlsCert")
	text(i18n.FieldTLSKey, i18n.DescTLSKey, &a.form.tlsKey, "tlsKey")

	settingsRow(c, p, i18n.T(l, i18n.FieldVerify), i18n.T(l, i18n.DescVerify), func() {
		verify := 0
		if a.form.skipVerify {
			verify = 1
		}
		seg := segmented(c, p, &verify, i18n.T(l, i18n.FieldVerify),
			i18n.T(l, i18n.VerifyStrict), i18n.T(l, i18n.VerifySkip)).Shrink(0)
		if seg.Changed() {
			a.form.skipVerify = verify == 1
		}
		if warn := a.tls().Warning(); warn != "" {
			hint(c, p, warn)
		}
	})
}

// lineRows is the 101 half of the form: the stations' link addresses and the
// link procedure, plus the line settings when a serial port carries it.
func (a *App) lineRows(c *u.Context, p palette, l i18n.Lang) {
	if a.form.carrier == carrierSpecial {
		settingsRow(c, p, i18n.T(l, i18n.FieldBaud), i18n.T(l, i18n.DescBaud), func() {
			a.setInput(c, p, "", i18n.FieldBaud, &a.form.baud, "baud", 90)
		})
		segTextRow(c, p, l, i18n.FieldDataBits, i18n.DescDataBits, &a.form.dataBits, []string{"5", "6", "7", "8"})
		segIndexRow(c, p, l, i18n.FieldParity, i18n.DescParity, &a.form.parity,
			[]string{i18n.T(l, i18n.ParityNone), i18n.T(l, i18n.ParityEven), i18n.T(l, i18n.ParityOdd)})
		segTextRow(c, p, l, i18n.FieldStopBits, i18n.DescStopBits, &a.form.stopBits, []string{"1", "2"})
	}

	settingsRow(c, p, i18n.T(l, i18n.FieldLinkAddr), i18n.T(l, i18n.DescLinkAddr), func() {
		a.setInput(c, p, "", i18n.FieldLinkAddr, &a.form.linkAddr, "linkAddr", 90)
	})
	segIndexRow(c, p, l, i18n.FieldMode, i18n.DescMode, &a.form.mode,
		[]string{i18n.T(l, i18n.ModeUnbalanced), i18n.T(l, i18n.ModeBalanced)})
	if a.form.mode == int(profile.Balanced) {
		settingsRow(c, p, i18n.T(l, i18n.FieldOwnAddr), i18n.T(l, i18n.DescOwnAddr), func() {
			a.setInput(c, p, "", i18n.FieldOwnAddr, &a.form.ownAddr, "ownAddr", 90)
		})
	}
	segTextRow(c, p, l, i18n.FieldAddrLen, i18n.DescAddrLen, &a.form.linkAddrLen, []string{"1", "2"})
	settingsRow(c, p, i18n.T(l, i18n.FieldRetries), i18n.T(l, i18n.DescRetries), func() {
		a.setInput(c, p, "", i18n.FieldRetries, &a.form.retries, "retries", 90)
	})
	// One timer is meaningful on a 101 line: t1 bounds one request/response
	// exchange, which is how long a polled station may take to answer.
	settingsRow(c, p, i18n.T(l, i18n.FieldT1), i18n.T(l, i18n.DescT1), func() {
		a.setInput(c, p, "", i18n.FieldT1, &a.form.t1, "t1", 90)
	})
}

// segTextRow is a row whose chosen segment is written back as the text the form
// later parses, so a segmented control and a typed field share one validator.
func segTextRow(c *u.Context, p palette, lang i18n.Lang, title, desc i18n.Key, value *string, labels []string) {
	settingsRow(c, p, i18n.T(lang, title), i18n.T(lang, desc), func() {
		chosen := 0
		for i, l := range labels {
			if l == *value {
				chosen = i
				break
			}
		}
		seg := segmented(c, p, &chosen, i18n.T(lang, title), labels...).Shrink(0)
		if seg.Changed() && chosen >= 0 && chosen < len(labels) {
			*value = labels[chosen]
		}
	})
}

func segIndexRow(c *u.Context, p palette, l i18n.Lang, title, desc i18n.Key, value *int, labels []string) {
	settingsRow(c, p, i18n.T(l, title), i18n.T(l, desc), func() {
		segmented(c, p, value, i18n.T(l, title), labels...).Shrink(0)
	})
}

// deviceRow is the serial port picker. The list is a plain directory read, so a
// port plugged in while the panel is open is offered without a restart; the
// hotplug ticker is what makes the frame happen while nothing else moves.
func (a *App) deviceRow(c *u.Context, p palette, l i18n.Lang) {
	a.startHotplug()
	a.pollDevices(false)

	settingsRow(c, p, i18n.T(l, i18n.FieldDevice), i18n.T(l, i18n.DescDevice), func() {
		u.Column(c).Grow(1).Basis(0).Gap(6).Children(func() {
			u.Row(c).FillWidth().Gap(8).Children(func() {
				a.setInput(c, p, "", i18n.FieldDevice, &a.form.device, "device", 300)
				if b := u.Button(c, i18n.T(l, i18n.ActionRefresh)).Shrink(0); b.Clicked() {
					a.pollDevices(true)
				}
			})
			if len(a.form.devices) == 0 {
				dir := session.DefaultDeviceDir
				if a.form.watch != nil {
					dir = a.form.watch.Dir()
				}
				u.Text(c, i18n.Tf(l, i18n.DeviceNone, dir)).FontSize(typeHint).TextColor(p.TextMuted)
				return
			}
			u.Row(c).FillWidth().Gap(6).Children(func() {
				for i, d := range a.form.devices {
					if i == maxDeviceButtons {
						u.Text(c, i18n.Tf(l, i18n.DeviceMore, len(a.form.devices)-maxDeviceButtons)).
							FontSize(typeHint).TextColor(p.TextMuted)
						break
					}
					dev := d
					if b := u.Button(c, dev.Name).Shrink(0); b.Clicked() {
						a.form.device = dev.Path
					}
				}
			})
			if a.form.devMsg != "" {
				u.Text(c, a.form.devMsg).FontSize(typeHint).TextColor(p.Warning).SingleLine().Ellipsis("…")
			}
		})
	})
}

// languageRow is the two-language switch as a select, one of the page's rows.
func (a *App) languageRow(c *u.Context, p palette, l i18n.Lang) {
	settingsRow(c, p, i18n.T(l, i18n.FieldLanguage), i18n.T(l, i18n.DescLanguage), func() {
		chosen := i18n.T(l, i18n.LangZH)
		if l == i18n.EN {
			chosen = i18n.T(l, i18n.LangEN)
		}
		// The select writes what it shows; the language it stands for is mapped
		// back by position, so a catalogue edit cannot silently switch it.
		u.Select(c, &chosen, []string{i18n.T(l, i18n.LangZH), i18n.T(l, i18n.LangEN)}).
			Width(160).Label(i18n.T(l, i18n.FieldLanguage)).
			OnChange(func() {
				next := i18n.ZH
				if chosen == i18n.T(l, i18n.LangEN) {
					next = i18n.EN
				}
				a.setLanguage(next)
			})
		grow(c)
		hint(c, p, i18n.T(l, i18n.HintLanguage))
	})
}

// applyRow is the page's one action, where the canvas puts it: in the control
// column of the last row.
func (a *App) applyRow(c *u.Context, p palette, l i18n.Lang) {
	u.Row(c).FillWidth().Padding(14, 16).Gap(16).Children(func() {
		u.Column(c).Width(settingsLabelWidth).Shrink(0)
		if b := u.PrimaryButton(c, i18n.T(l, i18n.ActionApplyConnect)).Shrink(0); b.Clicked() && !a.busy {
			a.applyAndConnect()
		}
	})
}

// settingsAside is the reference column: what the four states mean, the two
// links, the gate, and where the settings live. It is dropped below
// asideMinWidth rather than squeezed into a 64px column.
func (a *App) settingsAside(c *u.Context, p palette, l i18n.Lang) {
	u.Column(c).Grow(1).Basis(0).MinWidth(320).FillHeight().MinHeight(0).Children(func() {
		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Gap(12).Children(func() {
				a.asideStatuses(c, p, l)
				a.asideLinks(c, p, l)
				a.asideGate(c, p, l)
				a.asideConfig(c, p, l)
			})
		})
	})
}

// asideCard is one reference card: a heading over a hairline, then its body.
func asideCard(c *u.Context, p palette, title string, body func()) {
	u.Column(c).FillWidth().Background(p.Panel).Radius(cardRadius).Border(1, p.Hairline).Children(func() {
		u.Row(c).FillWidth().Padding(11, 14).BorderWidth(0, 0, 1, 0).BorderColor(p.Hairline).Children(func() {
			u.Text(c, title).FontSize(typeData).Bold().TextColor(p.Text)
		})
		u.Column(c).FillWidth().Padding(10, 14).Children(body)
	})
}

func (a *App) asideStatuses(c *u.Context, p palette, l i18n.Lang) {
	asideCard(c, p, i18n.T(l, i18n.AsideStatusTitle), func() {
		statusRef(c, p, i18n.T(l, i18n.MCPListening), p.OkBG, p.OkInk, true,
			i18n.T(l, i18n.AsideOkBody), i18n.T(l, i18n.AsideOkNote), false)
		statusRef(c, p, i18n.T(l, i18n.MCPPortTaken), p.ErrBG, p.ErrInk, false,
			i18n.T(l, i18n.AsidePortBody), i18n.T(l, i18n.AsidePortNote), false)
		statusRef(c, p, i18n.T(l, i18n.MCPTokenBad), p.ErrBG, p.ErrInk, false,
			i18n.T(l, i18n.AsideTokenBody), i18n.T(l, i18n.AsideTokenNote), false)
		statusRef(c, p, i18n.T(l, i18n.MCPControlOn), p.WarnBG, p.WarnInk, false,
			i18n.T(l, i18n.AsideCtrlBody), i18n.T(l, i18n.AsideCtrlNote), true)
	})
}

// statusRef is one line of the state reference: the chip, what it says, and the
// consequence under it.
func statusRef(c *u.Context, p palette, chip string, bg, ink u.Color, dot bool, body, note string, last bool) {
	row := u.Row(c).FillWidth().Padding(8, 0).Gap(10).AlignItems(u.Start)
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(p.Hairline)
	}
	row.Children(func() {
		statusChip(c, chip, bg, ink, dot)
		u.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
			u.Text(c, body).FontSize(typeData).TextColor(p.Text)
			u.Text(c, note).FontSize(typeHint).TextColor(p.TextMuted)
		})
	})
}

func (a *App) asideLinks(c *u.Context, p palette, l i18n.Lang) {
	asideCard(c, p, i18n.T(l, i18n.AsideLinksTitle), func() {
		kvAside(c, p, i18n.T(l, i18n.AsideWindowLink), i18n.T(l, i18n.AsideWindowBody))
		kvAside(c, p, i18n.T(l, i18n.AsideAgentLink), i18n.T(l, i18n.AsideAgentBody))
		u.Text(c, i18n.T(l, i18n.AsideLinksNote)).FontSize(typeHint).TextColor(p.TextMuted).
			Padding(4, 0)
	})
}

func (a *App) asideGate(c *u.Context, p palette, l i18n.Lang) {
	asideCard(c, p, i18n.T(l, i18n.AsideGateTitle), func() {
		kvAside(c, p, i18n.T(l, i18n.AsideGateReadOnly), i18n.T(l, i18n.AsideGateReadBody))
		kvAside(c, p, i18n.T(l, i18n.AsideGateControl), i18n.T(l, i18n.AsideGateCtrlBody))
	})
}

func kvAside(c *u.Context, p palette, key, value string) {
	u.Row(c).FillWidth().Padding(3, 0).Gap(10).AlignItems(u.Baseline).Children(func() {
		u.Text(c, key).Width(76).Shrink(0).FontSize(typeHint).TextColor(p.TextMuted)
		u.Text(c, value).Grow(1).Basis(0).FontSize(typeData).TextColor(p.Text)
	})
}

func (a *App) asideConfig(c *u.Context, p palette, l i18n.Lang) {
	asideCard(c, p, i18n.T(l, i18n.AsideConfigTitle), func() {
		u.Column(c).FillWidth().Padding(8, 9).Radius(7).Background(p.Sunken).
			Border(1, p.Hairline).Children(func() {
			u.Text(c, a.configDir()).Font("monospace").FontSize(typeHint).TextColor(p.TextMuted)
		})
		u.Text(c, i18n.T(l, i18n.AsideConfigNote)).FontSize(typeHint).TextColor(p.TextMuted).
			Padding(6, 0, 0, 0)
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
