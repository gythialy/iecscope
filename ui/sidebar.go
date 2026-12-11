package ui

// The window's sidebar: the instance tree, shared by every screen.
//
// The canvas draws it as one rail down the left edge (Workspace-A: .sidebar):
// a traffic-light strip with the mark, the 实例 header with the new button, and
// the tree under it. A station's row carries its masters as children; a master
// and an idle station have none.
//
// Every row reveals its actions on hover AND on keyboard focus (the board's
// `.side-item:hover, .side-item:focus-within`), which is why the rows are
// groups with the actions as children rather than tabs: a tab exposes its label
// as its whole readable content, and the actions would never reach the access
// tree.

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

const (
	pulseCycle          = 1600 * time.Millisecond
	sidebarWidth        = 240 // 画布的默认宽度（骨架 §2）
	sidebarMin          = 200 // 再窄实例名 + 端点会折行
	sidebarMax          = 400 // 再宽工作区压不出一列点表
	sidebarGroupHeight  = 28
	sidebarLightsHeight = 38
	sidebarActionSize   = 22
)

// sidebarState is what the list reads once per rebuild: which instance is open,
// which stations show every link, and which link each instance is on.
type sidebarState struct {
	open     string
	expanded map[string]bool
	selected map[string]int
}

func (a *App) sidebar(p palette) {
	l := a.language()
	u.Column().Style(
		s.Height(s.Percent(100)), s.MinHeight(0), s.MinWidth(0),
		// The canvas's --sidebar-bg: --surface-2, one step below the page. The
		// three grounds are 侧栏 < 内容 < 卡片, and a sidebar painted with the
		// card's own white loses the first of them.
		s.Background(p.Sunken),
		s.Padding(0, 8, 8, 0),
	).Children(func() {
		a.sidebarTop(p)
		a.sidebarHead(p, l)
		a.sidebarList(p, l)
		a.sidebarAssets(p, l)
	})
}

// sidebarAssets is the library's door. 骨架 §2 puts list.assets in the rail and
// §5.4 says what it opens: the asset library is a screen of its own, so this row
// leaves the workspace instead of switching a view. It sits under the tree, at
// the rail's foot, because it is the one entry that is not an instance.
//
// Nothing is invented here: the row is the same geometry as a tree row (rowHeight,
// fieldRadius, the 8px inset) and takes the existing pressed tint on hover. No
// board annotates it yet - the boards predate the skeleton's 2026-12-10 note that
// added it - so the only structure it can follow is §2's, and the row is drawn as
// the plain entry that section describes.
func (a *App) sidebarAssets(p palette, l i18n.Lang) {
	label := i18n.T(l, i18n.PageAssets)
	// The accessible name is the observable's text, so the id a step watches
	// stays on the control that draws it after the move out of the topbar.
	row := u.ButtonBase().Label(observableText(l, ObsActionAssets)).Tooltip(label).Style(
		s.Height(rowHeight), s.Width(s.Percent(100)), s.NoShrink(true),
		s.Radius(fieldRadius), s.Padding(0, 8), s.Gap(6), s.Align(s.Center),
		s.Hover(s.Background(p.Pressed)))
	row.OnClick(func() { a.screen.Set(screenAssets) })
	row.Children(func() {
		u.Icon(iconFolder).Style(
			s.Width(15), s.Height(15), s.NoShrink(true), s.TextColor(p.TextMuted))
		u.Text(label).Style(
			s.FontSize(typeData), s.SingleLine(true), s.TextColor(p.TextMuted))
	})
}

// sidebarTop is the lights' room and the mark. The lights are the window's own
// and already sit there; this row reserves their width and puts the mark beside
// them (Workspace-A: .side-top > .lights + .brand).
func (a *App) sidebarTop(p palette) {
	bar := u.Current().TitleBar().Peek()
	u.Row().Style(s.Height(max(sidebarLightsHeight, bar.Height)),
		s.Width(s.Percent(100)), s.NoShrink(true),
		// Padding(top, right, bottom, left): the lights' room is the LEFT inset.
		s.Padding(0, 12, 0, titleBarLeft(bar)),
		s.Align(s.Center)).DragWindow().Children(func() {
		a.brand(p)
	})
}

