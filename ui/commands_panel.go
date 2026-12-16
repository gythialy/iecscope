package ui

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/session"
)

// commandsPanel is the canvas's 命令 view (Workspace-A: main > section.cmd +
// section.log): a heading over the form card, the form's fields in it, what will
// be sent, then the send row. The result history sits beside
// it, which is the board's .log half.
func (a *App) commandsPanel(p palette) {
	l := a.language()
	if a.residentOpen == nil {
		a.residentOpen = u.NewSignal(false)
	}
	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
	).Children(func() {
		u.Row().Style(
			s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		).Children(func() {
			// The command column: the board's section.cmd — heading, card, send row,
			// target line, and the two request families below them.
			// The board's .cmd: the left half of the workspace, as wide as what the
			// resident log leaves it. A fixed 560 was a column that stopped short of
			// the card the board draws across the whole half.
			// The command column scrolls. It holds the form, the send row, the target
			// line and two more request families (F4.7 counters, F4.8 parameters); at
			// 900px tall those last blocks were pushed to the bottom and squeezed —
			// 发参数 ended up 2px high at y=898, inside the window and impossible to
			// press. A column that cannot scroll cannot show its fourth block.
			// The left column is a card, like resultsTable on the right: one
			// bordered surface holding heading, form card, send row and the two
			// extra families. It scrolls as a whole when the families below the
			// fold need room; the send row is part of that scroll surface, not
			// a second one beside it.
			paneCard(p, s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				if a.cmdScroll == nil {
					a.cmdScroll = u.NewScrollState()
				}
				u.ScrollView().TrackScroll(a.cmdScroll).Style(
					s.Grow(1), s.Basis(0), s.Width(s.Percent(100)), s.MinWidth(0), s.MinHeight(0),
				).Children(func() {
					u.Column().Style(
						s.Width(s.Percent(100)), s.MinWidth(0), s.NoShrink(true),
						s.Padding(16), s.Gap(12),
					).Children(func() {
						// .cmd-h: the family and its one-line hint.
						u.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Baseline)).Children(func() {
							// The board's section heading is 过程命令; the family on
							// screen is named again by the card's own picker below.
							u.Text(i18n.T(l, i18n.CommandsTitle)).Style(
								s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
							u.Text(a.commandHint(l)).Style(
								s.FontSize(typeLabel), s.TextColor(p.TextMuted))
						})

						// .card: the fields, on the panel surface with the canvas's radius.
						// No Grow: the card takes the height its fields need, and the send row
						// below it stays on screen. A card that grows pushes everything after
						// it out of the column.
						surfaceCard(p, s.Width(s.Percent(100)), s.NoShrink(true),
							s.Padding(14, 16), s.Gap(10),
						).Children(func() {
							a.commandKindField(p, l)
							u.Row().Style(s.Width(s.Percent(100)), s.Gap(12), s.NoShrink(true)).Children(func() {
								u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
									u.Text(i18n.T(l, i18n.FieldCA)).Style(
										s.FontSize(typeLabel), s.TextColor(p.TextMuted))
									// The instance's own CA, not the link's: a station answers
									// masters on its own address, and a master's link carries
									// the address it dials. Reading the link here showed 0 on a
									// station, which is the one case where the two differ.
									valueBox(p).Children(func() {
										u.Text(func() string {
											_ = a.tick.Get()
											return fmt.Sprint(a.instanceCA())
										}).Style(s.Font("monospace"), s.FontSize(typeName), s.TextColor(p.Text),
											s.SingleLine(true), s.Ellipsis("…"))
									})
								})
								u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
									u.Text(i18n.T(l, i18n.FieldIOA)).Style(
										s.FontSize(typeLabel), s.TextColor(p.TextMuted))
									ioaIn := boxedInput(p, a.textCell(&a.cmd.ioa, "cmd.ioa"),
										s.Width(s.Percent(100)))
									ioaIn.Label(i18n.T(l, i18n.FieldIOA))
								})
							})
							a.commandValueField(p, l)
							a.commandQualifierRow(p, l)
							if a.cmd.kind.allowSBE() {
								u.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
									u.Text(i18n.T(l, i18n.CmdSBE)).Style(
										s.FontSize(typeLabel), s.TextColor(p.TextMuted))
									a.sbePill(p, l)
									u.Text(i18n.T(l, i18n.CmdSBEHint)).Style(
										s.FontSize(typeLabel), s.TextColor(p.TextMuted))
								})
							}
							a.commandPreview(p, l)
						})

						// .sendrow: the primary action and its one companion.
						u.Row().Style(s.NoShrink(true), s.Gap(10), s.Align(s.Center)).Children(func() {
							a.commandSendRow(p, l)
						})
						// Recipient chip: the logical connection name only. The ephemeral
						// port changes on every reconnect, so it cannot be the thing an
						// operator checks before sending; the endpoint stays in the
						// sidebar row and the chip tooltip.
						u.Text(func() string {
							_ = a.tick.Get()
							return a.commandTargetChip(l)
						}).Description(ObsCommandTarget).Tooltip(a.commandTarget(l)).Style(
							s.FontSize(typeLabel), s.TextColor(p.TextMuted),
							s.SingleLine(true), s.Ellipsis("…"))

						if msg := a.cmdErrNow(); msg != "" {
							u.Text(msg).Style(s.FontSize(typeLabel), s.TextColor(p.Danger),
								s.SingleLine(true), s.Ellipsis("…"))
						} else if res := a.lastCommandLine(l); res != "" {
							// Persistent result line: the session's newest Record,
							// formatted here — the same record the history below lists.
							u.Text(res).Style(s.FontSize(typeLabel), s.TextColor(p.Text),
								s.SingleLine(true), s.Ellipsis("…"))
						}

						// Command history (read-only): the session keeps the last
						// maxResults outcomes; the panel shows the newest few so a
						// completed send stays auditable after the button resets.
						a.commandHistory(p, l)

						// The two request families that share this panel but not the wire:
						// the counter interrogation (F4.7) and the parameter operations
						// (F4.8). The board draws only the process command, but the contract
						// gives these their own flows and a panel that lost them would fail
						// steps S3 and S4. They start folded so the form's first screen
						// stays reachable at short heights; expanding scrolls with the
						// column (batch B7a).
						if a.cmdFolded == nil {
							a.cmdFolded = u.NewSignal(true)
						}
						u.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
							// The glyph is bound to the fold signal (C1):
							// a Peek at build time froze the first frame's
							// ▸ forever on the real window, where the body
							// is built once and only a bump remade it — and
							// the bump never ran on the click path that
							// mattered. btn takes a StringValue, so the
							// func form subscribes to cmdFolded directly.
							// The button carries a real name (P0 probe): the
							// glyph alone is indistinguishable from the QU
							// chevron in a dump, and this word is how a real
							// machine's access tree names the fold control.
							b := foldBtn(func() string {
								if a.cmdFolded.Get() {
									return "▸"
								}
								return "▾"
							}, s.MinWidth(44))
							b.Label(i18n.T(l, i18n.CounterTitle))
							b.OnClick(func() {
								a.foldClicks++
								a.cmdFolded.Set(!a.cmdFolded.Peek())
							})
							u.Text(i18n.T(l, i18n.CounterTitle)+" · "+i18n.T(l, i18n.ParamTitle)).Style(
								s.FontSize(typeLabel), s.TextColor(p.TextMuted))
						})
						u.Show(func() bool { return !a.cmdFolded.Get() }, func() {
							a.counterSection(p)
							a.parameterSection(p)
						})
					})
				})
			})

			// Gap + resident column at full width; below 1280 the 388 column
			// would squeeze the form, so the resident telegrams move to the
			// bottom strip (same breakpoint as the ledger inspector).
			u.Row().Style(s.Width(16), s.NoShrink(true))
			u.Show(func() bool { return u.Current().Size().Get().Width >= residentBreak }, func() {
				a.resultsTable(p)
			})
		})
		a.residentStrip(p, l)
	})
}

