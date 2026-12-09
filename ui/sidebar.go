package ui

// The window's sidebar: traffic lights room and the instance list only.
// Workspace navigation lives in the workspace itself.
//
// Under v1 a row's hover is an OnHover callback writing a Signal, so the row's
// actions appear and go without the pass having to ask whether it is hovered.
// The old shape — read Hovered(), build the actions from it — lagged a frame
// behind the pointer and, worse, a RoleTab swallowed its children, so the action
// buttons never reached the access tree at all.

import (
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

const (
	pulseCycle          = 1600 * time.Millisecond
	sidebarWidth        = 240 // 画布的默认宽度（骨架 §2）
	sidebarHandleW      = 4   // 拖拽热区
	sidebarMin          = 200 // 再窄实例名 + 端点会折行
	sidebarMax          = 400 // 再宽工作区压不出一列点表
	sidebarGroupHeight  = 28
	sidebarRowHeight    = 34
	sidebarLightsHeight = 38
)

func (a *App) sidebar(p palette) {
	bar := u.Current().TitleBar().Peek()
	u.Column().Style(s.Width(a.sidebarActualWidth()), s.NoShrink(true),
		s.Height(s.Percent(100)), s.MinHeight(0),
		// The canvas's --sidebar-bg: --surface-2, one step below the page. The
		// three grounds are 侧栏 < 内容 < 卡片, and a sidebar painted with the
		// card's own white loses the first of them.
		s.Background(p.Sunken),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(p.Hairline)).Children(func() {
		// The canvas's side-top: the lights' room, then the brand. The lights are
		// the window's own and already sit there; this row reserves their width
		// and puts the mark beside them (Workspace-A: .side-top > .lights + .brand).
		u.Row().Style(s.Height(max(sidebarLightsHeight, bar.Height)),
			s.Width(s.Percent(100)), s.NoShrink(true),
			// Padding(top, right, bottom, left): the lights' room is the LEFT
			// inset. Written as the first argument it became a 69px top inset,
			// which pushed the brand down onto the 实例 header.
			s.Padding(0, 12, 0, titleBarLeft(bar)),
			s.Align(s.Center)).DragWindow().Children(func() {
			a.brand(p)
		})
		a.sidebarInstances(p)
	})
}

// sidebarSplitter is the drag edge. A press and a move sets the width; a double
// click resets it to the canvas's 240 (S14.13). Both write through
// setSidebarWidth, so the clamp lives in one place.
func (a *App) sidebarSplitter(p palette) {
	handle := u.Row().Style(s.Width(sidebarHandleW), s.NoShrink(true),
		s.Height(s.Percent(100)),
		s.Background(p.Panel),
		s.Cursor(s.CursorResizeEW))
	// Sidebar.Split is the edge itself (S14.12/13): the step drags it and reads
	// the width back. The id goes on the tooltip, not the label: a label is what
	// the element says, and an edge that says "Sidebar.Split" is an edge with the
	// wrong word on it.
	handle.Tooltip(ObsSidebarSplit)
	// v1's pointer event carries where the pointer is, not how far it moved:
	// the width follows the pointer's window X while the button is held, which
	// is what a drag of the edge looks like.
	var dragging bool
	handle.OnPointer(func(ev u.PointerEvent) {
		switch ev.Kind {
		case u.PointerPress:
			dragging = true
		case u.PointerRelease, u.PointerCancel:
			dragging = false
		case u.PointerMove:
			if dragging {
				a.setSidebarWidth(ev.Window.X)
			}
		}
	})
	handle.OnClick(func() { a.resetSidebarWidth() })
}

// sidebarWidth is the width the sidebar actually draws at: the dragged value,
// or the canvas's 240 when nothing has been dragged. The zero value of the field
// means "not dragged yet", which is why it is not initialised to 240 — a test
// that starts at 240 and a window that was never dragged are the same state.
func (a *App) sidebarActualWidth() float32 {
	if a.sidebarW <= 0 {
		return sidebarWidth
	}
	return a.sidebarW
}

// setSidebarWidth clamps and stores. The clamp is here rather than at the drag
// site because the reset and the drag both go through this door.
func (a *App) setSidebarWidth(w float32) {
	if w < sidebarMin {
		w = sidebarMin
	}
	if w > sidebarMax {
		w = sidebarMax
	}
	a.sidebarW = w
}

// resetSidebarWidth puts the width back to the canvas's 240 (S14.13).
func (a *App) resetSidebarWidth() {
	a.sidebarW = sidebarWidth
}

// sidebarInstances is the list: one card per endpoint, and the 新建实例 row
// that opens the wizard.
func (a *App) sidebarInstances(p palette) {
	l := a.language()
	u.Row().Style(s.Height(sidebarGroupHeight), s.Width(s.Percent(100)), s.NoShrink(true),
		s.Padding(0, 14), s.Gap(6), s.Align(s.Center)).Children(func() {
		u.Text(i18n.T(l, i18n.InstancesTitle)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		u.Row().Style(s.Grow(1), s.Basis(0))
		// The 新建实例 control is the plus; its label says what it opens.
		b := u.ButtonBase().Label(i18n.T(l, i18n.ActionCreate)).
			Tooltip(i18n.T(l, i18n.ActionCreate)).
			Style(s.Width(20), s.Height(20), s.NoShrink(true), s.Radius(4),
				s.Justify(s.Center), s.Align(s.Center))
		b.Children(func() { u.Icon(iconPlus).Style(s.FontSize(13), s.TextColor(p.TextMuted)) })
		b.OnClick(func() { a.openWizard() })
	})

	// For over the list cell: the sidebar is on every workspace screen, and a
	// plain loop here would keep the rows the window had when it opened.
	list := a.instanceListCell()
	u.Column().Style(s.Width(s.Percent(100)), s.Padding(0, 8), s.Gap(2), s.NoShrink(true)).Children(func() {
		u.For(list, func(inst *instance.Instance) string { return inst.ID }, func(inst *instance.Instance) {
			a.sidebarCard(p, l, inst)
		})
	})
}

func (a *App) sidebarCard(p palette, l i18n.Lang, inst *instance.Instance) {
	chosen := inst.ID == a.openID.Peek()

	// hover is this row's own cell: OnHover writes it, and the children below
	// read it as they build. v1 keeps the state in a Signal, so the row does
	// not have to be read before its children the way Hovered() demanded.
	hover := u.NewSignal(false)

	card := u.ButtonBase().Label(inst.Spec.Name).Tooltip(a.treeDetail(l, inst)).Style(s.Height(sidebarRowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
		s.Padding(3, 8), s.Align(s.Center), s.Gap(7))
	if chosen {
		card = card.Style(s.Background(p.Selection))
	}
	// A group, not a tab: a tab exposes its label as its whole readable content,
	// so the row's own action buttons never reached the access tree and no test
	// could find them. A group keeps its children.
	card = card.Role(u.RoleGroup).AccessSelected(chosen)
	card.OnHover(func(on bool) { hover.Set(on) })
	card.OnPointer(func(ev u.PointerEvent) {
		// A click anywhere but the actions opens the instance.
		if ev.Kind == u.PointerPress {
			a.openInstance(inst.ID)
		}
	})

	card.Children(func() {
		// The canvas's tree row: a twist, the folder (or two-card) glyph, then the
		// name over its meta line (Workspace-A: .side-item > .twist + .fold-ico +
		// .lines). The dot alone was a list, not a tree.
		u.Text("▾").Style(s.Width(10), s.NoShrink(true), s.FontSize(9),
			s.TextColor(p.TextMuted))
		u.Row().Style(s.Width(15), s.Height(15), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			icon := iconFolder
			if inst.Spec.Role != instance.Slave {
				icon = iconClient
			}
			u.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(p.TextMuted))
		})
		u.Row().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3),
			s.Background(instanceInk(inst, p)))
		u.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(0),
			s.Justify(s.Center)).Children(func() {
			ink := p.Text
			if chosen {
				ink = p.Accent
			}
			u.Text(inst.Spec.Name).Style(s.FontSize(typeData),
				s.FontWeight(s.Bold), s.TextColor(ink),
				s.SingleLine(true), s.Ellipsis("…"))
		})
		// S14.1–4: the row's actions while the pointer is on it, and the
		// subtitle yielding them its line. The tree is built once — v1 repaints
		// the cells that changed and does not run this body again — so a
		// conditional here was read at build time and never again: the actions
		// existed in code and could not appear on hover. Dynamic is the container
		// that re-runs its body when what it read changes; before it, `Peek`
		// hid the bug (it subscribes nothing) and `Get` alone did not fix it
		// (nothing re-ran the body to read it).
		u.Dynamic(func() {
			if !hover.Get() {
				// SidebarRow.Meta (S14.4) is this line: the step asks whether it
				// is showing. The id goes on a wrapper, not on the Text — a
				// Label replaces what a leaf element draws, which on a Text is
				// the line itself.
				meta := u.Row().Style(s.NoShrink(true))
				meta.Tooltip(ObsSidebarRowMeta)
				meta.Children(func() {
					u.Text(a.treeDetail(l, inst)).Style(s.FontSize(typeHint),
						s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
				})
			}
			if hover.Get() {
				a.sidebarRowActions(p, l, inst)
			}
		})
	})

	// SidebarRow.ContextMenu (S14.5) is this menu: ContextMenuBase keeps its open
	// state in a signal the step can read, which a plain ContextMenu does not
	// expose — and a step that cannot ask whether the menu is open cannot check
	// that a right click opened it.
	parts := u.ContextMenuBase(card, a.rowMenuOpen())
	parts.Popup(func(panel u.Element) {
		// SidebarRow.ContextMenu (S14.5) is the popup: the step asks whether the
		// menu is open, and the popup exists only while it is.
		panel.Label(ObsSidebarRowContextMenu)
		panel.Style(s.Padding(4), s.Radius(8), s.Background(p.Panel),
			s.BorderWidth(1), s.BorderColor(p.Hairline))
		parts.Item().Style(s.Padding(6, 10), s.Radius(6)).Label(i18n.T(l, i18n.ActionOpenDetail)).
			OnClick(func() { a.openInstance(inst.ID) })
		parts.Item().Style(s.Padding(6, 10), s.Radius(6)).Label(instanceActionLabel(l, inst)).
			OnClick(func() { a.toggleInstanceRun(inst.ID) })
		parts.Item().Style(s.Padding(6, 10), s.Radius(6)).Label(i18n.T(l, i18n.ActionDelete)).
			OnClick(func() {
				// S14.6: the menu asks; the dialog deletes. A menu that removed
				// the row on one press lost an instance to a mis-aimed click.
				a.askDelete(inst.ID)
			})
	})

	// 骨架 §2: the sidebar owns list.connection — a station's rows are its
	// masters, because that is what the operator opens the station to see.
	masters := inst.Masters
	if a.mastersOverride != nil {
		masters = *a.mastersOverride
	}
	if inst.Spec.Role == instance.Slave && masters > 0 {
		// The folded line is a button: pressing it has to redraw these rows, so the
		// body that reads `connsOpen` lives in a Dynamic. A plain read in the view's
		// body would be read once and never followed (mygo vet says so).
		u.Dynamic(func() { a.sidebarConnRows(p, l, inst, masters) })
	}
}