// sidebarHead is the 实例 line: the title, the ceiling note when the list is
// full, and the plus that opens the wizard. At the ceiling the note says so
// instead of opening a wizard whose save would be refused (F12.3, S14).
func (a *App) sidebarHead(p palette, l i18n.Lang) {
	list := a.instanceListCell()
	u.Row().Style(s.Height(sidebarGroupHeight), s.Width(s.Percent(100)),
		s.NoShrink(true), s.Padding(0, 6), s.Gap(6), s.Align(s.Center)).Children(func() {
		u.Text(i18n.T(l, i18n.InstancesTitle)).Style(
			s.FontSize(typeHint), s.FontWeight(s.Bold), s.TextColor(p.TextMuted),
			s.NoShrink(true))
		u.Row().Style(s.Grow(1), s.Basis(0))
		// The ceiling note is inline, as the state matrix draws it: a tooltip
		// alone is a reason the operator only meets after a failed press.
		u.Show(func() bool { return len(list.Get()) >= a.instances.Ceiling() }, func() {
			u.Text(i18n.Tf(l, i18n.SidebarAtCeiling, a.instances.Ceiling())).Style(
				s.FontSize(typeHint), s.TextColor(p.Warning),
				s.SingleLine(true), s.Ellipsis("…"))
		})
		a.sidebarNewButton(p, l, list)
	})
}

// sidebarNewButton is the plus. Bindings, not an if: the view runs once, so a
// plain check would decide the ceiling at the count the window opened with.
func (a *App) sidebarNewButton(p palette, l i18n.Lang, list *u.Signal[[]*instance.Instance]) {
	b := u.ButtonBase().Label(i18n.T(l, i18n.ActionCreate)).
		Style(s.Width(20), s.Height(20), s.NoShrink(true), s.Radius(4),
			s.Justify(s.Center), s.Align(s.Center)).
		Disabled(func() bool { return len(list.Get()) >= a.instances.Ceiling() }).
		Tooltip(func() string {
			if len(list.Get()) >= a.instances.Ceiling() {
				return i18n.Tf(l, i18n.SidebarAtCeiling, a.instances.Ceiling())
			}
			return i18n.T(l, i18n.ActionCreate)
		})
	b.OnClick(func() {
		if len(list.Peek()) >= a.instances.Ceiling() {
			return
		}
		a.openWizard()
	})
	b.Children(func() { u.Icon(iconPlus).Style(s.FontSize(13), s.TextColor(p.TextMuted)) })
}

// sidebarList is the tree. One Dynamic around it because every row reads state
// that moves after the first frame: the open instance, the folded links and
// the chosen link.
func (a *App) sidebarList(p palette, l i18n.Lang) {
	u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		u.Dynamic(func() {
			st := sidebarState{
				open:     a.openID.Get(),
				expanded: a.connsOpenCell().Get(),
				selected: a.connSelCell().Get(),
			}
			for _, inst := range a.instanceListCell().Get() {
				a.sidebarRow(p, l, inst, st)
			}
		})
	})
}