// instanceCA is the open instance's common address.
func (a *App) instanceCA() uint16 {
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		return 0
	}
	return inst.Spec.CA
}

// commandProfile is the profile the open instance talks: a station's own, not the
// window's spare session — a station has no link of its own, and reading the
// spare's zero profile showed T1 as 0s.
func (a *App) commandProfile() profile.Profile {
	if inst, err := a.instances.Get(a.openID.Peek()); err == nil {
		p := paramsForInstance(inst.Spec)
		if p.Profile.T1 > 0 {
			return p.Profile
		}
	}
	return a.link().Params().Profile
}

// commandTarget is where a command would go: the instance's first connection and
// its address.
func (a *App) commandTarget(l i18n.Lang) string {
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		return a.link().Params().Addr
	}
	if inst.Spec.Role == instance.Slave {
		return i18n.Tf(l, i18n.SidebarMasterRow, a.connSelected(inst.ID)+1) + " · " + inst.Endpoint
	}
	return inst.Spec.Name + " · " + a.link().Params().Addr
}

// commandTargetChip is the send-row recipient: the logical connection name
// only (the ephemeral port is checkable nowhere and changes on reconnect).
// A station names its selected master; a master names its own link pane.
func (a *App) commandTargetChip(l i18n.Lang) string {
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		return i18n.Tf(l, i18n.CommandSendTo, "—")
	}
	if inst.Spec.Role == instance.Slave {
		if inst.Masters == 0 {
			return i18n.Tf(l, i18n.CommandSendTo, "—")
		}
		return i18n.Tf(l, i18n.CommandSendTo, i18n.Tf(l, i18n.SidebarMasterRow, a.connSelected(inst.ID)+1))
	}
	return i18n.Tf(l, i18n.CommandSendTo, inst.Spec.Name)
}

