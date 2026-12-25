package ui

// A station's master links, as the sidebar draws them and its menu acts on
// them.
//
// The runtime counts a station's masters (Instance.Masters) and names the one
// that last asked for something ("A", "B"…) but exposes no peer address and no
// per-link handle. So a real window draws each row by its number and shows no
// endpoint, offers no disconnect, and attributes no frames to it: an address
// drawn from nothing would be a lie with a colon in it. connMock is what lets a
// screenshot or a test draw the fuller row, and nothing in the app ever sets it.
// The board's sub-row port column was deleted for the same reason: the runtime
// never fills Endpoint, so the board no longer promises it.

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// connRow is one master link under its station.
type connRow struct {
	// Name is the row's label: 主站 N.
	Name string
	// Endpoint is host:port when something knows it: empty in a real window,
	// and not drawn (the board's port column was removed, batch C3).
	Endpoint string
	// Path is the ledger's name for the link ("A", "B"), empty when frames are
	// not attributed to it. It is what 只看该连接的报文 filters by.
	Path string
}

// connRows is the station's links in order. mastersOverride stands in for a
// count a headless frame cannot reach, and connMock for peers the runtime does
// not expose.
func (a *App) connRows(l i18n.Lang, inst *instance.Instance) []connRow {
	if a.connMock != nil {
		return a.connMock
	}
	n := inst.Masters
	if a.mastersOverride != nil {
		n = *a.mastersOverride
	}
	rows := make([]connRow, n)
	for i := range rows {
		rows[i].Name = i18n.Tf(l, i18n.SidebarMasterRow, i+1)
	}
	return rows
}

// connSelCell is the chosen link per instance id. A signal because the row's
// selected look and the breadcrumb both follow it; a map because an instance
// can have several links.
func (a *App) connSelCell() *u.Signal[map[string]int] {
	if a.connSelSig == nil {
		// A map is not comparable, so nil equality: every set wakes it.
		a.connSelSig = u.NewSignalFunc(map[string]int{}, nil)
	}
	return a.connSelSig
}

// connSelected is the index of the instance's chosen link, 0 when none was.
// It reads through Get because it is drawn by a binding (the breadcrumb),
// which only follows what it subscribed to.
func (a *App) connSelected(id string) int {
	return a.connSelCell().Get()[id]
}

// selectConn makes one link the current one: the row marks itself and the
// breadcrumb names it.
func (a *App) selectConn(id string, i int) {
	next := map[string]int{}
	for k, v := range a.connSelCell().Peek() {
		next[k] = v
	}
	next[id] = i
	a.connSelCell().Set(next)
}

// onlyConnFrames narrows the ledger to one link's frames. Without a path there
// is nothing to narrow by, and it says so instead of filtering the list to
// nothing.
func (a *App) onlyConnFrames(l i18n.Lang, c connRow) {
	if c.Path == "" {
		a.notice = i18n.T(l, i18n.SidebarConnNoPath)
		a.bump()
		return
	}
	a.filter.Path = c.Path
	a.applyFilter()
	a.bump()
}

// copyEndpoint puts the link's address on the clipboard, or says there is none
// to copy.
func (a *App) copyEndpoint(c connRow) {
	if c.Endpoint == "" {
		a.notice = i18n.T(a.language(), i18n.SidebarConnNoEndpoint)
		a.bump()
		return
	}
	if ctx := u.Current(); ctx != nil {
		ctx.WriteClipboard(c.Endpoint)
	}
	a.notice = fmt.Sprintf("%s %s", i18n.T(a.language(), i18n.ActionCopied), c.Endpoint)
	a.bump()
}

// disconnectConn is the row's 断开. A station's links belong to the station:
// this window holds no per-master dial it could close, so it says that rather
// than pretending.
func (a *App) disconnectConn() {
	a.notice = i18n.T(a.language(), i18n.NoticeStationNoLink)
	a.bump()
}