// sidebarRowActions is the actions a row shows while the pointer is on it
// (S14.1–3): start or stop, and delete. They are icon buttons with a tooltip,
// not text, because a 34px row fits two 22px squares and not two words.
//
// The icons do not take the row's click: the row opens the instance, and an
// action that also opened it would make 删除 open what it is about to remove.
func (a *App) sidebarRowActions(p palette, l i18n.Lang, inst *instance.Instance) {
	// The id names the control, not the copy: it is what the step watches. It
	// rides the tooltip rather than a Label — a Label replaces what the row
	// draws, and this row draws two icons.
	rowID := ObsSidebarRowHoverActions
	if inst.Spec.Role == instance.Slave {
		rowID = ObsSidebarConnHoverActions
	}
	u.Row().Tooltip(rowID).
		Style(s.Width(48), s.Height(22), s.NoShrink(true), s.Gap(2), s.Align(s.Center)).Children(func() {
		label := instanceActionLabel(l, inst)
		play := iconPlay
		if inst.State.Running() {
			play = iconStop
		}
		playBtn := u.ButtonBase().Label(label).Tooltip(label).Style(s.Width(22), s.Height(22), s.NoShrink(true), s.Radius(4),
			s.Justify(s.Center), s.Align(s.Center))
		playBtn.Children(func() { u.Icon(play).Style(s.FontSize(13), s.TextColor(p.TextMuted)) })
		playBtn.OnClick(func() { a.toggleInstanceRun(inst.ID) })

		del := i18n.T(l, i18n.ActionDelete)
		delBtn := u.ButtonBase().Label(del).Tooltip(del).Style(s.Width(22), s.Height(22), s.NoShrink(true), s.Radius(4),
			s.Justify(s.Center), s.Align(s.Center))
		delBtn.Children(func() { u.Icon(iconTrash).Style(s.FontSize(13), s.TextColor(p.TextMuted)) })
		delBtn.OnClick(func() { a.askDelete(inst.ID) })
	})
}