// sidebarRow is one instance and, for a station, its links.
func (a *App) sidebarRow(p palette, l i18n.Lang, inst *instance.Instance, st sidebarState) {
	chosen := st.open == inst.ID

	row := u.ButtonBase().Label(inst.Spec.Name).Tooltip(a.treeDetail(l, inst)).
		Style(s.Height(rowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
			s.Padding(0, 8), s.Gap(6), s.Align(s.Center),
			// The actions are laid over the row's end, as the board's
			// absolutely placed .row-act is.
			s.Position(s.Relative),
			s.Dynamic(func() s.Attr {
				if chosen {
					return s.Background(p.Selection)
				}
				return s.Background(s.Transparent)
			}),
			s.Hover(s.Background(p.Pressed)))
	// A group, not a tab: a tab exposes its label as its whole readable
	// content, so the row's own action buttons never reached the access tree.
	// The selected state is a binding, not an if: the row is made once per
	// rebuild and the open instance moves under it.
	row = row.Role(u.RoleGroup).Group().Focusable().
		AccessSelected(func() bool { return a.openID.Get() == inst.ID })
	// Enter and Space are what a focused row must answer: without them the row
	// is a tab stop that does nothing.
	row.OnKey(func(ev u.KeyEvent) bool {
		if ev.Key != u.KeyEnter && ev.Key != u.KeySpace {
			return false
		}
		a.openInstance(inst.ID)
		return true
	})
	row.OnPointer(func(ev u.PointerEvent) {
		// A press anywhere but the actions opens the instance; the actions are
		// their own elements, so a press on one never reaches this handler.
		if ev.Kind == u.PointerPress {
			a.openInstance(inst.ID)
		}
	})

	conns := a.connRows(l, inst)
	kids := inst.Spec.Role == instance.Slave && len(conns) > 0
	open := st.expanded[inst.ID]
	shown := len(conns)
	if !open && shown > connRowsShown {
		shown = connRowsShown
	}

	row.Children(func() {
		// The canvas's tree row: a twist, the folder (or two-card) glyph, the
		// state dot, then the name with the meta line at the other end
		// (Workspace-A: .side-item > .twist + .fold-ico + .lines).
		twistStyle := []s.Attr{
			s.Width(10), s.NoShrink(true), s.FontSize(9),
			s.TextColor(p.TextMuted),
		}
		if !kids {
			// A leaf keeps the indent without the glyph, as the board's
			// .twist.spacer does.
			twistStyle = append(twistStyle, s.Opacity(0))
		}
		u.Text("▾").Style(twistStyle...)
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
		u.Text(inst.Spec.Name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0),
			s.FontSize(typeData), s.FontWeight(s.Bold),
			s.SingleLine(true), s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				if chosen {
					return s.TextColor(p.Accent)
				}
				return s.TextColor(p.Text)
			}))
		// SidebarRow.Meta (S14.4) is this line: it yields to the actions,
		// which cannot both fit in a 30px row. The id goes on a wrapper, not
		// on the Text: a Label replaces what a leaf draws, and on a Text that
		// is the line itself.
		meta := u.Row().Style(s.NoShrink(true), s.MaxWidth(s.Percent(55)),
			s.GroupHover(s.Invisible(true)), s.GroupFocusWithin(s.Invisible(true)))
		meta.Tooltip(ObsSidebarRowMeta)
		meta.Children(func() {
			u.Text(a.treeDetail(l, inst)).Style(s.FontSize(typeHint),
				s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
		})
		a.sidebarInstanceActions(p, l, inst)
	})

	parts := u.ContextMenuBase(row, a.sidebarMenu(instanceMenuKey(inst.ID)))
	parts.Popup(func(panel u.Element) {
		// SidebarRow.ContextMenu (S14.5) is this popup: the step asks whether
		// the menu is open, and the popup exists only while it is.
		panel.Label(ObsSidebarRowContextMenu)
		panel.Style(s.Padding(4), s.Radius(8), s.Background(p.Panel),
			s.BorderWidth(1), s.BorderColor(p.Hairline))
		a.instanceMenuItems(p, l, parts, inst)
	})

	if !kids {
		return
	}
	u.Column().Style(s.Width(s.Percent(100)), s.Padding(0, 8, 2, 20),
		s.Gap(1), s.NoShrink(true)).Children(func() {
		for i, c := range conns[:shown] {
			a.sidebarConnRow(p, l, inst, c, i, st.selected[inst.ID] == i)
		}
		if len(conns) > connRowsShown {
			a.sidebarFold(p, l, inst.ID, len(conns), open)
		}
	})
}