// sidebarConnRow is one master link: its pulse, its name, and the actions the
// pointer or the keyboard brings out. No endpoint column: the runtime exposes
// none (batch C3).
func (a *App) sidebarConnRow(p palette, l i18n.Lang, inst *instance.Instance, c connRow, index int, chosen bool) {
	row := sideRow(p, c.Name, chosen,
		s.Width(s.Percent(100)), s.Position(s.Relative),
	)
	// SidebarConn.Row (S14.37) is this row: the step asks whether it is the
	// chosen link, which AccessSelected already carries — the id is what lets
	// the step find the row it asks about.
	row = row.Role(u.RoleGroup).Group().Focusable().AccessSelected(chosen).
		Description(ObsSidebarConnActions)
	row.OnKey(func(ev u.KeyEvent) bool {
		if ev.Key != u.KeyEnter && ev.Key != u.KeySpace {
			return false
		}
		a.selectConn(inst.ID, index)
		return true
	})
	row.OnPointer(func(ev u.PointerEvent) {
		if ev.Kind == u.PointerPress {
			a.selectConn(inst.ID, index)
		}
	})
	row.Children(func() {
		a.liveDot(p, l, inst.ID)
		u.Text(c.Name).Style(s.FontSize(typeHint), s.NoShrink(true),
			s.TextColor(p.TextMuted), s.SingleLine(true))
		u.Row().Style(s.Grow(1), s.Basis(0))
		a.sidebarConnActions(p, l, inst.ID, c)
	})

	parts := u.ContextMenuBase(row, a.sidebarMenu(connMenuKey(inst.ID, c.Name)))
	parts.Popup(func(panel u.Element) {
		// SidebarConn.Menu (S14.36) is this popup — the same panel the row's
		// right click opens and its 更多 presses, named the way the instance
		// row's own popup is (SidebarRow.ContextMenu).
		panel.Label(ObsSidebarConnMenu)
		panel.Style(menuPanelStyle(p)...)
		a.connMenuItems(p, l, parts, inst.ID, c, index)
	})
}

// connMenuKey is one connection row's menu key: the same signal the right-click
// opens and the 更多 button presses.
func connMenuKey(instID, name string) string { return "conn:" + instID + ":" + name }

// sidebarConnActions is the connection row's action set: the disconnect and the
// menu, out of the way until the row is hovered or holds the keyboard.
func (a *App) sidebarConnActions(p palette, l i18n.Lang, instID string, c connRow) {
	hoverActions().Tooltip(ObsSidebarConnHoverActions).Children(func() {
		button := func(label string, icon *u.SVG, fn func()) {
			b := sideAction(p).Label(label).Tooltip(label)
			b.Children(func() {
				u.Icon(icon).Style(s.FontSize(11), s.TextColor(p.TextMuted))
			})
			b.OnClick(fn)
		}
		button(i18n.T(l, i18n.ActionDisconnect), iconStop, a.disconnectConn)
		button(i18n.T(l, i18n.ActionMore), iconMore, func() {
			a.sidebarMenu(connMenuKey(instID, c.Name)).Set(true)
		})
	})
}

// connMenuItems is the connection's right-click menu: the four actions the
// board lists, each one saying why when it cannot act. It goes through the
// one menuItemOf helper with the instance and more menus — the inline
// padding-only style it carried before rendered an empty frame (A).
func (a *App) connMenuItems(p palette, l i18n.Lang, parts *u.MenuParts, instID string, c connRow, index int) {
	item := func(label string, fn func()) {
		menuItemOf(p, parts, label, false, fn)
	}
	item(i18n.T(l, i18n.SidebarConnSwitch), func() { a.selectConn(instID, index) })
	menuSeparator()
	item(i18n.T(l, i18n.SidebarConnDisconnect), a.disconnectConn)
	item(i18n.T(l, i18n.SidebarConnOnly), func() {
		a.onlyConnFrames(l, c)
		a.panel.Set(panelLedger)
	})
	menuSeparator()
	item(i18n.T(l, i18n.ActionCopyEndpoint), func() { a.copyEndpoint(c) })
}
