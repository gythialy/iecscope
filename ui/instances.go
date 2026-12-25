package ui

// The instance list: the window's home screen (F12.1). One row per instance and
// the action that creates one.
//
// A row is two controls rather than one: the identity cells are the button that
// opens the workspace, and start / stop / delete sit beside it. Nesting the
// actions inside the row button would put buttons inside a button, which no
// assistive technology reads and no click target survives.

import (
	"context"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// instancesView is F12.1's screen.
func (a *App) instancesView() {
	p := paletteFor(a.Dark.Peek())
	l := a.language()
	// The list is the manager's, and the manager is not a signal: a cell holds
	// the snapshot, refilled wherever an instance is added, removed or changes
	// state, and the table and its footer follow it.
	list := a.instanceListCell()
	u.Column().Style(
		s.Grow(1), s.Basis(0), s.Height(s.Percent(100)),
		s.Width(s.Percent(100)), s.Background(p.Surface),
	).Children(func() {
		// The same shell as the workspace: the sidebar is the window's, not one
		// screen's (骨架 §2).
		a.shell(p, func() {
			a.instancesTopbar(p, l)
			a.instancesStrip(p, l)
			// The table is remade when the snapshot it draws changes, not per
			// frame: a row remade every frame replaces the name button's node
			// between the press and its release, and the engine drops a click
			// whose node went (mygo pointerUp: flagRemoved) — the instance name
			// button could not be clicked on the real machine for that reason.
			// The dialogs below are outside it, so a wizard's inputs keep what
			// is typed.
			u.DynamicOn(func() string { return a.instancesKey() }, func(string) {
				a.instancesTable(p, l)
			})
		})
		a.instancesStatus(p, l)
	})

	// The drawer mounts on its own cell: it is opened from a row, which is after
	// this body ran.
	u.Show(func() bool {
		return a.st.openCell != nil && a.st.openCell.Get()
	}, func() {
		// The drawer's fields are the form's, not signals: the counter redraws
		// them, and the Show above is what mounts and unmounts it.
		u.DynamicOn(func() int { return a.tick.Get() }, func(int) {
			a.settingsDrawer(p)
		})
	})
	_ = list
}

// instancesKey is what the list table is remade on: the rows as the screen
// draws them — id, name, endpoint, state — so an added, removed, renamed or
// started instance remakes the rows and idle frames do not. The snapshot cell
// is read with Get, which is what makes this key run again on every refill.
func (a *App) instancesKey() string {
	// Read so this key is recomputed every frame, as paneKey does: a master
	// leaving moves inst.Masters without refilling the snapshot cell, and only
	// a re-read sees it. The string is what decides the remake, so the rows
	// still change only when they actually do.
	_ = a.tick.Get()
	var b strings.Builder
	sel := a.openID.Peek()
	// The manager's live list, not the snapshot cell: a master leaving moves
	// the instance's own count without refilling the cell.
	for _, inst := range a.instances.List() {
		fmt.Fprintf(&b, "%s\x00%s\x00%s\x00%v\x00%d\x00%d\x01", inst.ID, inst.Spec.Name, inst.Endpoint, inst.State, inst.Masters, b2i(inst.ID == sel))
	}
	return b.String()
}

// instanceListCell is the snapshot the list screen follows. It is refilled by
// refreshInstances, which the places that change the list call — never from
// here: a set on every read would wake the For that reads it, and the framework
// reports that as effects waking each other.
func (a *App) instanceListCell() *u.Signal[[]*instance.Instance] {
	if a.instancesCell == nil {
		// A slice cannot be compared with ==, so the cell is made with nil as
		// its equality: every refresh wakes it, which is what the list wants.
		a.instancesCell = u.NewSignalFunc(a.instances.List(), nil)
	}
	return a.instancesCell
}

// refreshInstances refills the list cell. Called where the list changes: an
// instance added, removed, started or stopped.
func (a *App) refreshInstances() {
	if a.instancesCell != nil {
		a.instancesCell.Set(a.instances.List())
	}
}

// instancesTopbar is the canvas's list header: the crumb, the theme switch and
// the way into the settings sheet. There is no session tab here: this screen is
// where the sessions are chosen.
func (a *App) instancesTopbar(p palette, l i18n.Lang) {
	// No lights' room and no mark: the sidebar beside this bar holds both, as
	// the board draws it (Instances-A: .side-top in the rail, a crumb here).
	//
	// Instances.Header (S31.3) is this bar: the breadcrumb's first segment says
	// the name of the screen it returns to, and this is the screen it returns to.
	u.Row().Style(
		s.Height(topbarHeight), s.NoShrink(true),
		s.Width(s.Percent(100)), s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(16), s.Align(s.Center),
	).Role(u.RoleBanner).Description(ObsInstancesHeader).DragWindow().Children(func() {
		u.Text(i18n.T(l, i18n.InstancesTitle)).Style(
			s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		a.iconButton(p, iconTheme, themeLabel(a.Dark.Peek(), l), ObsAppTheme, func() { a.toggleTheme() }).
			Value(func() string { return a.themeMode() })
		// 骨架 §2: help belongs to the topbar on every screen (B-5). The
		// instances board draws the same three buttons; omitting help here
		// left the list screen with no way to say the manual is pending.
		a.iconButton(p, iconHelp, i18n.T(l, i18n.ActionHelp), ObsAppHelp, func() {
			a.notice = i18n.T(a.language(), i18n.HelpPending)
			// The notice lands in the footer below, which was built before the
			// press: the bump is what draws the line the button just wrote.
			a.bump()
		})
		// The gear opens the global settings window directly (I5), exactly
		// like the workspace topbar — not the workspace's connect panel.
		// Per-instance settings stay on the card's own gear (openSettings).
		a.iconButton(p, iconSettings, i18n.T(l, i18n.ActionSettings), ObsAppSettings, func() {
			a.openSettingsWindow()
		})
	})
}

// instancesStrip is the sheet's title line and the one action that makes an instance.
func (a *App) instancesStrip(p palette, l i18n.Lang) {
	u.Row().Style(
		s.Height(stripHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Sunken),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 14), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		u.Text(i18n.T(l, i18n.InstancesTitle)).Style(
			s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Text(func() string {
			return fmt.Sprintf("%d", len(a.instanceListCell().Get()))
		}).Style(
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))
		newInst := primaryBtn(i18n.T(l, i18n.ActionCreate)).Style(s.NoShrink(true)).
			Label(observableText(l, ObsActionNewInstance))
		newInst.OnClick(func() { a.openWizard() })
	})
}