// sidebarInstanceActions is what a row shows while the pointer is on it or the
// keyboard is in it (S14.1–3): start or stop, and delete. Icon buttons with a
// tooltip, because a 30px row fits two 22px squares and not two words.
func (a *App) sidebarInstanceActions(p palette, l i18n.Lang, inst *instance.Instance) {
	u.Row().Style(
		s.Position(s.Absolute), s.Right(4), s.Top(0), s.Bottom(0),
		s.Width(46), s.NoShrink(true), s.Gap(1), s.Align(s.Center),
		s.Invisible(true),
		s.GroupHover(s.Invisible(false)), s.GroupFocusWithin(s.Invisible(false)),
	).Tooltip(ObsSidebarRowHoverActions).Children(func() {
		label := instanceActionLabel(l, inst)
		play := iconPlay
		if inst.State.Running() {
			play = iconStop
		}
		run := u.ButtonBase().Label(label).Tooltip(label).Style(
			s.Width(sidebarActionSize), s.Height(sidebarActionSize), s.NoShrink(true),
			s.Radius(4), s.Justify(s.Center), s.Align(s.Center),
			s.Hover(s.Background(p.Pressed)))
		run.Children(func() {
			u.Icon(play).Style(s.FontSize(13), s.TextColor(p.TextMuted))
		})
		run.OnClick(func() { a.toggleInstanceRun(inst.ID) })

		del := i18n.T(l, i18n.ActionDelete)
		delBtn := u.ButtonBase().Label(del).Tooltip(del).Style(
			s.Width(sidebarActionSize), s.Height(sidebarActionSize), s.NoShrink(true),
			s.Radius(4), s.Justify(s.Center), s.Align(s.Center),
			s.Hover(s.Background(p.ErrBG)))
		delBtn.Children(func() {
			u.Icon(iconTrash).Style(s.FontSize(13), s.TextColor(p.TextMuted))
		})
		delBtn.OnClick(func() { a.askDelete(inst.ID) })
	})
}

// menuItemStyle is one context-menu row: the board's .mi, 26 high.
func menuItemStyle() []s.Attr {
	return []s.Attr{s.Padding(6, 10), s.Radius(6), s.MinHeight(26)}
}

// instanceMenuItems is the instance's full action set (SidebarMenus-A: 打开,
// 停止, 复制为新实例, 实例设置…, 在文件管理器中显示数据目录, 删除…).
func (a *App) instanceMenuItems(p palette, l i18n.Lang, parts *u.MenuParts, inst *instance.Instance) {
	item := func(label string, fn func()) u.Element {
		return parts.Item().Style(menuItemStyle()...).Label(label).OnClick(fn)
	}
	item(i18n.T(l, i18n.ActionOpenInstance), func() { a.openInstance(inst.ID) })
	parts.Separator()
	item(instanceActionLabel(l, inst), func() { a.toggleInstanceRun(inst.ID) })
	dup := item(i18n.T(l, i18n.ActionDuplicateInst), func() { a.duplicateInstance(inst.ID) })
	if len(a.instanceListCell().Peek()) >= a.instances.Ceiling() {
		dup.AccessDisabled(true)
	}
	parts.Separator()
	set := item(i18n.T(l, i18n.ActionInstanceSettings), func() { a.instanceSettings(inst.ID) })
	if inst.State.Running() {
		set.AccessDisabled(true)
		set.Description(i18n.T(l, i18n.SidebarRunningLock))
	}
	item(i18n.T(l, i18n.ActionRevealDataDir), func() { a.revealDataDir(inst.ID) })
	parts.Separator()
	parts.Item().Style(append(menuItemStyle(), s.TextColor(p.Danger))...).
		Label(i18n.T(l, i18n.ActionDelete)).
		OnClick(func() { a.askDelete(inst.ID) })
}

