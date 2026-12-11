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

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// Column widths of the list, in the order the canvas draws them.
//
// They add up to less than the content column at the 1440 canvas width with the
// 240px sidebar beside it: the rail is on every main-window board, and a table
// wider than what is left of the window loses its last column (the row's own
// buttons) off the edge. The rows held their words at these widths too.
const (
	colInstanceName     = 190
	colInstanceRole     = 74
	colInstanceProto    = 52
	colInstanceEndpoint = 190
	colInstanceState    = 100
	colInstancePoints   = 64
	colInstanceTxRx     = 110
	colInstanceMasters  = 80
	colInstanceRules    = 84
	colInstanceActions  = 190
)

// instancesView is F12.1's screen.
func (a *App) instancesView() {
	p := paletteFor(a.Dark.Peek())
	u.Current().SetTheme(theme(a.Dark.Peek()))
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
			// The table is remade when the snapshot or the frame counter moves;
			// the dialogs below are outside it, so a wizard's inputs keep what
			// is typed.
			u.DynamicOn(func() int { return a.tick.Get() }, func(int) {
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
	u.Row().Style(
		s.Height(topbarHeight), s.NoShrink(true),
		s.Width(s.Percent(100)), s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(16), s.Align(s.Center),
	).DragWindow().Children(func() {
		u.Text(i18n.T(l, i18n.InstancesTitle)).Style(
			s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
		u.Row().Style(s.Grow(1), s.Basis(0))
		a.iconButton(p, iconTheme, themeLabel(a.Dark.Peek(), l), func() { a.Dark.Set(!a.Dark.Get()) })
		a.iconButton(p, iconSettings, i18n.T(l, i18n.ActionSettings), func() {
			a.screen.Set(screenWorkspace)
			a.panel.Set(panelConnect)
			a.viewCellSync()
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
		a.instancesTableRows(p, l, list)
	})
}

// instancesTableRows is the table itself, over the cell the list screen follows.
func (a *App) instancesTableRows(p palette, l i18n.Lang, list *u.Signal[[]*instance.Instance]) {
	// The framework's Table, not a column of hand-built rows: it brings the row
	// keys, the keyboard (Up, Down, Home, End, Page Up/Down), Enter and the
	// double click, and the rows only in view. A hand-built one costs all of that
	// at once (mygo-usage, "Choosing a widget").
	//
	// The last column holds the row's own buttons, so a click on 停止 is that
	// button's and never the row's.
	cols := []u.TableColumn{
		{Title: i18n.T(l, i18n.InstancesColName), Width: colInstanceName},
		{Title: i18n.T(l, i18n.InstancesColRole), Width: colInstanceRole},
		{Title: i18n.T(l, i18n.InstancesColProto), Width: colInstanceProto},
		{Title: i18n.T(l, i18n.InstancesColEndpoint), Width: colInstanceEndpoint},
		{Title: i18n.T(l, i18n.InstancesColState), Width: colInstanceState},
		{Title: i18n.T(l, i18n.InstancesColPoints), Width: colInstancePoints},
		{Title: i18n.T(l, i18n.InstancesColTxRx), Width: colInstanceTxRx},
		{Title: i18n.T(l, i18n.InstancesColMasters), Width: colInstanceMasters},
		{Title: i18n.T(l, i18n.InstancesColRules), Width: colInstanceRules},
		{Title: ""},
	}

	// v1's table takes the items and a key: the row's identity follows the
	// instance ID, which is what keeps the choice on a row when the list is
	// re-sorted between frames.
	tbl := u.Table(list, func(inst *instance.Instance) string { return inst.ID }, cols,
		func(inst *instance.Instance, col int) {
			a.instanceCell(p, l, inst, col)
		})
	tbl.Style(s.Grow(1), s.Basis(0))
}

// instanceCell builds one cell of the instance table.
func (a *App) instanceCell(p palette, l i18n.Lang, inst *instance.Instance, col int) {
	switch col {
	case 0:
		// The name is the way into the instance: a button, so the click and the
		// keyboard both reach it, and the canvas's bold single line is the look.
		name := u.ButtonBase().Style(s.NoShrink(true))
		name.Label(i18n.Tf(l, i18n.PointsRowLabel, inst.Spec.Name))
		name.OnClick(func() { a.openInstance(inst.ID) })
		name.Children(func() {
			u.Text(inst.Spec.Name).Style(
				s.SingleLine(true), s.Ellipsis("…"),
				s.FontSize(typeData), s.FontWeight(s.Bold), s.TextColor(p.Text))
		})
	case 1:
		a.instanceRole(p, l, inst.Spec.Role)
	case 2:
		u.Text(string(inst.Spec.Proto)).Style(
			s.SingleLine(true), s.FontSize(typeData), s.TextColor(p.Text))
	case 3:
		a.instanceEndpoint(p, l, inst)
	case 4:
		a.instanceState(p, l, inst)
	case 5:
		u.Text(fmt.Sprint(inst.Points)).Style(
			s.SingleLine(true), s.Font("monospace"),
			s.FontSize(typeData), s.TextColor(p.TextMuted))
	case 6:
		u.Textf("%d / %d", inst.Tx, inst.Rx).Style(
			s.SingleLine(true), s.Font("monospace"),
			s.FontSize(typeData), s.TextColor(p.TextMuted))
	case 7:
		a.instanceMasters(p, l, inst)
	case 8:
		a.instanceRules(p, l, inst)
	case 9:
		a.instanceActions(p, l, inst)
	}
}

// instancesEmpty is what the first launch shows: no rows, and what to do about
// it, rather than an empty panel.
func (a *App) instancesEmpty(p palette, l i18n.Lang) {
	u.Row().Style(s.Grow(1), s.Basis(0), s.Align(s.Start)).Children(func() {
		u.Column().Style(s.Grow(1), s.Basis(0), s.Padding(20, 24), s.Gap(4)).Children(func() {
			u.Text(i18n.T(l, i18n.InstancesEmpty)).Style(
				s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.InstancesEmptyHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})
	})
}

// instanceRole is the canvas's plain chip around the role word. The role is
// fixed at creation (F12.4), so the column never needs a control.
func (a *App) instanceRole(p palette, l i18n.Lang, role instance.Role) {
	label := i18n.T(l, i18n.InstancesRoleMaster)
	if role == instance.Slave {
		label = i18n.T(l, i18n.InstancesRoleSlave)
	}
	u.Row().Style(s.Width(colInstanceRole), s.NoShrink(true), s.Align(s.Center)).
		Children(func() {
			pill(label, pillStyle{
				Ink: p.TextMuted, BG: p.Pressed, Height: 18, PadX: 6, Radius: 4,
				Font: typeHint,
			})
		})
}

// instanceEndpoint is the watched endpoint cell: host:port for 104, the node for
// 101. The id names the row, so a flow reads RTU-3's line rather than "an
// endpoint somewhere".
func (a *App) instanceEndpoint(p palette, l i18n.Lang, inst *instance.Instance) {
	id := instanceRowID(inst.Spec.Name, rowFieldEndpoint)
	u.Text(inst.Endpoint).Style(
		s.Width(colInstanceEndpoint), s.NoShrink(true), s.SingleLine(true),
		s.Ellipsis("…"), s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text)).
		Tooltip(i18n.T(l, observableKey(id)))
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
	// The id names the cell; the tooltip names the column it is read under. A
	// failed instance says why in the same place, which is F12.1's "named
	// reason" without a second line the row has no height for.
	id := instanceRowID(inst.Spec.Name, rowFieldState)
	note := i18n.T(l, observableKey(id))
	if inst.LastError != "" {
		note = i18n.Tf(l, i18n.InstancesFailed, inst.LastError)
	}
	u.Row().Style(s.Width(colInstanceState), s.NoShrink(true), s.Align(s.Center)).
		Tooltip(note).Children(func() {
		// The id rides the word, not the wrapper: an unnamed row is not a node
		// assistive technology reads, while the chip's text is.
		statusChip(string(inst.State), bg, ink, true).Description(id)
	})
}

// instanceMasters is the station's accepted-master count. A master has no
// masters of its own, and the column says so instead of drawing a zero.
func (a *App) instanceMasters(p palette, l i18n.Lang, inst *instance.Instance) {
	// A binding over the manager's instance: a master dials in without any
	// handler of the window's running, so the count on the row has to come from
	// the manager each frame.
	u.Text(func() string {
		_ = a.tick.Get()
		cur, err := a.instances.Get(inst.ID)
		if err != nil {
			cur = inst
		}
		if cur.Spec.Role != instance.Slave {
			return "—"
		}
		// Two wordings, one number: "connected" while a master is on the link
		// says the row is answering, which "0 masters" cannot. Both carry the
		// row's id so a flow reads RTU-2's count rather than a number anywhere.
		if cur.Masters > 0 {
			return mastersLine(l, cur.Masters)
		}
		return i18n.Tf(l, i18n.InstancesMasters, cur.Masters)
	}).Description(ObsInstanceRowMasters).Style(
		s.Width(colInstanceMasters), s.NoShrink(true), s.SingleLine(true),
		s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted))
}

// instanceRules is how many rules the dataset configured and the station is
// running (S5.1). A master has none, and a station whose dataset configured none
// says so instead of drawing a zero that looks like a stopped runner.
func (a *App) instanceRules(p palette, l i18n.Lang, inst *instance.Instance) {
	// A binding over the row's own instance: the rules are configured in the
	// editor and the station starts them later, and a text made here would keep
	// the count the row had when the table was first drawn.
	u.Text(func() string {
		_ = a.tick.Get()
		// The row's instance is the manager's, and the manager replaces it when
		// the rules start: a binding that read the copy the table was built with
		// would keep the count it had before the press.
		cur, err := a.instances.Get(inst.ID)
		if err != nil {
			cur = inst
		}
		if cur.Spec.Role != instance.Slave {
			return "—"
		}
		if cur.Rules > 0 {
			return i18n.Tf(l, i18n.InstanceRulesRunning, cur.Rules)
		}
		return i18n.T(l, i18n.InstanceRulesNone)
	}).Style(
		s.Width(colInstanceRules), s.NoShrink(true), s.SingleLine(true),
		s.FontSize(typeHint), s.TextColor(p.TextMuted)).
		Tooltip(observableText(l, ObsInstanceRulesRunning))
}

// instanceActions is the row's secondary actions (kept for tests/compat); primary entry is row/name click.
func (a *App) instanceActions(p palette, l i18n.Lang, inst *instance.Instance) {
	u.Row().Style(s.Width(colInstanceActions), s.NoShrink(true), s.Gap(4),
		s.Align(s.Center)).Children(func() {
		if inst.State.Running() {
			stop := btn(i18n.T(l, i18n.ActionStop)).Style(s.NoShrink(true))
			stop.OnClick(func() { a.stopInstance(inst.ID) })
		} else {
			start := btn(i18n.T(l, i18n.ActionStartInstance)).Style(s.NoShrink(true))
			start.OnClick(func() { a.startInstance(inst.ID) })
		}
		gear := btn(settingsEntryLabel(l, inst.Spec.Name)).Style(s.NoShrink(true))
		gear.OnClick(func() { a.openSettings(inst.ID) })
	})
}

// instancesStatus is the sheet's footer.
func (a *App) instancesStatus(p palette, l i18n.Lang) {
	root := a.instances.Root()
	if root == "" {
		root = "—"
	}
	u.Row().Style(
		s.Height(statusHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline),
		s.Padding(0, 12), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		u.Text(func() string {
			return i18n.Tf(l, i18n.InstancesCount, len(a.instanceListCell().Get()))
		}).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))
		if a.notice != "" {
			u.Text(a.notice).Style(s.FontSize(typeLabel), s.TextColor(p.Warning),
				s.SingleLine(true), s.Ellipsis("…"))
		}
		u.Text(i18n.Tf(l, i18n.InstancesRoot, root)).Style(
			s.FontSize(typeLabel), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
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
	a.bump()
	a.sessionFor(inst)
	a.screen.Set(screenWorkspace)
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