// commandHistory draws the newest few session results, newest first.
func (a *App) commandHistory(p palette, l i18n.Lang) {
	results := a.link().Results()
	if len(results) == 0 {
		return
	}
	n := len(results)
	for i := n - 1; i >= 0 && i >= n-5; i-- {
		u.Text(commandResultLine(l, results[i])).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
	}
}

// commandResultLine formats one session Record for the persistent line,
// the history and the drawer — one shape everywhere.
func commandResultLine(l i18n.Lang, r session.Result) string {
	return i18n.Tf(l, i18n.CommandResult, commandOutcome(l, r.Out), r.Detail)
}

// lastCommandLine is the newest Record as one line, or "" before any.
func (a *App) lastCommandLine(l i18n.Lang) string {
	results := a.link().Results()
	if len(results) == 0 {
		return ""
	}
	return commandResultLine(l, results[len(results)-1])
}

// commandHint is the line beside the heading: what this family does, in the words
// the board uses ("单点遥控 · 先选中再执行").
func (a *App) commandHint(l i18n.Lang) string {
	if a.cmd.kind.allowSBE() && a.cmd.sbe {
		return i18n.T(l, i18n.CmdSBEHint)
	}
	return i18n.T(l, i18n.CommandsHint)
}

// commandKindField is the command family as a segmented picker. The board
// once drew it as a select .field whose long value (单点命令 · C_SC_NA_1 (45))
// clipped at the card edge; the revised Workspace-A board draws the segment
// track instead. The track wraps inside the card (Width 100%) so the last
// segment is never cut: segments shrink their padding before they clip.
func (a *App) commandKindField(p palette, l i18n.Lang) {
	u.Column().Style(s.Gap(4), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(i18n.T(l, i18n.CommandsKind)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		labels := make([]string, len(commandKinds))
		for i, k := range commandKinds {
			labels[i] = i18n.T(l, k.name)
		}
		// The press hook promotes the segment to kind. The segment follows
		// kind because segCell seeds a fresh cell from *kindSeg and flushCells
		// copies cell→field each frame; the drawer (a handler) keeps both in
		// step via syncCmdKindSeg. No signal write happens in this body.
		a.cmd.kindSeg = kindSegIndex(a.cmd.kind)
		a.onSegChoice("cmd.kind", func(v int) {
			a.cmd.kindSeg = v
			a.cmd.kind = kindAtSeg(v)
			a.setCmdErr("")
			a.bump()
		})
		a.segmentedKey(p, &a.cmd.kindSeg, "cmd.kind", i18n.T(l, i18n.CommandsKind), labels...)
	})
}

