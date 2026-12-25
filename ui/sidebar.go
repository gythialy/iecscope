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
	"errors"
	"strings"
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
	sidebarLightsHeight = 38
)

// sidebarState is what the list reads once per rebuild: which instance is open,
// which stations show every link, which link each instance is on, and which
// stations have their link subtree folded away (S14.19).
type sidebarState struct {
	open      string
	expanded  map[string]bool
	selected  map[string]int
	collapsed map[string]bool
}

func (a *App) sidebar(p palette) {
	l := a.language()
	sunkenPane(p, s.MinHeight(0), s.MinWidth(0),
		// The canvas's --sidebar-bg: --surface-2, one step below the page. The
		// three grounds are 侧栏 < 内容 < 卡片, and a sidebar painted with the
		// card's own white loses the first of them.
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
	row := sideEntry(p, observableText(l, ObsActionAssets),
		s.Width(s.Percent(100)), s.NoShrink(true)).Tooltip(label)
	// ActionAssets (S14.32) is this entry: the step presses the sidebar's row,
	// so the id sits on the row that leaves for the library.
	row = row.Description(ObsActionAssets)
	row.OnClick(func() { a.screen.Set(screenAssets) })
	row.Children(func() {
		navIcon(iconFolder, p.TextMuted, s.NoShrink(true))
		u.Text(label).Style(
			s.FontSize(typeData), s.SingleLine(true), s.TextColor(p.TextMuted))
	})
}

// sidebarTop is the lights' room and the mark. The lights are the window's own
// and already sit there; this row reserves their width and puts the mark beside
// them (Workspace-A: .side-top > .lights + .brand).
func (a *App) sidebarTop(p palette) {
	bar := u.Current().TitleBar().Peek()
	lightsRow(bar.Height,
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
	navGroupRow(s.NoShrink(true), s.Padding(0, 6), s.Gap(6), s.Align(s.Center)).Children(func() {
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
//
// It is the row tier's square (22, contract button.row: the canvas's .sidebar-add
// draws it 22×22 in a 1px box on the panel fill). It used to be a 20px bare
// glyph, which is difference 1-4 of real-app-diff-2026-12-25: the board's box
// was missing, and 20 was a height no tier owns.
func (a *App) sidebarNewButton(p palette, l i18n.Lang, list *u.Signal[[]*instance.Instance]) {
	b := railAddButton(p).
		Label(i18n.T(l, i18n.ActionCreate)).
		Disabled(func() bool { return len(list.Get()) >= a.instances.Ceiling() }).
		Tooltip(func() string {
			if len(list.Get()) >= a.instances.Ceiling() {
				return i18n.Tf(l, i18n.SidebarAtCeiling, a.instances.Ceiling())
			}
			return i18n.T(l, i18n.ActionCreate)
		})
	// ActionNewInstance (S14.33) is this control: the id rides the description,
	// so a step finds the button without the id being drawn.
	//
	// At the ceiling the description is the reason the press does nothing
	// (F12.3, S14.34) — the tooltip states it, and the row states it inline
	// beside the title — so the id steps aside there: a sentence a screen
	// reader reads whole is worth more than an identifier read after it.
	b = b.Description(func() string {
		if len(list.Get()) >= a.instances.Ceiling() {
			return ""
		}
		return ObsActionNewInstance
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
			list := a.instanceListCell().Get()
			if len(list) == 0 {
				// Nothing to draw: the rail says so in the catalogue's own
				// words rather than leaving a blank column (S14.21). No row
				// handles either, so the keyboard has nothing to walk.
				a.sidebarRows = nil
				a.sidebarEmpty(p, l)
				return
			}
			st := sidebarState{
				open:      a.openID.Get(),
				expanded:  a.connsOpenCell().Get(),
				selected:  a.connSelCell().Get(),
				collapsed: a.collapsedCell().Get(),
			}
			// One handle per row, filled as the rows are made: a row's own key
			// handler has to reach the row beside it (S14.18), and the open
			// instance's row has to be scrolled to (S14.22).
			a.sidebarRows = make(map[string]u.Element, len(list))
			for _, inst := range list {
				a.sidebarRow(p, l, inst, st)
			}
			a.revealOpenRow(st.open)
		})
	})
}

// sidebarEmpty is the rail's empty state (S14.21): the first run, before any
// instance exists. It is the list screen's own line rather than a new one, and
// it carries the id the step watches so an empty rail is a drawn state and not
// an absence a test cannot tell from a broken one.
func (a *App) sidebarEmpty(p palette, l i18n.Lang) {
	u.Text(i18n.T(l, i18n.InstancesEmpty)).Style(
		s.FontSize(typeHint), s.TextColor(p.TextMuted),
		s.SingleLine(true), s.Ellipsis("…"),
		s.MarginLeft(8)).Tooltip(ObsSidebarEmpty)
}

// sidebarTwist is a station's disclosure control (S14.19/20): the twist the row
// folds its link subtree with.
//
// A button, not the glyph it draws: a press on it toggles the subtree and never
// opens the instance, which is what pressing the row's own body does. The state
// rides mygo's Expanded, so what assistive technology reads is whether the
// subtree shows — a chevron that only turned would be a state nothing can ask
// about.
func (a *App) sidebarTwist(p palette, l i18n.Lang, id string, unfolded bool) {
	name, glyph := i18n.T(l, i18n.SidebarMasterUnfold), "▸"
	if unfolded {
		name, glyph = i18n.T(l, i18n.SidebarMasterFold), "▾"
	}
	tw := sideTwist().Label(name).Tooltip(ObsSidebarRowFold).Expanded(unfolded)
	tw.OnClick(func() { a.collapseInstance(id) })
	tw.Children(func() {
		u.Text(glyph).Style(s.FontSize(9), s.TextColor(p.TextMuted),
			s.SingleLine(true))
	})
}

// sidebarRow is one instance and, for a station, its links.
func (a *App) sidebarRow(p palette, l i18n.Lang, inst *instance.Instance, st sidebarState) {
	// The row whose name is being edited in place draws the field instead of
	// the row (S14.23): the name is what the operator is working on, and a row
	// that also opened the instance under the field would take the keyboard
	// away from it.
	if a.renaming.Get() == inst.ID {
		a.sidebarRenameRow(p, l, inst)
		return
	}
	chosen := st.open == inst.ID

	row := sideRow(p, inst.Spec.Name, chosen,
		s.Width(s.Percent(100)),
		// The actions are laid over the row's end, as the board's
		// absolutely placed .row-act is.
		s.Position(s.Relative)).Tooltip(a.treeDetail(l, inst))
	// A group, not a tab: a tab exposes its label as its whole readable
	// content, so the row's own action buttons never reached the access tree.
	// The selected state is a binding, not an if: the row is made once per
	// rebuild and the open instance moves under it.
	row = row.Role(u.RoleGroup).Group().Focusable().
		AccessSelected(func() bool { return a.openID.Get() == inst.ID })
	// Enter and Space open the row; Up and Down walk the list, Home and End go
	// to its ends (S14.18). A row that only answered Enter would be a list of
	// tab stops with no way between them.
	row.OnKey(func(ev u.KeyEvent) bool {
		switch ev.Key {
		case u.KeyEnter, u.KeySpace:
			a.openInstance(inst.ID)
			return true
		case u.KeyDown:
			return a.moveSidebarFocus(inst.ID, 1)
		case u.KeyUp:
			return a.moveSidebarFocus(inst.ID, -1)
		case u.KeyHome:
			return a.focusSidebarEdge(false)
		case u.KeyEnd:
			return a.focusSidebarEdge(true)
		case u.KeyF2:
			// The row's own name becomes a field where it stands (S14.23).
			// Only an instance row renames: a link's row has no F2 handler.
			a.beginRename(inst)
			return true
		}
		return false
	})
	row.OnPointer(func(ev u.PointerEvent) {
		// A press anywhere but the actions opens the instance; the actions are
		// their own elements, so a press on one never reaches this handler.
		if ev.Kind != u.PointerPress {
			return
		}
		// A double click on the row renames it in place too (S14.23): the
		// pointer's way to the same field the keyboard opens with F2.
		if ev.Clicks >= 2 {
			a.beginRename(inst)
			return
		}
		a.openInstance(inst.ID)
	})

	conns := a.connRows(l, inst)
	kids := inst.Spec.Role == instance.Slave && len(conns) > 0
	// unfolded is whether the station's subtree shows (S14.19), and allLinks
	// whether it shows the links past the third (the fold line's own state).
	unfolded := !st.collapsed[inst.ID]
	allLinks := st.expanded[inst.ID]
	shown := len(conns)
	if !allLinks && shown > connRowsShown {
		shown = connRowsShown
	}

	row.Children(func() {
		// The canvas's tree row: a twist, the folder (or two-card) glyph, then
		// the name with the meta line at the other end
		// (Workspace-A: .side-item > .twist + .fold-ico + .lines).
		if kids {
			a.sidebarTwist(p, l, inst.ID, unfolded)
		} else {
			// A leaf keeps the indent without the glyph, as the board's
			// .twist.spacer does.
			u.Text("▾").Style(s.Width(twistWidth), s.NoShrink(true),
				s.FontSize(9), s.TextColor(p.TextMuted), s.Opacity(0))
		}
		// One glyph for every instance row (difference 1-15): the boards draw
		// the folder on all 21 of them, and what role the row is belongs to the
		// meta line (104 从站 / 104 主站), not to a second glyph.
		iconBox(iconFolder, p.TextMuted)
		u.Row().Style(s.Align(s.Baseline), s.Gap(8), s.MinWidth(0),
			s.MarginLeft(s.AutoMargin), s.Grow(1), s.Basis(0)).Children(func() {
			// SidebarRow.Name (S14.24–S14.28) is this line: the name the row
			// shows, which a rename reads back. The id is a Description rather
			// than a tooltip, so a screen reader is told the name, not an id.
			u.Text(inst.Spec.Name).Description(ObsSidebarRowName).Style(s.NoShrink(true),
				s.FontSize(typeName), s.FontWeight(s.Semibold),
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
			meta := u.Row().Style(s.NoShrink(true), s.MarginLeft(s.AutoMargin),
				s.GroupHover(s.Invisible(true)), s.GroupFocusWithin(s.Invisible(true)))
			meta.Tooltip(ObsSidebarRowMeta)
			meta.Children(func() {
				u.Text(a.treeDetail(l, inst)).Style(s.FontSize(typeHint),
					s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
			})
		})
		a.sidebarInstanceActions(p, l, inst)
	})

	// The handle the keyboard walks the list by (S14.18) and the one the open
	// instance is scrolled to (S14.22).
	if a.sidebarRows == nil {
		a.sidebarRows = map[string]u.Element{}
	}
	a.sidebarRows[inst.ID] = row

	parts := u.ContextMenuBase(row, a.sidebarMenu(instanceMenuKey(inst.ID)))
	parts.Popup(func(panel u.Element) {
		// SidebarRow.ContextMenu (S14.5) is this popup: the step asks whether
		// the menu is open, and the popup exists only while it is.
		panel.Label(ObsSidebarRowContextMenu)
		panel.Style(menuPanelStyle(p)...)
		a.instanceMenuItems(p, l, parts, inst)
	})

	if !kids || !unfolded {
		// A folded station draws neither its links nor the line that would
		// open the rest of them: the subtree is one thing, folded or not
		// (S14.19).
		return
	}
	u.Column().Style(s.Width(s.Percent(100)), s.Padding(0, 8, 2, 20),
		s.Gap(1), s.NoShrink(true)).Children(func() {
		for i, c := range conns[:shown] {
			a.sidebarConnRow(p, l, inst, c, i, st.selected[inst.ID] == i)
		}
		if len(conns) > connRowsShown {
			a.sidebarFold(p, l, inst.ID, len(conns), allLinks)
		}
	})
}

// sidebarRenameRow is the instance row while its name is edited in place
// (S14.23–S14.29): the name becomes a field holding it; Enter and leaving the
// field save, Esc throws the typing away, and a name the manager refuses as
// taken is refused under the field with the field still open (F12.1: refused
// in place, no automatic suffix).
func (a *App) sidebarRenameRow(p palette, l i18n.Lang, inst *instance.Instance) {
	col := sideRenameRow()
	var field u.Element
	col.Children(func() {
		in := fieldInput(a.renameText, s.Width(s.Percent(100)))
		in = in.OnSubmit(func() { a.submitRename(inst.ID) }).
			OnTextKey(func(k u.TextKey) bool {
				// Esc is not a save: the row reads the name it had and
				// nothing is written (S14.26).
				if k.Key == u.KeyEscape && k.Mods == 0 {
					a.closeRename()
					return true
				}
				return false
			})
		// Leaving the field saves what Enter saves (S14.25). A field a rebuild
		// makes again is not the operator leaving it, so the refusal already
		// standing for this name is not sent to the manager twice.
		field = in.Description(ObsSidebarRowRename).OnFocusLeave(func() {
			if a.renaming.Peek() != inst.ID {
				return
			}
			a.submitRename(inst.ID)
		})
		// The refusal line (S14.29) shows in a group of its own: what it says
		// is its own read, so the refusal cannot remake the field above it.
		u.Show(func() bool { return a.renameErr.Get() != "" }, func() {
			line := sideRenameError()
			line.Children(func() {
				// The id rides the line itself: a wrapper with no words of its
				// own is a box assistive technology is not told about.
				u.Text(func() string { return a.renameErr.Get() }).Description(ObsSidebarRowRenameError).Style(
					s.FontSize(typeHint), s.TextColor(p.Danger),
					s.SingleLine(true), s.Ellipsis("…"))
			})
		})
	})

	// The keyboard walks the rail by these handles (S14.18); while a row is
	// being renamed the handle is the field, which is what has the keyboard.
	if a.sidebarRows == nil {
		a.sidebarRows = map[string]u.Element{}
	}
	a.sidebarRows[inst.ID] = field

	// The field is made by the rebuild that opens it, so the keyboard reaches
	// it only once it exists — and only once: a later rebuild must not take
	// the caret back from wherever the operator put it.
	if a.renameFocus == inst.ID {
		a.renameFocus = ""
		field.Focus()
	}
}

// beginRename opens a row's field on the name it shows (S14.23): F2 on the row
// with the keyboard, or a double click on it.
func (a *App) beginRename(inst *instance.Instance) {
	a.renameText.Set(inst.Spec.Name)
	a.renameErr.Set("")
	a.renameRefused = ""
	a.renameFocus = inst.ID
	a.renaming.Set(inst.ID)
}

// closeRename folds the field away and forgets what was typed: Esc (S14.26), a
// name trimmed to nothing (S14.27) and a name left as it was (S14.28) all leave
// the row with the name it had, and write nothing.
func (a *App) closeRename() {
	a.renameRefused = ""
	a.renameErr.Set("")
	a.renaming.Set("")
}

// submitRename is what Enter and leaving the field both do (S14.24/25): one
// save path, so losing the focus cannot throw away what Enter keeps.
func (a *App) submitRename(id string) {
	l := a.language()
	inst, err := a.instances.Get(id)
	if err != nil {
		a.closeRename()
		return
	}
	name := strings.TrimSpace(a.renameText.Peek())
	// A name trimmed to nothing, or the name the row already shows: no request
	// (S14.27, S14.28). The field folds back and the file is not rewritten.
	if name == "" || name == inst.Spec.Name {
		a.closeRename()
		return
	}
	if rerr := a.instances.Rename(id, name); rerr != nil {
		if errors.Is(rerr, instance.ErrDuplicate) {
			// F12.1: refused in place, no automatic suffix — the field stays
			// open and the line under it says why (S14.29).
			if a.renameRefused == name {
				return
			}
			a.renameRefused = name
			a.renameErr.Set(i18n.T(l, i18n.SidebarRenameDuplicate))
			return
		}
		a.closeRename()
		a.notice = rerr.Error()
		a.bump()
		return
	}
	// The name is the manager's now, so the list, the crumb and the title read
	// it from there; the directory is untouched (F9.7).
	a.closeRename()
	a.refreshInstances()
	a.bump()
}

// moveSidebarFocus walks the keyboard up or down the instance rows (S14.18).
// delta is -1 or 1. The links under a station are not in the walk: they are
// the row's own content, reached by opening the row, and a walk that stepped
// through them would make the distance between two instances depend on how
// many masters each one happens to have.
//
// At either end the key is taken and the focus stays where it is: a rail that
// let the focus escape into the workspace would lose the operator's place.
func (a *App) moveSidebarFocus(id string, delta int) bool {
	list := a.instanceListCell().Peek()
	at := -1
	for i, inst := range list {
		if inst.ID == id {
			at = i
			break
		}
	}
	if at < 0 {
		return false
	}
	next := at + delta
	if next < 0 || next >= len(list) {
		return true
	}
	return a.focusSidebarRow(list[next].ID)
}

// focusSidebarEdge puts the keyboard on the first or the last instance row:
// Home and End (S14.18).
func (a *App) focusSidebarEdge(last bool) bool {
	list := a.instanceListCell().Peek()
	if len(list) == 0 {
		return false
	}
	if last {
		return a.focusSidebarRow(list[len(list)-1].ID)
	}
	return a.focusSidebarRow(list[0].ID)
}

// focusSidebarRow gives one instance row the keyboard focus (S14.18). The
// handles are the rows the last rebuild made, so a handle to a row that is gone
// has no node behind it and Focus on it does nothing.
func (a *App) focusSidebarRow(id string) bool {
	el, ok := a.sidebarRows[id]
	if !ok {
		return false
	}
	el.Focus()
	return true
}

// revealOpenRow scrolls the rail to the instance that just became the open one
// (S14.22): the row the operator is looking at must not be a row the rail
// scrolled out of sight.
//
// Only when it changed: a rebuild for another reason — a link picked, a subtree
// folded — leaves the list where the operator put it.
func (a *App) revealOpenRow(id string) {
	if id == "" || id == a.sidebarRevealed {
		return
	}
	a.sidebarRevealed = id
	if el, ok := a.sidebarRows[id]; ok {
		el.ScrollIntoView(u.ScrollIntoViewOptions{})
	}
}

// sidebarInstanceActions is what a row shows while the pointer is on it or the
// keyboard is in it (S14.1–3): start or stop, and delete. Icon buttons with a
// tooltip, because a 30px row fits two 22px squares and not two words.
func (a *App) sidebarInstanceActions(p palette, l i18n.Lang, inst *instance.Instance) {
	hoverActionsRail(
		s.Position(s.Absolute), s.Right(4), s.Top(0), s.Bottom(0),
	).Tooltip(ObsSidebarRowHoverActions).Children(func() {
		label := instanceActionLabel(l, inst)
		run := sideAction(p).Label(label).Tooltip(label)
		run.Children(func() {
			u.Icon(iconPower).Style(s.FontSize(13), s.TextColor(p.TextMuted))
		})
		run.OnClick(func() { a.toggleInstanceRun(inst.ID) })

		del := i18n.T(l, i18n.ActionDelete)
		delBtn := dangerAction(p).Label(del).Tooltip(del)
		delBtn.Children(func() {
			u.Icon(iconTrash).Style(s.FontSize(13), s.TextColor(p.TextMuted),
				s.GroupHover(s.TextColor(p.Danger)))
		})
		delBtn.OnClick(func() { a.askDelete(inst.ID) })
	})
}

// instanceMenuItems is the instance's full action set (SidebarMenus-A: 打开,
// 停止, 复制为新实例, 实例设置…, 在文件管理器中显示数据目录, 删除…).
func (a *App) instanceMenuItems(p palette, l i18n.Lang, parts *u.MenuParts, inst *instance.Instance) {
	item := func(label string, fn func()) u.Element {
		return menuItemOf(p, parts, label, false, fn)
	}
	item(i18n.T(l, i18n.ActionOpenInstance), func() { a.openInstance(inst.ID) })
	menuSeparator()
	item(instanceActionLabel(l, inst), func() { a.toggleInstanceRun(inst.ID) })
	dup := item(i18n.T(l, i18n.ActionDuplicateInst), func() { a.duplicateInstance(inst.ID) })
	if len(a.instanceListCell().Peek()) >= a.instances.Ceiling() {
		dup.AccessDisabled(true)
	}
	menuSeparator()
	set := item(i18n.T(l, i18n.ActionInstanceSettings), func() { a.instanceSettings(inst.ID) })
	if inst.State.Running() {
		set.AccessDisabled(true)
		set.Description(i18n.T(l, i18n.SidebarRunningLock))
	}
	item(i18n.T(l, i18n.ActionRevealDataDir), func() { a.revealDataDir(inst.ID) })
	menuSeparator()
	menuItemOf(p, parts, i18n.T(l, i18n.ActionDelete), true, func() { a.askDelete(inst.ID) })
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
	b := sideEntry(p, label, s.Width(s.Percent(100)), s.Justify(s.Start)).Tooltip(label)
	// SidebarRow.Fold.More (S14.31) is this line: the step reads the count it
	// states, so the button carries the id beside the words it draws.
	b = b.Description(ObsSidebarRowFoldMore)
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