func (a *App) instancesTable(p palette, l i18n.Lang) {
	list := a.instanceListCell()
	u.Show(func() bool { return len(list.Get()) == 0 }, func() {
		a.instancesEmpty(p, l)
	}, func() {
		// Instances-A: card list beside the 320 selected-detail card.
		// AlignSelf(Start) on each child (B-4): the row's cross axis is
		// vertical, and row-level Align(Start) means flex-start along the
		// main axis, which left the full-height detail card centered.
		// Self-alignment pins both columns' first cards to the row's top.
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.Width(s.Percent(100)), s.Padding(12), s.Gap(12),
			s.Background(p.Surface)).Children(func() {
			u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
				s.MinWidth(0), s.AlignSelf(s.Start)).Children(func() {
				u.Column().Style(s.Width(s.Percent(100)), s.Gap(8)).Children(func() {
					for _, inst := range list.Peek() {
						a.instanceCard(p, l, inst)
					}
				})
			})
			a.instanceSide(p, l, list.Peek())
		})
	})
}

// instanceCard is one Instances-A irow: dot, name+subtitle, endpoint, state
// capsule and the power/gear icon buttons. The name press opens the workspace.
func (a *App) instanceCard(p palette, l i18n.Lang, inst *instance.Instance) {
	cur, err := a.instances.Get(inst.ID)
	if err != nil {
		cur = inst
	}
	selected := a.openID.Peek() == cur.ID
	border := p.Hairline
	if selected {
		border = p.Accent
	}
	u.Row().Style(s.Width(s.Percent(100)), s.NoShrink(true), s.Padding(10, 12),
		s.Gap(12), s.Align(s.Center), s.Background(p.Panel),
		s.BorderWidth(1), s.BorderColor(border), s.Radius(cardRadius)).Children(func() {
		u.Row().Style(s.Width(7), s.Height(7), s.NoShrink(true), s.Radius(3.5),
			s.Background(instanceInk(cur, p)))
		nameBtn := u.ButtonBase().Label(cur.Spec.Name).Style(
			s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(0), s.Align(s.Start))
		nameBtn.OnClick(func() {
			a.openInstance(cur.ID)
		})
		nameBtn.Children(func() {
			u.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(1)).Children(func() {
				u.Text(cur.Spec.Name).Style(s.FontSize(typeBody), s.FontWeight(s.Semibold),
					s.TextColor(p.Text), s.SingleLine(true), s.Ellipsis("…"))
				u.Text(a.instanceSubtitle(l, cur)).Style(s.FontSize(typeHint),
					s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
			})
		})
		u.Text(cur.Endpoint).Style(s.Width(150), s.NoShrink(true),
			s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		a.instanceState(p, l, cur)
		u.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).Children(func() {
			if cur.State.Running() {
				pwr := sideAction(p).Label(i18n.T(l, i18n.ActionStop))
				pwr.OnClick(func() { a.stopInstance(cur.ID) })
				pwr.Children(func() {
					u.Icon(iconPower).Style(s.Width(13), s.Height(13), s.TextColor(p.TextMuted))
				})
			} else {
				pwr := sideAction(p).Label(i18n.T(l, i18n.ActionStartInstance))
				pwr.OnClick(func() { a.startInstance(cur.ID) })
				pwr.Children(func() {
					u.Icon(iconPower).Style(s.Width(13), s.Height(13), s.TextColor(p.TextMuted))
				})
			}
			gear := sideAction(p).Label(settingsEntryLabel(l, cur.Spec.Name))
			gear.OnClick(func() { a.openSettings(cur.ID) })
			gear.Children(func() {
				u.Icon(iconGear).Style(s.Width(13), s.Height(13), s.TextColor(p.TextMuted))
			})
		})
	})
}