// commandValueField is the value the command carries. A family that carries none
// (interrogation, read) says so rather than drawing an empty box.
func (a *App) commandValueField(p palette, l i18n.Lang) {
	if !a.cmd.kind.carriesValue() {
		return
	}
	// The pair sizes to its words: two short states do not need the whole row,
	// and a full-width stretched pair was all track and no signal.
	u.Column().Style(s.Gap(4), s.NoShrink(true), s.Width(s.Percent(100))).Children(func() {
		u.Text(a.commandValueLabel(l)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		if a.cmd.kind == cmdSingle || a.cmd.kind == cmdDouble {
			// A booby command's value is a pair of buttons, not a text box: the
			// standard gives it two states and an operator picks one.
			a.commandValuePair(p, l)
			return
		}
		in := cardInput(p, a.textCell(&a.cmd.value, "cmd.value"), s.Width(s.Percent(100)))
		in.Label(i18n.T(l, i18n.ColValue))
	})
}

// commandQualifierRow is the board's .two row under the value: the qualifier the
// standard calls QU and the timeout the frame reports against.
func (a *App) commandQualifierRow(p palette, l i18n.Lang) {
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(12), s.NoShrink(true)).Children(func() {
		u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
			u.Text(i18n.T(l, i18n.CmdQualifier)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			valueBox(p).Children(func() {
				u.Text(i18n.T(l, i18n.CmdQualifierShort)).Style(
					s.FontSize(typeName), s.TextColor(p.Text), s.SingleLine(true), s.Ellipsis("…"))
				u.Row().Style(s.Grow(1), s.Basis(0))
				u.Text("▾").Style(s.FontSize(10), s.TextColor(p.TextMuted), s.NoShrink(true))
			})
		})
		u.Column().Style(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
			u.Text(i18n.T(l, i18n.CmdTimeoutT1)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			valueBox(p).Children(func() {
				u.Text(func() string {
					_ = a.tick.Get()
					return a.commandProfile().T1.String()
				}).Style(s.Font("monospace"), s.FontSize(typeName), s.TextColor(p.Text),
					s.SingleLine(true), s.Ellipsis("…"))
			})
		})
	})
}

// commandValuePair is 合/分 for a single or double point command: the board's
// .segs-pair.hug track (chosen segment on the panel colour).
func (a *App) commandValuePair(p palette, l i18n.Lang) {
	pairTrack(p).Children(func() {
		for _, on := range []bool{true, false} {
			lv := on
			label := i18n.T(l, i18n.ValueOn)
			if !on {
				label = i18n.T(l, i18n.ValueOff)
			}
			chosen := a.cmd.on == on
			b := segPairBtn(p, label, chosen)
			b.OnClick(func() { a.cmd.on = lv })
		}
	})
}