// sidebarConnRows is a station's master links: one row each, and past
// connRowsShown the rest collapse into one line.
//
// The count comes from the instance, and the rows are named by index: the
// protocol carries an address per master, but the brief asks for 主站-N in the
// tree, which is what an operator counts with.
func (a *App) sidebarConnRows(p palette, l i18n.Lang, inst *instance.Instance, masters int) {
	now := time.Now()
	// The canvas draws this line as a button, not a note: past connRowsShown the
	// rest of a station's masters were unreachable until this opened.
	//
	// A cell, not a locked field: this runs inside drawFrame, which already holds
	// the window's lock — taking it again here deadlocks the frame.
	open := a.connsOpenCell().Get()[inst.ID]
	shown := masters
	if !open && masters > connRowsShown {
		shown = connRowsShown
	}
	u.Column().Style(s.Width(s.Percent(100)), s.Padding(0, 8, 0, 20), s.Gap(1),
		s.NoShrink(true)).Children(func() {
		for i := range shown {
			name := i18n.Tf(l, i18n.SidebarMasterRow, i+1)
			hover := u.NewSignal(false)
			row := u.ButtonBase().Label(name).Style(s.Height(connRowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
				s.Padding(0, 8), s.Align(s.Center), s.Gap(6))
			row = row.Role(u.RoleGroup)
			row.OnHover(func(on bool) { hover.Set(on) })
			row.Children(func() {
				// The pulse (S14.7-9) replaces the static dot: a connection
				// carrying frames shows it animating, a quiet one still.
				a.liveDot(p, l, inst.ID, now)
				u.Text(name).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted),
					s.SingleLine(true))
				// Same reason as the instance row: the tree is built once, so
				// this has to be in a body that re-runs.
				u.Dynamic(func() {
					if hover.Get() {
						// S14.3: the connection row shows 断开 while the pointer is
						// on it.
						drop := i18n.T(l, i18n.ActionDisconnect)
						b := u.ButtonBase().Label(drop).Tooltip(drop).Style(s.Width(18), s.Height(16), s.NoShrink(true), s.Radius(3),
							s.Justify(s.Center), s.Align(s.Center))
						b.Children(func() {
							u.Icon(iconStop).Style(s.FontSize(10), s.TextColor(p.TextMuted))
						})
						// A master link is the station's, not this window's: there
						// is no per-master dial to close here, so the press says so
						// rather than doing nothing.
						b.OnClick(func() { a.notice = i18n.T(a.language(), i18n.NoticeStationNoLink) })
					}
				})
			})
		}
		if !open && masters > connRowsShown {
			label := i18n.Tf(l, i18n.SidebarMasterMore, masters-shown)
			b := u.ButtonBase().Label(label).Tooltip(label).Style(
				s.Height(connRowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
				s.Padding(0, 8), s.Justify(s.Start), s.Align(s.Center))
			b.Children(func() {
				u.Text(label).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted), s.SingleLine(true))
			})
			b.OnClick(func() {
				next := map[string]bool{}
				for k, v := range a.connsOpenCell().Peek() {
					next[k] = v
				}
				next[inst.ID] = true
				a.connsOpenCell().Set(next)
			})
		}
		if open && masters > connRowsShown {
			label := i18n.T(l, i18n.SidebarMasterLess)
			b := u.ButtonBase().Label(label).Tooltip(label).Style(
				s.Height(connRowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
				s.Padding(0, 8), s.Justify(s.Start), s.Align(s.Center))
			b.Children(func() {
				u.Text(label).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted), s.SingleLine(true))
			})
			b.OnClick(func() {
				next := map[string]bool{}
				for k, v := range a.connsOpenCell().Peek() {
					next[k] = v
				}
				delete(next, inst.ID)
				a.connsOpenCell().Set(next)
			})
		}
	})
}

// connsOpenCell is the set of stations showing all their masters, made with the
// window. A Signal, not a plain map: the folded line is a button, and pressing it
// has to redraw the list; a map read during the frame would never wake anything.
func (a *App) connsOpenCell() *u.Signal[map[string]bool] {
	if a.connsOpenSig == nil {
		// A map is not comparable, so the cell's equality is nil: every Set wakes
		// it, which is what a set of expanded stations wants.
		a.connsOpenSig = u.NewSignalFunc(map[string]bool{}, nil)
	}
	return a.connsOpenSig
}

// rowMenuOpen is the sidebar row's context menu state, made with the window: the
// one signal every row's menu shares, because only one can be open at a time.
func (a *App) rowMenuOpen() *u.Signal[bool] {
	if a.rowMenuSig == nil {
		a.rowMenuSig = u.NewSignal(false)
	}
	return a.rowMenuSig
}

func instanceActionLabel(l i18n.Lang, inst *instance.Instance) string {
	if inst.State.Running() {
		return i18n.T(l, i18n.ActionStop)
	}
	return i18n.T(l, i18n.ActionStartInstance)
}

// sidebarDot is the instance's state dot and, while frames are moving, the halo
// around it (S14.7–9).
