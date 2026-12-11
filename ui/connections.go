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
	// Endpoint is host:port when something knows it: empty in a real window.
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

// sidebarConnRow is one master link: its pulse, its name, its endpoint while
// there is one, and the actions the pointer or the keyboard brings out.
func (a *App) sidebarConnRow(p palette, l i18n.Lang, inst *instance.Instance, c connRow, index int, chosen bool) {
	row := u.ButtonBase().Label(c.Name).Style(
		s.Height(connRowHeight), s.Width(s.Percent(100)), s.Radius(fieldRadius),
		s.Padding(0, 8), s.Align(s.Center), s.Gap(6),
		s.Position(s.Relative),
		s.Dynamic(func() s.Attr {
			if chosen {
				return s.Background(p.Selection)
			}
			return s.Background(s.Transparent)
		}),
		s.Hover(s.Background(p.Pressed)),
	)
	row = row.Role(u.RoleGroup).Group().Focusable().AccessSelected(chosen)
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
		if c.Endpoint != "" {
			// The board's .when: the peer's port, or its whole address. It
			// yields the line to the actions, as the instance row's meta does,
			// and it is the one that shortens when the rail is at its narrowest.
			u.Text(c.Endpoint).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0),
				s.GroupHover(s.Invisible(true)), s.GroupFocusWithin(s.Invisible(true)))
		}
		a.sidebarConnActions(p, l, inst.ID, c)
	})

	parts := u.ContextMenuBase(row, a.sidebarMenu(connMenuKey(inst.ID, c.Name)))
	parts.Popup(func(panel u.Element) {
		panel.Style(s.Padding(4), s.Radius(8), s.Background(p.Panel),
			s.BorderWidth(1), s.BorderColor(p.Hairline))
		a.connMenuItems(l, parts, inst.ID, c, index)
	})
}

// connMenuKey is one connection row's menu key: the same signal the right-click
// opens and the 更多 button presses.
func connMenuKey(instID, name string) string { return "conn:" + instID + ":" + name }

// sidebarConnActions is the connection row's action set: the disconnect and the
// menu, out of the way until the row is hovered or holds the keyboard.
func (a *App) sidebarConnActions(p palette, l i18n.Lang, instID string, c connRow) {
	u.Row().Style(
		s.Width(46), s.Height(sidebarActionSize), s.NoShrink(true), s.Gap(1),
		s.Align(s.Center),
		s.Invisible(true),
		s.GroupHover(s.Invisible(false)), s.GroupFocusWithin(s.Invisible(false)),
	).Tooltip(ObsSidebarConnHoverActions).Children(func() {
		button := func(label string, icon *u.SVG, fn func()) {
			b := u.ButtonBase().Label(label).Tooltip(label).Style(
				s.Width(sidebarActionSize), s.Height(sidebarActionSize), s.NoShrink(true),
				s.Radius(4), s.Justify(s.Center), s.Align(s.Center),
				s.Hover(s.Background(p.Pressed)))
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
// board lists, each one saying why when it cannot act.
func (a *App) connMenuItems(l i18n.Lang, parts *u.MenuParts, instID string, c connRow, index int) {
	item := func(label string, fn func()) u.Element {
		return parts.Item().Style(s.Padding(6, 10), s.Radius(6)).Label(label).OnClick(fn)
	}
	item(i18n.T(l, i18n.SidebarConnSwitch), func() { a.selectConn(instID, index) })
	parts.Separator()
	item(i18n.T(l, i18n.SidebarConnDisconnect), a.disconnectConn)
	item(i18n.T(l, i18n.SidebarConnOnly), func() {
		a.onlyConnFrames(l, c)
		a.panel.Set(panelLedger)
	})
	parts.Separator()
	item(i18n.T(l, i18n.ActionCopyEndpoint), func() { a.copyEndpoint(c) })
}