// commandPreview is 将要发送: the two frames the press will put on the wire, in
// the order the board draws them. Each line is a 28px tag column plus the hex
// run, as the board's .preview b draws it.
func (a *App) commandPreview(p palette, l i18n.Lang) {
	u.Column().Style(s.Gap(4), s.NoShrink(true)).Children(func() {
		u.Text(i18n.T(l, i18n.CommandsPreview)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		well(p, fieldRadius, u.Column().Style(
			s.Width(s.Percent(100)), s.Padding(8, 10), s.Gap(2),
		)).Children(func() {
			// The frame lines are bound to the IOA cell (D1): the preview
			// used to be read once at build time from the plain cmd.ioa
			// field, so on the real window — where the body is built once
			// and fields follow cells on frames — a typed IOA changed the
			// field but the drawn preview stayed at its first value. The
			// same DynamicOn remakes the rows when the typed value moves;
			// previewParts/previewLines above stay the pure computation
			// the send and copy paths share.
			ioaCell := a.textCell(&a.cmd.ioa, "cmd.ioa")
			// The counter is in the key again: previewParts reads the plain
			// cmd fields, which flushCells copies after the cell moves, so the
			// cell's own change is one frame early — this subtree holds no
			// button, so rebuilding it per frame costs no click.
			u.DynamicOn(func() string {
				return fmt.Sprint(ioaCell.Get(), "/", a.tick.Get())
			}, func(string) {
				for _, line := range a.previewParts(l) {
					u.Row().Style(s.Width(s.Percent(100)), s.Align(s.Start)).Children(func() {
						u.Text(line.tag).Style(s.Width(28), s.NoShrink(true),
							s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(p.TextMuted),
							s.SingleLine(true))
						u.Text(line.hex).Style(s.Font("monospace"), s.FontSize(10.5),
							s.TextColor(p.Text), s.Grow(1), s.Basis(0), s.MinWidth(0))
					})
				}
			})
		})
	})
}

// sbePill is the SBE toggle as the board's .pill (20 high): press toggles
// select-before-execute, the word follows the state.
func (a *App) sbePill(p palette, l i18n.Lang) {
	b := pillButton(p, sbeLabel(l, a.cmd.sbe), p.TextMuted).
		Tooltip(sbeLabel(l, a.cmd.sbe))
	b.OnClick(func() { a.cmd.sbe = !a.cmd.sbe })
}

// selectPill is the SBE 选择 press as the board's .pill in the send row.
func (a *App) selectPill(p palette, l i18n.Lang) {
	b := pillButton(p, i18n.T(l, i18n.CommandSelect), p.Text).
		Tooltip(i18n.T(l, i18n.CommandSelect))
	b.Disabled(a.commandNotReady())
	b.AccessDisabled(a.commandNotReady())
	b.OnClick(func() {
		if a.busyNow() {
			return
		}
		a.setBusy(true)
		a.doSelect()
	})
}

// commandSendRow is the primary action and its companion. With SBE the press is
// two presses with the station between them (S3.3, S3.4), so the row carries 选择
// and 执行 instead.
func (a *App) commandSendRow(p palette, l i18n.Lang) {
	if a.cmd.kind.allowSBE() && a.cmd.sbe {
		a.selectPill(p, l)
		execBtn := btn(i18n.T(l, i18n.CommandExecute)).Style(s.NoShrink(true))
		execBtn.Disabled(func() bool { return !a.commandChosen() || a.commandNotReady() })
		execBtn.OnClick(func() {
			if a.busyNow() {
				return
			}
			a.setBusy(true)
			a.doExecute(false)
		})
		if a.cmd.selected {
			u.Text(observableText(l, ObsCommandDrawerState)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))
		}
		// The drawer's way out stays in this mode too (S3.5): closing keeps
		// the value the command put there.
		if a.cmd.open {
			closeBtn := btn(i18n.T(l, i18n.CommandClose)).Style(s.NoShrink(true))
			closeBtn.OnClick(func() {
				a.setChosen(false)
				a.cmd.open = false
				a.bump()
			})
		}
		return
	}
	// A button placed straight in the column takes its whole width: the column's
	// cross axis stretches, so 发送 came out as wide as the panel and read as a
	// bar rather than a button. The row is what gives it back its own width.
	u.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(10)).Children(func() {
		a.sendButton(p, l)
		// The board's companion: the same bytes on the clipboard, for an operator
		// pasting them into a ticket.
		// The ink and ground are stated: over the page's own surface a bare
		// button draws its label in the ground's colour and reads as empty.
		copyBtn := panelBtn(p, i18n.T(l, i18n.CmdCopyFrame), s.NoShrink(true))
		copyBtn.OnClick(func() {
			if lines := a.previewLines(l); len(lines) > 0 {
				u.Current().Clipboard().SetText(lines[0])
			}
		})
		// The drawer is open whenever a point's command was opened from the
		// table, and the board's send row has one companion action; here it is
		// the way out, because this panel is the drawer (S3.5).
		if a.cmd.open {
			closeBtn := btn(i18n.T(l, i18n.CommandClose)).Style(s.NoShrink(true))
			closeBtn.OnClick(func() {
				a.setChosen(false)
				a.cmd.open = false
				a.bump()
			})
		}
	})
}

// commandValueLabel names the value field the chosen family carries. The board
// writes "命令值 SCS" for a single point and "限定词 QU" for a step; the standard's
// own name for the field is what an operator reads.
func (a *App) commandValueLabel(l i18n.Lang) string {
	switch a.cmd.kind {
	case cmdSingle:
		return i18n.T(l, i18n.CmdValueSCS)
	case cmdDouble:
		return i18n.T(l, i18n.CmdValueDCS)
	case cmdStep:
		return i18n.T(l, i18n.CmdValueQU)
	case cmdSetpoint:
		return i18n.T(l, i18n.CmdValueQOS)
	}
	return i18n.T(l, i18n.ColValue)
}

// withSelectBit returns a copy of a control object with its S/E select bit
// set, for previewing the select frame. The session's Select does the same
// on the wire; the preview formerly differed only in cause (both activation)
// and so showed two identical frames.
func withSelectBit(obj iec.Object) iec.Object {
	switch x := obj.(type) {
	case *iec.SingleCommand:
		c := *x
		c.Qual.Select = true
		return &c
	case *iec.DoubleCommand:
		c := *x
		c.Qual.Select = true
		return &c
	case *iec.RegulatingStep:
		c := *x
		c.Qual.Select = true
		return &c
	case *iec.Setpoint:
		c := *x
		c.Qual.Select = true
		return &c
	default:
		return obj
	}
}