// instanceSubtitle is the irow's second line: protocol + role + live detail.
func (a *App) instanceSubtitle(l i18n.Lang, inst *instance.Instance) string {
	role := i18n.T(l, i18n.InstancesRoleMaster)
	if inst.Spec.Role == instance.Slave {
		role = i18n.T(l, i18n.InstancesRoleSlave)
	}
	detail := inst.Endpoint
	if inst.Spec.Role == instance.Slave {
		if inst.Masters > 0 {
			detail = mastersLine(l, inst.Masters)
		} else {
			detail = i18n.T(l, i18n.InstancesNoMasters)
		}
	}
	return fmt.Sprintf("%s %s · %s", inst.Spec.Proto, role, detail)
}

// instanceSide is Instances-A's 320 selected-detail card. It follows the open
// instance, falling back to the first row, so it never draws a stale name.
func (a *App) instanceSide(p palette, l i18n.Lang, list []*instance.Instance) {
	if len(list) == 0 {
		return
	}
	id := a.openID.Peek()
	inst, err := a.instances.Get(id)
	if err != nil || id == "" {
		inst = list[0]
		if got, gerr := a.instances.Get(inst.ID); gerr == nil {
			inst = got
		}
	}
	// AlignSelf(Start) pins this card to the row's top (B-4); without it the
	// full-height card centers against the shorter list column.
	u.Column().Style(s.Width(320), s.NoShrink(true), s.Height(s.Percent(100)), s.AlignSelf(s.Start),
		s.MinHeight(0), s.Background(p.Panel), s.Radius(cardRadius),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Padding(16), s.Gap(8)).Children(func() {
		u.Text(i18n.Tf(l, i18n.InstancesSelected, inst.Spec.Name)).Style(
			s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
		a.instanceKV(p, l, i18n.FieldRole, fmt.Sprintf("%s %s", inst.Spec.Proto, a.roleWord(l, inst.Spec.Role)))
		a.instanceKV(p, l, i18n.InstancesColState, string(inst.State))
		if inst.Spec.Proto == instance.Proto101 {
			a.instanceKV(p, l, i18n.FieldDevice, inst.Spec.Device)
		} else {
			a.instanceKV(p, l, i18n.FieldListenPort, fmt.Sprint(inst.Spec.Port))
		}
		a.instanceKV(p, l, i18n.FieldCA, fmt.Sprint(inst.Spec.CA))
		if inst.Spec.Role == instance.Slave {
			a.instanceKVID(p, l, i18n.FieldLinksOnline, mastersLine(l, inst.Masters), ObsInstanceRowMasters)
		}
		a.instanceKV(p, l, i18n.FieldPointTable, a.pointTableLine(l, inst))
		a.instanceSideRules(p, l, inst)
		// Window-total traffic, labeled as such (I5-TxRx): never present
		// the shared ledger's totals as this instance's own counts.
		a.instanceKV(p, l, i18n.FieldTrafficWindow, a.trafficLine(l, inst))
		a.instanceKV(p, l, i18n.FieldDataDir, shortPath(inst.DataDir))
	})
}

// instanceKV is one Instances-A kvrow: muted key, mono value.
func (a *App) instanceKV(p palette, l i18n.Lang, key i18n.Key, value string) {
	a.instanceKVID(p, l, key, value, "")
}

// instanceKVID is instanceKV with an observable id on the value.
func (a *App) instanceKVID(p palette, l i18n.Lang, key i18n.Key, value, id string) {
	u.Row().Style(s.Width(s.Percent(100)), s.Gap(10)).Children(func() {
		u.Text(i18n.T(l, key)).Style(s.Width(90), s.NoShrink(true),
			s.FontSize(typeHint), s.TextColor(p.TextMuted))
		v := u.Text(value).Style(s.Font("monospace"), s.FontSize(typeHint),
			s.TextColor(p.Text), s.SingleLine(true), s.Ellipsis("…"))
		if id != "" {
			v.Description(id)
		}
	})
}

// instanceSideRules is the detail card's rule line: the count the old table
// column carried, now under the detail it belongs to (S5.1).
func (a *App) instanceSideRules(p palette, l i18n.Lang, inst *instance.Instance) {
	if inst.Spec.Role != instance.Slave {
		return
	}
	value := i18n.T(l, i18n.InstanceRulesNone)
	if inst.Rules > 0 {
		value = i18n.Tf(l, i18n.InstanceRulesRunning, inst.Rules)
	}
	a.instanceKVID(p, l, i18n.InstanceRulesLabel, value, ObsInstanceRulesRunning)
}

// instancesEmpty is what the first launch shows: no rows, and what to do about
// it, rather than an empty panel.
func (a *App) instancesEmpty(p palette, l i18n.Lang) {
	u.Row().Style(s.Grow(1), s.Basis(0), s.Align(s.Start)).Children(func() {
		u.Column().Style(s.Grow(1), s.Basis(0), s.Padding(20, 24), s.Gap(4)).Children(func() {
			u.Text(i18n.T(l, i18n.InstancesEmpty)).Style(
				s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
		})
	})
}

// instanceState is the watched state cell. The word is the contract's own
// vocabulary — listening, failed — so it is drawn as it is, in the container
// pair that belongs to it.
func (a *App) instanceState(p palette, l i18n.Lang, inst *instance.Instance) {
	ink, bg := p.TextMuted, p.Sunken
	switch inst.State {
	case instance.Listening, instance.Ready:
		ink, bg = p.OkInk, p.OkBG
	case instance.Starting, instance.Connecting, instance.Degraded, instance.Paused:
		ink, bg = p.WarnInk, p.WarnBG
	case instance.Failed:
		ink, bg = p.ErrInk, p.ErrBG
	}
	id := instanceRowID(inst.Spec.Name, rowFieldState)
	note := i18n.T(l, observableKey(id))
	if inst.LastError != "" {
		note = i18n.Tf(l, i18n.InstancesFailed, inst.LastError)
	}
	u.Row().Style(s.NoShrink(true), s.Align(s.Center)).
		Tooltip(note).Children(func() {
		statusChip(string(inst.State), bg, ink, true).Description(id)
	})
}

// instancesStatus is the sheet's footer: the same shared status-bar口径 as
// the workspace — instance count, the window readout sentence, the data
// root, and any notice (the help button's pending line lands here).
func (a *App) instancesStatus(p palette, l i18n.Lang) {
	root := a.instances.Root()
	if root == "" {
		root = "—"
	}
	u.Row().Style(
		s.Height(statusHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Sunken),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(10), s.Align(s.Center),
	).Children(func() {
		u.Text(func() string {
			return i18n.Tf(l, i18n.InstancesCount, len(a.instanceListCell().Get()))
		}).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		a.statusSep(p)
		u.Text(func() string {
			_ = a.tick.Get()
			return a.statusReadout(l)
		}).Style(s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true))
		u.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		// App.Notice (S31.2) is this line: the help button's sentence lands
		// here, and the id rides the text so the step can ask whether it showed.
		if a.notice != "" {
			u.Text(a.notice).Description(ObsAppNotice).Style(s.FontSize(typeLabel), s.TextColor(p.Warning),
				s.SingleLine(true), s.Ellipsis("…"))
		}
		u.Text(i18n.Tf(l, i18n.InstancesRoot, root)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		a.statusSep(p)
		// The list screen's status line prints the clock too (2-7): the same
		// cell the workspace's bar draws, from the same helper.
		u.Text(func() string {
			_ = a.tick.Get()
			return statusStamp(l, time.Now())
		}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
	})
}

// openInstance switches to an instance's workspace. The panes keep the state
// they had; what changes is which screen the window is showing.
func (a *App) openInstance(id string) {
	inst, err := a.instances.Get(id)
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.openID.Set(id)
	a.panel.Set(panelOverview)
	a.viewCellSync()
	a.bump()
	a.sessionFor(inst)
	a.screen.Set(screenWorkspace)
	// Opening a workspace whose endpoint never started leaves every pane
	// reading an unstarted session: start it here, the way the list's own
	// start action does, so the workspace that lands is the live one.
	if inst.State == instance.Idle {
		a.startInstance(id)
	}
	// The next launch reopens here. Written through the manager rather than kept
	// in the window: it is the list's state, and the list outlives the window.
	a.instances.SetLastOpen(id)
}

// startInstance opens the endpoint off the frame: a master's dial waits up to
// dialTimeout, and the frame must keep drawing while it does.
func (a *App) startInstance(id string) {
	// The dial waits on the wire, so it runs off the frame; what it reports
	// comes back through Post, which is the one way a goroutine may write UI
	// state (a direct write is reported by mygo vet and races the frame).
	c := u.Current()
	// The language is a signal, so it is read here, on the frame's own thread,
	// and not from the goroutine: a signal read off the main thread races the
	// effect graph the frame is walking.
	lang := a.language()
	go func() {
		err := a.instances.Start(context.Background(), id)
		var line string
		if err != nil {
			line = err.Error()
		} else if inst, getErr := a.instances.Get(id); getErr == nil {
			line = i18n.Tf(lang, i18n.NoticeInstanceStarted, inst.Spec.Name)
		}
		c.Post(func() {
			a.mu.Lock()
			a.notice = line
			a.mu.Unlock()
			a.refreshInstances()
			a.bump()
		})
	}()
}

// stopInstance closes the endpoint. Nothing waits, so it runs on the frame.
func (a *App) stopInstance(id string) {
	err := a.instances.Stop(id)
	a.notice = ""
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.closeSession(id)
	if inst, getErr := a.instances.Get(id); getErr == nil {
		a.notice = i18n.Tf(a.language(), i18n.NoticeInstanceStopped, inst.Spec.Name)
	}
	// The sidebar and the table follow the same cell: a state that changed
	// without it stayed 停止 on a row that had just stopped.
	a.refreshInstances()
	a.bump()
}

func (a *App) toggleInstanceRun(id string) {
	inst, err := a.instances.Get(id)
	if err != nil {
		a.notice = err.Error()
		return
	}
	if inst.State.Running() {
		a.stopInstance(id)
		return
	}
	a.startInstance(id)
}

// removeInstance deletes a row. A running one is refused, with the reason the
// manager gave (F12.1: stop it first).
func (a *App) removeInstance(id string) {
	inst, err := a.instances.Get(id)
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.notice = ""
	if err := a.instances.Remove(id); err != nil {
		a.notice = err.Error()
		return
	}
	// The session goes with the row: a removed instance that kept a dialed link
	// would hold the endpoint its name no longer names.
	a.closeSession(id)
	if a.openID.Get() == id {
		a.openID.Set("")
		a.bump()
		a.screen.Set(screenInstances)
	}
	a.notice = i18n.Tf(a.language(), i18n.NoticeInstanceRemoved, inst.Spec.Name)
	a.refreshInstances()
}