// instanceSettings opens the drawer, or says why it cannot while the instance
// runs: its port and carrier are in use, and the drawer would edit a copy.
func (a *App) instanceSettings(id string) {
	if inst, err := a.instances.Get(id); err == nil && inst.State.Running() {
		a.notice = i18n.T(a.language(), i18n.SidebarRunningLock)
		a.bump()
		return
	}
	a.openSettings(id)
}

// revealDataDir shows the instance's directory in the file manager.
func (a *App) revealDataDir(id string) {
	inst, err := a.instances.Get(id)
	if err != nil {
		a.notice = err.Error()
		a.bump()
		return
	}
	if a.reveal != nil {
		a.reveal(inst.DataDir)
		return
	}
	mygo.Shell.ShowItemInFolder(inst.DataDir)
}

// duplicateInstance copies the row as a new instance: the role is fixed at
// creation, so a copy is the way to a second one of the same shape (F12.4).
func (a *App) duplicateInstance(id string) {
	l := a.language()
	if len(a.instances.List()) >= a.instances.Ceiling() {
		a.notice = i18n.Tf(l, i18n.SidebarAtCeiling, a.instances.Ceiling())
		a.bump()
		return
	}
	cp, err := a.instances.Duplicate(id)
	if err != nil {
		a.notice = err.Error()
		a.bump()
		return
	}
	a.notice = i18n.Tf(l, i18n.NoticeInstanceDup, cp.Spec.Name)
	a.refreshInstances()
	a.bump()
}

// sidebarFold is the 展开其余 N 个连接… line. The canvas draws it as a button,
// not a note: past connRowsShown the rest of a station's links were otherwise
// unreachable.
func (a *App) sidebarFold(p palette, l i18n.Lang, id string, total int, open bool) {
	label := i18n.Tf(l, i18n.SidebarMasterMore, total-connRowsShown)
	if open {
		label = i18n.T(l, i18n.SidebarMasterLess)
	}
	b := u.ButtonBase().Label(label).Tooltip(label).Style(
		s.Height(connRowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
		s.Padding(0, 8), s.Justify(s.Start), s.Align(s.Center),
		s.Hover(s.Background(p.Pressed)))
	b.Children(func() {
		u.Text(label).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted), s.SingleLine(true))
	})
	b.OnClick(func() {
		next := map[string]bool{}
		for k, v := range a.connsOpenCell().Peek() {
			next[k] = v
		}
		if open {
			delete(next, id)
		} else {
			next[id] = true
		}
		a.connsOpenCell().Set(next)
	})
}

// connsOpenCell is the set of stations showing all their masters, made with the
// window. A Signal, not a plain map: the folded line is a button, and pressing
// it has to redraw the list; a map read during the frame would never wake
// anything.
func (a *App) connsOpenCell() *u.Signal[map[string]bool] {
	if a.connsOpenSig == nil {
		// A map is not comparable, so the cell's equality is nil: every Set
		// wakes it, which is what a set of expanded stations wants.
		a.connsOpenSig = u.NewSignalFunc(map[string]bool{}, nil)
	}
	return a.connsOpenSig
}

// instanceMenuKey is the instance row's menu key: one menu per row, not one for
// the whole rail.
func instanceMenuKey(id string) string { return "inst:" + id }

// sidebarMenu is one row's menu state, made on first use and kept: a menu that
// outlives its row's rebuilds is a menu that stays open while the frame loop
// redraws the list under it.
func (a *App) sidebarMenu(key string) *u.Signal[bool] {
	if a.sidebarMenus == nil {
		a.sidebarMenus = map[string]*u.Signal[bool]{}
	}
	if sig, ok := a.sidebarMenus[key]; ok {
		return sig
	}
	sig := u.NewSignal(false)
	a.sidebarMenus[key] = sig
	return sig
}

func instanceActionLabel(l i18n.Lang, inst *instance.Instance) string {
	if inst.State.Running() {
		return i18n.T(l, i18n.ActionStop)
	}
	return i18n.T(l, i18n.ActionStartInstance)
}