// previewLines is 将要发送: the frames this press puts on the wire. With SBE on there
// are two — the reservation and the execution — and the board draws both so the
// operator can see the pair before committing.
//
// A form that does not parse yields no line rather than a wrong frame: a preview
// that lies is worse than one that is not drawn.
func (a *App) previewLines(l i18n.Lang) []string {
	ioa, err := strconv.ParseUint(strings.TrimSpace(a.cmd.ioa), 10, 32)
	if err != nil {
		return nil
	}
	obj, err := a.controlObject(uint32(ioa))
	if err != nil || obj == nil {
		return nil
	}
	frame := func(sbeSelect bool) string {
		// The select frame differs from execute in the S/E bit (0x80 of the
		// qualifier byte), not the cause: the session's Select sets it, so
		// the preview must too or the pair reads identical.
		previewObj := obj
		if sbeSelect {
			previewObj = withSelectBit(obj)
		}
		asdu := iec.ASDU{
			Type:    a.cmd.kind.typeOf(),
			Cause:   iec.Cause{Reason: iec.COTActivation},
			CA:      a.instanceCA(),
			Objects: []iec.Object{previewObj},
		}
		blob, err := asdu.AppendTo(nil, iec.IEC104Fields())
		if err != nil {
			return ""
		}
		return strings.ToUpper(hex.EncodeToString(blob))
	}
	if a.cmd.kind.allowSBE() && a.cmd.sbe {
		sel, exe := frame(true), frame(false)
		if sel == "" {
			return nil
		}
		return []string{
			i18n.T(l, i18n.CommandSelect) + "  " + sel,
			i18n.T(l, i18n.CommandExecute) + "  " + exe,
		}
	}
	if line := frame(false); line != "" {
		return []string{i18n.T(l, i18n.CommandsPreview) + "  " + line}
	}
	return nil
}

// previewPart is one 发送预览 line split into its tag and its hex run.
type previewPart struct {
	tag string
	hex string
}

// previewParts splits previewLines at their first double space for the 28px
// tag column; the clipboard copy keeps using previewLines.
func (a *App) previewParts(l i18n.Lang) []previewPart {
	lines := a.previewLines(l)
	out := make([]previewPart, 0, len(lines))
	for _, line := range lines {
		tag, hexRun, ok := strings.Cut(line, "  ")
		if !ok {
			out = append(out, previewPart{tag: line})
			continue
		}
		out = append(out, previewPart{tag: tag, hex: hexRun})
	}
	return out
}

// typeForKind is the ASDU type a command family travels as.

// residentBreak is the width below which the commands view's resident
// telegrams column becomes a bottom strip: the ledger's inspector breakpoint.
const residentBreak = 1280

// residentStrip is the <1280 form of the resident telegrams: one collapsed
// line, expanding below the command form to the same table at full width.
func (a *App) residentStrip(p palette, l i18n.Lang) {
	if a.residentOpen == nil {
		a.residentOpen = u.NewSignal(false)
	}
	u.Show(func() bool { return u.Current().Size().Get().Width < residentBreak }, func() {
		panelColumn(p, s.Width(s.Percent(100)), s.NoShrink(true),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
			paneHeadRow(s.Padding(0, 12),
				s.Align(s.Center), s.Gap(8)).Children(func() {
				u.Text(i18n.T(l, i18n.PaneTelegrams)).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				u.Row().Style(s.Grow(1), s.Basis(0))
				// Same signal-bound glyph as the fold arrow above (C1):
				// a build-time Peek froze the first frame's ▸.
				b := foldBtn(func() string {
					if a.residentOpen.Get() {
						return "▾"
					}
					return "▸"
				}, s.MinWidth(44))
				// Named like its fold sibling (P0): the pane's own word is
				// the label the access tree and a dump read back.
				b.Label(i18n.T(l, i18n.PaneTelegrams))
				b.OnClick(func() {
					a.residentClicks++
					a.residentOpen.Set(!a.residentOpen.Peek())
				})
			})
			u.Show(func() bool { return a.residentOpen.Get() }, func() {
				size := u.Untrack(func() u.Size { return u.Current().Size().Get() })
				scrollAreaBoth(size.Height*0.4, s.Width(s.Percent(100))).Children(func() {
					a.resultsTableSized(p, size.Width)
				})
			})
		})
	})
}
